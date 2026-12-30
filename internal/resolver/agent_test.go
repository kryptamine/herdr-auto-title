package resolver

import (
	"testing"

	"github.com/kryptamine/herdr-auto-title/internal/herdr"
	"github.com/kryptamine/herdr-auto-title/internal/state"
)

func TestAgentTitleBeatsEverySourceBelowIt(t *testing.T) {
	t.Parallel()

	got := defaultChain().Resolve(tabWithPane(&state.PaneState{
		Dir:           dashboard,
		TerminalTitle: "Claude Code",
		Agent:         "claude",
		AgentStatus:   herdr.AgentStatusWorking,
		AgentTitle:    "Implement OAuth scopes",
	}))

	if want := "dashboard › claude › Implement OAuth scopes"; got.Name != want {
		t.Errorf("name = %q, want %q", got.Name, want)
	}

	if got.Reason != "agent" {
		t.Errorf("reason = %q, want agent", got.Reason)
	}

	if got.Confidence != ConfidenceAgent {
		t.Errorf("confidence = %d, want %d", got.Confidence, ConfidenceAgent)
	}
}

func TestAgentTitleOutranksAMeaningfulTerminalTitle(t *testing.T) {
	t.Parallel()

	got := defaultChain().Resolve(tabWithPane(&state.PaneState{
		Dir:           dashboard,
		TerminalTitle: "Fix OAuth redirect",
		Agent:         "claude",
		AgentStatus:   herdr.AgentStatusWorking,
		AgentTitle:    "Implement OAuth scopes",
	}))

	if want := "dashboard › claude › Implement OAuth scopes"; got.Name != want {
		t.Errorf("name = %q, want %q", got.Name, want)
	}
}

func TestGenericAgentNameFallsThrough(t *testing.T) {
	t.Parallel()

	// An agent that has nothing to report titles itself. In a live session the
	// topic then arrives through the terminal title instead.
	for _, title := range []string{"Claude", "Claude Code", "Agent", "Coding Agent", ""} {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			got := defaultChain().Resolve(tabWithPane(&state.PaneState{
				Dir:           dashboard,
				TerminalTitle: "Fix OAuth redirect",
				Agent:         "claude",
				AgentStatus:   herdr.AgentStatusWorking,
				AgentTitle:    title,
			}))

			if want := "dashboard › claude › Fix OAuth redirect"; got.Name != want {
				t.Errorf("name = %q, want %q", got.Name, want)
			}

			if got.Reason != "terminal_title" {
				t.Errorf("reason = %q, want terminal_title", got.Reason)
			}
		})
	}
}

func TestAgentEchoingItsOwnNameIsNotAgentContext(t *testing.T) {
	t.Parallel()

	// Agents the generic table has never heard of must not pass their own name
	// off as a report of their work. The name still reaches the tab, but as the
	// kind of program running there rather than as what it is doing.
	pane := &state.PaneState{
		Dir:          dashboard,
		Agent:        "acme-bot",
		DisplayAgent: "Acme Bot",
		AgentStatus:  herdr.AgentStatusWorking,
		AgentTitle:   "Acme Bot",
	}

	if _, ok := NewAgent().Resolve(pane); ok {
		t.Error("the agent source claimed an agent naming itself")
	}

	got := defaultChain().Resolve(tabWithPane(pane))
	if want := "dashboard › acme-bot"; got.Name != want {
		t.Errorf("name = %q, want %q", got.Name, want)
	}

	if got.Reason != "process" {
		t.Errorf("reason = %q, want process", got.Reason)
	}
}

func TestAnEchoedAgentNameIsDeclinedWhateverReportsIt(t *testing.T) {
	t.Parallel()

	// A terminal title and a transcript topic carry the echo as readily as the
	// agent title does, and it says no more about the work there.
	pane := &state.PaneState{
		Dir:           dashboard,
		Agent:         "acme-bot",
		DisplayAgent:  "Acme Bot",
		AgentStatus:   herdr.AgentStatusWorking,
		TerminalTitle: "Acme Bot",
		AgentTopic:    "acme-bot",
	}

	if _, ok := NewTerminalTitle().Resolve(pane); ok {
		t.Error("the terminal title source claimed an agent naming itself")
	}

	if _, ok := NewTranscript().Resolve(pane); ok {
		t.Error("the transcript source claimed an agent naming itself")
	}

	got := defaultChain().Resolve(tabWithPane(pane))
	if want := "dashboard › acme-bot"; got.Name != want {
		t.Errorf("name = %q, want %q", got.Name, want)
	}
}

func TestAnEchoedLaunchCommandIsDeclinedAndTheTopicWins(t *testing.T) {
	t.Parallel()

	// A shell titles the window with the command it runs, so `agy --flags`
	// reaches the terminal title source. It outranks the session's topic, which
	// is what the tab should say.
	for _, title := range []string{
		"agy --dangerously-skip-permissions",
		"agy -r 1 --model flash",
		"AGY --verbose",
		"AGY.EXE --verbose",
		"agy.exe --verbose",
		"agy.exe",
		`C:\WINDOWS\system32\cmd.exe - agy  --verbose`,
		`C:\WINDOWS\system32\cmd.exe - agy.exe  --verbose`,
		`C:\WINDOWS\system32\cmd.exe - agy.exe`,
		`C:\WINDOWS\system32\cmd.exe - C:\bin\agy.exe  --verbose`,
		`C:\WINDOWS\system32\cmd.exe - C:\bin\agy.exe  --mode plan`,
		`C:\WINDOWS\system32\cmd.exe - "C:\bin\agy.exe"  --verbose`,
		`C:\WINDOWS\system32\cmd.exe - "C:\bin with space\agy.exe"  --verbose`,
		`C:\WINDOWS\system32\cmd.exe - C:\bin\agy.exe  C:\work\dashboard --verbose`,
		`C:\WINDOWS\system32\cmd.exe - C:\bin\agy.exe  "C:\work with space\dashboard" --verbose`,
		`C:\WINDOWS\system32\cmd.exe - C:\bin\agy  --verbose`,
		`C:\WINDOWS\system32\cmd.exe - C:\"bin with space"\agy.exe  -r 1`,
		`C:\WINDOWS\SYSTEM32\CMD.EXE - C:\BIN\AGY.EXE  --verbose`,
		`C:\WINDOWS\system32\cmd.exe - .\bin\agy.exe  --verbose`,
		`C:\WINDOWS\system32\cmd.exe - bin\agy.exe  --verbose`,
		`.\bin\agy.exe --verbose`,
		"./bin/agy --verbose",
		"../bin/agy --verbose",
		"/usr/local/bin/agy --verbose",
		"~/.local/bin/agy --verbose",
		"agy ~/work/dashboard --verbose",
		"/usr/local/bin/agy ~/work/dashboard --verbose",
		"/usr/local/bin/agy /tmp/session ~/work/dashboard --verbose",
		"agy\u200b --verbose",
	} {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			pane := &state.PaneState{
				Dir:           dashboard,
				Agent:         "agy",
				AgentStatus:   herdr.AgentStatusWorking,
				TerminalTitle: title,
				AgentTopic:    "Casual Greeting And Request",
			}

			if _, ok := NewTerminalTitle().Resolve(pane); ok {
				t.Error("the terminal title source claimed the agent's launch command")
			}

			got := defaultChain().Resolve(tabWithPane(pane))
			if want := "dashboard › agy › Casual Greeting And Request"; got.Name != want {
				t.Errorf("name = %q, want %q", got.Name, want)
			}
		})
	}
}

func TestAnAgentsFramedTitleIsKeptThoughItReadsLikeItsCommand(t *testing.T) {
	t.Parallel()

	// An agent that frames its title names the session there, and a session
	// can be about the agent's own flags. The frame says the agent set it.
	for _, tc := range []struct{ agent, title, want string }{
		{"grok", "grok --help is broken - grok", "help is broken"},
		{"grok", "- Thinking - grok --help is broken - grok", "help is broken"},
		{"codex", "codex --help is broken | dashboard", "help is broken"},
		{"pi", "π - pi --help is broken - dashboard", "help is broken"},
		{"opencode", "OC | opencode --help is broken", "help is broken"},
		{"omp", "π: omp --help is broken", "help is broken"},
		{"dsh-tui", "✦ 🐋 dsh-tui --help is broken", "help is broken"},
	} {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()

			pane := &state.PaneState{
				Dir:           dashboard,
				Agent:         tc.agent,
				AgentStatus:   herdr.AgentStatusIdle,
				TerminalTitle: tc.title,
			}

			got, ok := NewTerminalTitle().Resolve(pane)
			if !ok {
				t.Fatalf("the terminal title source declined %q", tc.title)
			}

			if got.Activity != tc.want {
				t.Errorf("activity = %q, want %q", got.Activity, tc.want)
			}
		})
	}
}

func TestAnAgentsUnframedLaunchCommandIsDeclined(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ agent, title string }{
		{"grok", "grok --help"},
		{"grok", `C:\WINDOWS\system32\cmd.exe - grok`},
		{"grok", `C:\WINDOWS\system32\cmd.exe - grok.exe`},
		{"grok", `C:\WINDOWS\system32\cmd.exe - grok  --verbose`},
		{"codex", "codex --help"},
		{"pi", "pi --verbose"},
		{"opencode", "opencode --verbose"},
		{"omp", "omp --verbose"},
		{"dsh-tui", "dsh-tui --verbose"},
		// The id Herdr reports is not always the name of the command.
		{"kiro", "kiro-cli"},
		{"kiro", "kiro-cli --verbose"},
		{"kiro", `C:\WINDOWS\system32\cmd.exe - C:\bin\kiro-cli.exe  --verbose`},
		{"cursor", "cursor-agent --verbose"},
		{"cursor", "agent --verbose"},
		{"cursor", `C:\WINDOWS\system32\cmd.exe - C:\bin\CURSOR-AGENT.EXE  --verbose`},
		{"cursor", `C:\WINDOWS\system32\cmd.exe - cursor-agent.cmd  --verbose`},
	} {
		t.Run(tc.agent+"/"+tc.title, func(t *testing.T) {
			t.Parallel()

			pane := &state.PaneState{
				Dir:           dashboard,
				Agent:         tc.agent,
				AgentStatus:   herdr.AgentStatusIdle,
				TerminalTitle: tc.title,
			}

			if got, ok := NewTerminalTitle().Resolve(pane); ok {
				t.Errorf("the terminal title source claimed %q as %+v", tc.title, got)
			}
		})
	}
}

func TestATitleThatOnlyStartsWithTheAgentNameIsKept(t *testing.T) {
	t.Parallel()

	for _, title := range []string{
		"agy tab naming",
		"agy-tools --help",
		"fix agy --flags",
		"agy - tab naming",
		"agy -1 fix",
		"agy docs for --yolo",
		"agent --verbose",
		`C:\WINDOWS\system32\cmd.exe - C:\bin\agy-tools.exe  --help`,
		`C:\WINDOWS\system32\cmd.exe - C:\agy\make.exe  --jobs 4`,
		`C:\WINDOWS\system32\cmd.exe - type C:\bin\agy --help`,
		`C:\work\agy - --yolo is broken`,
		"fix /usr/local/bin/agy --verbose",
		"/usr/local/bin/agy tab naming",
	} {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			pane := &state.PaneState{
				Dir:           dashboard,
				Agent:         "agy",
				AgentStatus:   herdr.AgentStatusWorking,
				TerminalTitle: title,
			}

			if _, ok := NewTerminalTitle().Resolve(pane); !ok {
				t.Errorf("the terminal title source declined %q", title)
			}
		})
	}
}

func TestAnUnframedTitleWithAPathIsKept(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ title, want string }{
		{"feat/claude --resume flag", "feat/claude --resume flag"},
		{`feat\claude --resume flag`, `feat\claude --resume flag`},
		{"https://example.org/claude --resume flag", "resume flag"},
	} {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()

			pane := &state.PaneState{
				Dir:           dashboard,
				Agent:         "claude",
				AgentStatus:   herdr.AgentStatusWorking,
				TerminalTitle: tc.title,
			}

			got, ok := NewTerminalTitle().Resolve(pane)
			if !ok || got.Activity != tc.want {
				t.Errorf("activity = %q, ok = %t, want %q", got.Activity, ok, tc.want)
			}
		})
	}
}

func TestANamedTitleAfterTheAgentCommandIsKept(t *testing.T) {
	t.Parallel()

	for _, title := range []string{
		"/usr/local/bin/agy ~/work/dashboard tab naming",
		`C:\WINDOWS\system32\cmd.exe - C:\bin\agy.exe  tab naming`,
		`C:\WINDOWS\system32\cmd.exe - C:\bin\agy.exe  C:\work\dashboard tab naming`,
	} {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			pane := &state.PaneState{
				Dir:           dashboard,
				Agent:         "agy",
				AgentStatus:   herdr.AgentStatusWorking,
				TerminalTitle: title,
			}

			got, ok := NewTerminalTitle().Resolve(pane)
			if want := "tab naming"; !ok || got.Activity != want {
				t.Errorf("activity = %q, ok = %t, want %q", got.Activity, ok, want)
			}
		})
	}
}

func TestATopicThatStartsWithTheLaunchCommandIsKept(t *testing.T) {
	t.Parallel()

	// Only a terminal title is ever a shell's command line. A session topic
	// that begins the same way is the user's own words about the work.
	pane := &state.PaneState{
		Dir:         dashboard,
		Agent:       "agy",
		AgentStatus: herdr.AgentStatusWorking,
		AgentTopic:  "agy --help is broken",
	}

	if _, ok := NewTranscript().Resolve(pane); !ok {
		t.Error("the transcript source declined a topic about the agent's flags")
	}

	got := defaultChain().Resolve(tabWithPane(pane))
	if want := "dashboard › agy › help is broken"; got.Name != want {
		t.Errorf("name = %q, want %q", got.Name, want)
	}
}

func TestALaunchCommandWithoutAnAgentIsKept(t *testing.T) {
	t.Parallel()

	// Without an agent there is no launch command to recognize, and a title
	// whose first word is only an extension must not match the missing name.
	pane := &state.PaneState{Dir: dashboard, TerminalTitle: ".exe --verbose"}

	if _, ok := NewTerminalTitle().Resolve(pane); !ok {
		t.Error("the terminal title source declined a title on a pane with no agent")
	}
}

func TestAgentTitleWithoutAnAgentIsIgnored(t *testing.T) {
	t.Parallel()

	// Herdr leaves the title on a pane whose agent it no longer recognizes;
	// without an agent it is not agent context.
	got := defaultChain().Resolve(tabWithPane(&state.PaneState{
		Dir:        dashboard,
		AgentTitle: "Implement OAuth scopes",
	}))

	if got.Name != "dashboard" {
		t.Errorf("name = %q, want %q", got.Name, "dashboard")
	}
}

func TestAgentTitleWithNoDirectoryStandsAlone(t *testing.T) {
	t.Parallel()

	got := defaultChain().Resolve(tabWithPane(&state.PaneState{
		Agent:       "claude",
		AgentStatus: herdr.AgentStatusWorking,
		AgentTitle:  "Implement OAuth scopes",
	}))

	if want := "claude › Implement OAuth scopes"; got.Name != want {
		t.Errorf("name = %q, want %q", got.Name, want)
	}
}

func TestContextAndActivityComeFromTheSamePane(t *testing.T) {
	t.Parallel()

	// The agent pane wins the selection; the other pane's directory must not
	// leak into the name and describe neither of them.
	tab := tabOf([]*state.PaneState{
		{
			ID:            "wE:p1",
			Dir:           api,
			TerminalTitle: "Run migrations",
		},
		{
			ID:          "wE:p2",
			Dir:         dashboard,
			Agent:       "claude",
			AgentStatus: herdr.AgentStatusWorking,
			AgentTitle:  "Implement OAuth scopes",
		},
	})

	got := defaultChain().Resolve(tab)
	if want := "dashboard › claude › Implement OAuth scopes"; got.Name != want {
		t.Errorf("name = %q, want %q", got.Name, want)
	}
}

func TestAnAgentTabDoesNotRepeatItsOwnDirectory(t *testing.T) {
	t.Parallel()

	// Claude Code titles its terminal after the project it was started in, so
	// the activity says what the context already does. The agent's name in
	// front of it must not hide that.
	got := defaultChain().Resolve(tabWithPane(&state.PaneState{
		Dir:           dashboard,
		TerminalTitle: "dashboard",
		Agent:         "claude",
		AgentStatus:   herdr.AgentStatusWorking,
	}))

	if want := "dashboard › claude"; got.Name != want {
		t.Errorf("name = %q, want %q", got.Name, want)
	}
}

func hiddenAgentChain() *Deterministic {
	return Default(Options{
		MaxLength:     DefaultMaxLength,
		BranchMax:     DefaultBranchMaxLength,
		HideAgentName: true,
	})
}

func TestAHiddenAgentNameLeavesTheWorkAlone(t *testing.T) {
	t.Parallel()

	got := hiddenAgentChain().Resolve(tabWithPane(&state.PaneState{
		Dir:         dashboard,
		Agent:       "claude",
		AgentStatus: herdr.AgentStatusWorking,
		AgentTitle:  "Implement OAuth scopes",
	}))

	if want := "dashboard › Implement OAuth scopes"; got.Name != want {
		t.Errorf("name = %q, want %q", got.Name, want)
	}
}

func TestAHiddenAgentNameIsAlsoStrippedFromTheWork(t *testing.T) {
	t.Parallel()

	// An agent that signs its terminal title must not smuggle its name back in
	// as text once the name itself is turned off.
	got := hiddenAgentChain().Resolve(tabWithPane(&state.PaneState{
		Dir:           dashboard,
		TerminalTitle: "Claude — Implement OAuth scopes",
		Agent:         "claude",
		AgentStatus:   herdr.AgentStatusWorking,
	}))

	if want := "dashboard › Implement OAuth scopes"; got.Name != want {
		t.Errorf("name = %q, want %q", got.Name, want)
	}
}

func TestASilentAgentHiddenLeavesTheTabToItsDirectory(t *testing.T) {
	t.Parallel()

	// The name is the whole title of a pane whose agent has reported nothing,
	// so turning it off has to leave that tab named like any other.
	pane := &state.PaneState{
		Dir:         dashboard,
		Agent:       "claude",
		AgentStatus: herdr.AgentStatusWorking,
	}

	if got := defaultChain().Resolve(tabWithPane(pane)); got.Name != "dashboard › claude" {
		t.Errorf("name = %q, want dashboard › claude", got.Name)
	}

	if got := hiddenAgentChain().Resolve(tabWithPane(pane)); got.Name != "dashboard" {
		t.Errorf("name = %q, want dashboard", got.Name)
	}
}

func TestASilentAgentHiddenWithNoDirectoryFallsBack(t *testing.T) {
	t.Parallel()

	got := hiddenAgentChain().Resolve(tabWithPane(&state.PaneState{
		Agent:       "claude",
		AgentStatus: herdr.AgentStatusWorking,
	}))

	if got.Name != GenericFallback {
		t.Errorf("name = %q, want %q", got.Name, GenericFallback)
	}
}

func TestAHiddenAgentNameKeepsAWorkspaceDirectory(t *testing.T) {
	t.Parallel()

	// The workspace is dropped only when something else is left to read, and a
	// name that is about to be hidden is not something else.
	tab := tabWithPane(&state.PaneState{
		Dir:         dashboard,
		Agent:       "claude",
		AgentStatus: herdr.AgentStatusWorking,
	})
	tab.WorkspaceName = "dashboard"

	if got := defaultChain().Resolve(tab); got.Name != "claude" {
		t.Errorf("name = %q, want claude", got.Name)
	}

	if got := hiddenAgentChain().Resolve(tab); got.Name != "dashboard" {
		t.Errorf("name = %q, want dashboard", got.Name)
	}
}
