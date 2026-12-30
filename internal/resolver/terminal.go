package resolver

import (
	"regexp"
	"strings"

	"github.com/kryptamine/herdr-auto-title/internal/state"
)

// TerminalTitle derives the activity from the pane's terminal title: a title a
// program went out of its way to set usually says what is happening. A lone
// program in the pane qualifies it, `nvim › auth.provider.ts`.
type TerminalTitle struct {
	// unbound reads the title without the program that set it, for a chain
	// that leaves the foreground process out and must not learn it from here.
	unbound bool
}

var _ Source = TerminalTitle{}

func NewTerminalTitle() TerminalTitle { return TerminalTitle{} }

// NewUnboundTerminalTitle reads the title as it is, `auth.ts` rather than
// `nvim › auth.ts`. topicChain builds on it, for the reason given there.
func NewUnboundTerminalTitle() TerminalTitle { return TerminalTitle{unbound: true} }

func (TerminalTitle) Name() string    { return "terminal_title" }
func (TerminalTitle) Confidence() int { return ConfidenceTerminalTitle }

func (s TerminalTitle) Resolve(pane *state.PaneState) (Parts, bool) {
	// Herdr strips escapes and decorative prefixes for us; the raw field is
	// only a fallback for when it has not.
	title := pane.TerminalTitle
	if title == "" {
		title = pane.TerminalTitleRaw
	}

	// A shell titles its window with the command it runs, so until the remote
	// shell sets a title this one only repeats the session the context names.
	if session, _, remote := remoteOf(pane); remote {
		title = session.withoutPrefix(title)
		if session.echoesCommand(title) {
			return Parts{}, false
		}
	}

	framed, said := agentTitle(pane, title)
	if !said {
		return Parts{}, false
	}

	// A title the agent framed is its own. Only one passed through as it is
	// can be the command line a shell titled the window with.
	if framed == title && echoesAgentCommand(pane, title) {
		return Parts{}, false
	}

	title = framed

	// An agent is a field of its own rather than a bound kind, so it stays.
	if s.unbound && !pane.HasAgent() {
		return activityAs(pane, title, "")
	}

	return activityFrom(pane, title)
}

// flagPattern matches a word opening with a flag, `--yolo` or `-r`, but not a
// dash used as a separator, `- tab naming`, or a number, `-1`.
var flagPattern = regexp.MustCompile(`^-[-\pL]`)

// cmdPrefixPattern matches what cmd.exe titles its window with before the
// command it runs, `C:\WINDOWS\system32\cmd.exe - `.
var cmdPrefixPattern = regexp.MustCompile(`(?i)^\S*\\cmd\.exe - `)

// cursorAlias is the symlink cursor-agent can also be started through.
const cursorAlias = "agent"

// commandAgents maps commands that Herdr reports under a different agent id.
var commandAgents = map[string]string{
	cursorAlias:    "cursor",
	"cursor-agent": "cursor",
	"kiro-cli":     "kiro",
}

// echoesAgentCommand reports a title that is the agent's own command line, as a
// shell titles its window: `agy` or `C:\bin\agy.exe`, alone or followed by a
// flag. It says how the agent was started, never the work.
func echoesAgentCommand(pane *state.PaneState, title string) bool {
	if !pane.HasAgent() {
		return false
	}

	title = Sanitize(title, 0)
	cmdPrefix := cmdPrefixPattern.FindString(title)
	command, args := splitCommand(strings.TrimPrefix(title, cmdPrefix), cmdPrefix != "")
	command = trimSuffixFold(trimSuffixFold(command, ".exe"), ".cmd")
	reportedAgent := commandAgents[strings.ToLower(command)]

	if !strings.EqualFold(command, pane.Agent) && !strings.EqualFold(reportedAgent, pane.Agent) {
		return false
	}

	return opensWithFlag(args)
}

// opensWithFlag reports whether the arguments left after leading paths are
// empty or start with a flag.
func opensWithFlag(args string) bool {
	words := strings.Fields(args)
	for len(words) > 0 && isLocation(strings.Trim(words[0], punctuation)) {
		words = words[1+pathTail(words, false):]
	}

	return len(words) == 0 || flagPattern.MatchString(words[0])
}

// splitCommand separates the command word from its arguments at an unquoted
// space. The command loses its quotes and, for qualified paths or cmd.exe
// echoes, its folder.
func splitCommand(line string, cmdEcho bool) (command, args string) {
	quoted := false
	end := strings.IndexFunc(line, func(r rune) bool {
		if r == '"' {
			quoted = !quoted
		}

		return r == ' ' && !quoted
	})

	if end >= 0 {
		line, args = line[:end], line[end+1:]
	}

	command = strings.ReplaceAll(line, `"`, "")

	slash := strings.IndexAny(command, `\/`)
	if slash < 0 {
		return command, args
	}

	prefix := command[:slash]

	switch {
	case cmdEcho, prefix == "", prefix == ".", prefix == "..", prefix == "~", isDrivePath(command):
		command = command[strings.LastIndexAny(command, `\/`)+1:]
	}

	return command, args
}
