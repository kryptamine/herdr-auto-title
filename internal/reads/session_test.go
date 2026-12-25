package reads_test

import (
	"context"
	"testing"
	"time"

	"github.com/kryptamine/herdr-auto-title/internal/herdr"
	"github.com/kryptamine/herdr-auto-title/internal/herdr/herdrtest"
	"github.com/kryptamine/herdr-auto-title/internal/reads/readstest"
	"github.com/kryptamine/herdr-auto-title/internal/state"
)

func TestOnlyALocalClaudeSessionCanBeRenamed(t *testing.T) {
	t.Parallel()

	claude := herdr.AgentSessionInfo{Agent: "claude", Kind: herdr.SessionRefID, Value: testSession}
	codex := claude
	codex.Agent = "codex"
	byPath := claude
	byPath.Kind = herdr.SessionRefPath
	malformed := claude
	malformed.Value = "../../etc/passwd"

	tests := map[string]struct {
		pane *herdr.PaneInfo
		want string
	}{
		"claude":              {&herdr.PaneInfo{AgentSession: &claude}, testSession},
		"no pane":             {nil, ""},
		"no session":          {&herdr.PaneInfo{Agent: "claude"}, ""},
		"another agent":       {&herdr.PaneInfo{AgentSession: &codex}, ""},
		"a path reference":    {&herdr.PaneInfo{AgentSession: &byPath}, ""},
		"not a session id":    {&herdr.PaneInfo{AgentSession: &malformed}, ""},
		"a connected machine": {&herdr.PaneInfo{AgentSession: &claude, Machine: "devbox"}, ""},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var pane *state.PaneState
			if test.pane != nil {
				pane = state.PaneFrom(*test.pane, "", time.Time{})
			}

			poll := newReader(transcriptOptions()).Poll(herdrtest.New(nil, nil), nil, nil)

			session, ok := poll.Session(pane)
			if session.ID != test.want || ok != (test.want != "") {
				t.Errorf("session = %q, %v, want %q", session.ID, ok, test.want)
			}
		})
	}
}

func TestASessionsNameIsReadWithoutThePaneBeingFilledFirst(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	readstest.Transcript(t, home, testSession, `{"type":"custom-title","customTitle":"refunds"}`)

	info := claudePane()
	poll := newReader(transcriptOptions(home)).Poll(
		herdrtest.New(nil, []herdr.PaneInfo{info}), []herdr.PaneInfo{info}, nil,
	)

	name, found := poll.SessionName(context.Background(), state.PaneFrom(info, "", time.Time{}))
	if name != "refunds" || !found {
		t.Errorf("name = %q, %v, want refunds", name, found)
	}
}

func TestAPollPastItsDeadlineDoesNotAnswerWithAnOldName(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	readstest.Transcript(t, home, testSession, `{"type":"custom-title","customTitle":"refunds"}`)

	info := claudePane()
	client := herdrtest.New(nil, []herdr.PaneInfo{info})
	reader := newReader(transcriptOptions(home))
	pane := state.PaneFrom(info, "", time.Time{})

	reader.Poll(client, []herdr.PaneInfo{info}, nil).SessionName(context.Background(), pane)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	late := reader.Poll(client, []herdr.PaneInfo{info}, nil)
	if name, found := late.SessionName(ctx, pane); found {
		t.Errorf("name = %q, want none read", name)
	}
}

func claudePane() herdr.PaneInfo {
	return herdr.PaneInfo{PaneID: "p1", AgentSession: &herdr.AgentSessionInfo{
		Agent: "claude", Kind: herdr.SessionRefID, Value: testSession,
	}}
}
