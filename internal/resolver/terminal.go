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

// echoesAgentCommand reports a title that is the agent's own command line, as a
// shell titles its window: `agy` or `agy.exe`, alone or followed by a flag. It
// says how the agent was started, never the work.
func echoesAgentCommand(pane *state.PaneState, title string) bool {
	if !pane.HasAgent() {
		return false
	}

	// Cleaned first: cmd.exe puts its own path before the command it titles.
	title, _ = Meaningful(Sanitize(title, 0))
	command, args, _ := strings.Cut(title, " ")
	command = trimSuffixFold(command, ".exe")

	return strings.EqualFold(command, pane.Agent) &&
		(args == "" || flagPattern.MatchString(args))
}
