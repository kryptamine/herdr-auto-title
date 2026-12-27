package app

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kryptamine/herdr-auto-title/internal/herdr"
	"github.com/kryptamine/herdr-auto-title/internal/herdr/herdrtest"
	"github.com/kryptamine/herdr-auto-title/internal/reads/readstest"
)

const (
	firstSession  = "8852bfe0-8b24-4a23-a35e-7521d04da061"
	secondSession = "1d0a7f36-52c1-4f0e-9a83-6b1f3f0c2f11"
	generated     = `{"type":"ai-title","aiTitle":"Fix OAuth redirect"}`
)

type sessionHarness struct {
	*harness

	home  string
	clock *time.Time
}

func sessionPane(paneID, sessionID string) herdr.PaneInfo {
	return herdr.PaneInfo{
		PaneID: paneID, TabID: "wE:t1", CWD: dashboard, Agent: "claude",
		AgentSession: &herdr.AgentSessionInfo{
			Agent: "claude", Kind: herdr.SessionRefID, Value: sessionID,
		},
	}
}

func sessionConfig(home string) Config {
	cfg := testConfig()
	cfg.ReadSessions = true
	cfg.NameSessions = true
	cfg.ClaudeDirs = []string{home}

	return cfg
}

func startSession(t *testing.T, lines ...string) sessionHarness {
	t.Helper()

	home := t.TempDir()
	if len(lines) != 0 {
		readstest.Transcript(t, home, firstSession, lines...)
	}

	return startNaming(t, sessionClient(), sessionConfig(home), home)
}

func sessionClient() *herdrtest.Client {
	return herdrtest.New(
		[]herdr.TabInfo{{TabID: "wE:t1", Label: "1"}},
		[]herdr.PaneInfo{sessionPane("wE:p1", firstSession)},
	)
}

func startNaming(
	t *testing.T,
	client *herdrtest.Client,
	cfg Config,
	home string,
) sessionHarness {
	t.Helper()

	return namingHarness(startConfigured(t, client, cfg), home)
}

func namingHarness(h *harness, home string) sessionHarness {
	clock := time.Now()

	if h.app.sessions != nil {
		h.app.sessions.now = func() time.Time { return clock }
	}

	return sessionHarness{harness: h, home: home, clock: &clock}
}

func (h sessionHarness) labelTab(label string) {
	h.client.SetTab(herdr.TabInfo{TabID: "wE:t1", Label: label})
	h.poll()
}

func (h sessionHarness) wait(d time.Duration) {
	*h.clock = h.clock.Add(d)
	h.poll()
}

func (h sessionHarness) renameTab(label string) {
	h.labelTab(label)
	h.wait(tabRenameWait)
	h.poll()
}

func (h sessionHarness) switchSession(sessionID string) {
	h.client.SetPane(sessionPane("wE:p1", sessionID))
	h.poll()
}

func (h sessionHarness) transcriptAppears(sessionID string, lines ...string) {
	h.t.Helper()

	readstest.Transcript(h.t, h.home, sessionID, lines...)
	h.app.reads = newTestApp(h.t, sessionConfig(h.home)).reads
	h.polls(2)
}

func (h sessionHarness) transcript(sessionID string) string {
	return filepath.Join(h.home, "projects", "any-project", sessionID+".jsonl")
}

func (h sessionHarness) renameInAgent(name string) {
	h.t.Helper()
	h.appendToTranscript(given(name) + "\n")
	h.polls(2)
}

func (h sessionHarness) appendToTranscript(text string) {
	h.t.Helper()

	file, err := os.OpenFile(h.transcript(firstSession), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		h.t.Fatal(err)
	}

	if _, err := file.WriteString(text); err != nil {
		h.t.Fatal(err)
	}

	if err := file.Close(); err != nil {
		h.t.Fatal(err)
	}
}

func (h sessionHarness) names(sessionID string) []string {
	h.t.Helper()

	content, err := os.ReadFile(h.transcript(sessionID))
	if err != nil {
		h.t.Fatal(err)
	}

	var names []string

	for line := range strings.SplitSeq(strings.TrimSpace(string(content)), "\n") {
		var entry struct {
			Type        string `json:"type"`
			CustomTitle string `json:"customTitle"`
		}

		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			h.t.Fatal(err)
		}

		if entry.Type == "custom-title" {
			names = append(names, entry.CustomTitle)
		}
	}

	return names
}

func (h sessionHarness) wantNames(sessionID string, want ...string) {
	h.t.Helper()

	if got := h.names(sessionID); !slices.Equal(got, want) {
		h.t.Errorf("session names = %q, want %q", got, want)
	}
}

func given(name string) string {
	return `{"type":"custom-title","customTitle":"` + name + `"}`
}

func TestATabNamedByHandNamesItsSession(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	h.poll()
	h.renameTab("billing migration")

	h.wantNames(firstSession, "billing migration")
}

func TestSessionsAreNotNamedByDefault(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	readstest.Transcript(t, home, firstSession, generated)

	cfg := sessionConfig(home)
	cfg.NameSessions = testConfig().NameSessions

	h := startNaming(t, sessionClient(), cfg, home)
	h.poll()
	h.renameTab("billing migration")

	h.wantNames(firstSession)
}

func TestAutoTitlesOwnTitleIsNeverGivenToASession(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	h.polls(3)

	if got := lastLabel(h.harness, "wE:t1"); got != "dashboard › claude › Fix OAuth redirect" {
		t.Fatalf("label = %q, want the tab named", got)
	}

	h.wantNames(firstSession)
}

func TestRenamingTheTabAgainRenamesTheSession(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	h.poll()
	h.renameTab("billing migration")
	h.renameTab("invoices")

	h.wantNames(firstSession, "billing migration", "invoices")
}

func TestATabRenameOutranksTheNameTheSessionHad(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated, given("redirects"))
	h.poll()
	h.renameTab("billing migration")

	h.wantNames(firstSession, "redirects", "billing migration")
}

func TestALaterRenameInTheAgentIsLeftAlone(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	h.poll()
	h.renameTab("billing migration")
	h.renameInAgent("refunds")

	h.wantNames(firstSession, "billing migration", "refunds")
}

func TestASessionAlreadyCarryingTheNameIsLeftAlone(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated, given("billing migration"))
	h.poll()
	h.renameTab("billing migration")

	h.wantNames(firstSession, "billing migration")
}

func TestASessionStartedInANamedTabTakesItsName(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	h.poll()
	h.renameTab("billing migration")

	readstest.Transcript(t, h.home, secondSession, generated)
	h.client.SetPane(sessionPane("wE:p1", secondSession))
	h.polls(2)

	h.wantNames(firstSession, "billing migration")
	h.wantNames(secondSession, "billing migration")
}

func TestANamedSessionResumedInANamedTabKeepsItsName(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	h.poll()
	h.renameTab("billing migration")

	readstest.Transcript(t, h.home, secondSession, generated, given("refunds"))
	h.client.SetPane(sessionPane("wE:p1", secondSession))
	h.polls(2)

	h.wantNames(secondSession, "refunds")
}

func TestASessionIsNamedOnceItsTranscriptAppears(t *testing.T) {
	t.Parallel()

	h := startSession(t)
	h.poll()
	h.renameTab("billing migration")
	h.transcriptAppears(firstSession, generated)

	h.wantNames(firstSession, "billing migration")
}

func TestATabRenamedRightAfterClearNamesTheNewSession(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	h.poll()
	h.renameTab("billing migration")

	h.labelTab("invoices")
	h.wait(tabRenameWait - time.Millisecond)
	h.wantNames(firstSession, "billing migration")

	readstest.Transcript(t, h.home, secondSession, generated, given("billing migration"))
	h.switchSession(secondSession)
	h.wantNames(secondSession, "billing migration")

	h.wait(time.Millisecond)
	h.wantNames(firstSession, "billing migration")
	h.wantNames(secondSession, "billing migration", "invoices")
}

func TestAClearDuringTheWaitNamesTheNewSessionThoughTheClientReusesItsReads(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	readstest.Transcript(t, h.home, secondSession, generated, given("billing migration"))
	h.poll()
	h.renameTab("billing migration")
	h.labelTab("invoices")

	h.client.ReuseSessions()
	h.wait(time.Second)
	h.client.SetPane(sessionPane("wE:p1", secondSession))
	h.wait(tabRenameWait - time.Second)
	h.poll()

	h.wantNames(firstSession, "billing migration")
	h.wantNames(secondSession, "billing migration", "invoices")
}

func TestAnUnansweredRereadNamesNoSessionUntilOneIsAnswered(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated, given("billing migration"))
	readstest.Transcript(t, h.home, secondSession, generated, given("billing migration"))
	h.poll()
	h.labelTab("invoices")

	h.client.ReuseSessions()
	h.wait(time.Second)
	h.client.SetPane(sessionPane("wE:p1", secondSession))
	h.client.FailNextSessionReread(errors.New("ps failed"))
	h.wait(tabRenameWait - time.Second)
	h.wantNames(firstSession, "billing migration")

	h.polls(3)
	h.wantNames(firstSession, "billing migration")
	h.wantNames(secondSession, "billing migration", "invoices")
}

func TestAClearWhileASecondAgentIsInTheTabNamesTheNewSession(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated, given("billing migration"))
	readstest.Transcript(t, h.home, secondSession, generated, given("billing migration"))
	h.poll()
	h.labelTab("invoices")

	h.client.ReuseSessions()
	h.client.SetPane(sessionPane("wE:p2", ""))
	h.wait(time.Second)
	h.client.SetPane(sessionPane("wE:p1", secondSession))
	h.wait(tabRenameWait - time.Second)
	h.client.ClosePane("wE:p2")
	h.polls(3)

	h.wantNames(firstSession, "billing migration")
	h.wantNames(secondSession, "billing migration", "invoices")
}

func TestANamedSessionResumedBesideASecondAgentKeepsItsName(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	readstest.Transcript(t, h.home, secondSession, generated, given("refunds"))
	h.poll()
	h.labelTab("billing migration")
	h.client.SetPane(sessionPane("wE:p2", ""))
	h.wait(tabRenameWait)

	h.client.ReuseSessions()
	h.wait(tabRenameWait)
	h.client.SetPane(sessionPane("wE:p1", secondSession))
	h.client.ClosePane("wE:p2")
	h.polls(3)

	h.wantNames(firstSession)
	h.wantNames(secondSession, "refunds")
}

func TestANamedSessionResumedLongAfterTheRenameKeepsItsName(t *testing.T) {
	t.Parallel()

	h := startSession(t)
	h.poll()
	h.renameTab("billing migration")

	h.client.ReuseSessions()
	h.poll()
	readstest.Transcript(t, h.home, secondSession, generated, given("refunds"))
	h.client.SetPane(sessionPane("wE:p1", secondSession))
	h.transcriptAppears(firstSession, generated, given("redirects"))
	h.wantNames(firstSession, "redirects", "billing migration")

	h.client.ReuseSessions()
	h.wait(tabRenameWait)
	h.poll()

	h.wantNames(firstSession, "redirects", "billing migration")
	h.wantNames(secondSession, "refunds")
}

func TestANamedSessionResumedWhilePollsWereStoppedKeepsItsName(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	readstest.Transcript(t, h.home, secondSession, generated, given("refunds"))
	h.poll()
	h.labelTab("billing migration")

	h.client.SetPane(sessionPane("wE:p1", secondSession))
	h.wait(waitReadsExpireBy)
	h.polls(2)

	h.wantNames(firstSession)
	h.wantNames(secondSession, "refunds")
}

func TestAClearInATabNotYetClaimedNamesTheNewSession(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	cfg := sessionConfig(home)
	cfg.SessionOnly = true

	h := namingHarness(startSessionConfigured(t, sessionClient(), cfg), home)
	h.polls(2)
	h.labelTab("invoices")

	h.client.ReuseSessions()
	h.wait(time.Second)
	h.client.SetPane(sessionPane("wE:p1", secondSession))
	h.wait(tabRenameWait - time.Second)
	h.poll()

	readstest.Transcript(t, home, secondSession, generated, given("billing migration"))
	h.app.reads = newTestApp(t, cfg).reads
	h.polls(3)

	h.wantNames(secondSession, "billing migration", "invoices")
}

func TestAFailedRenameIsTriedAgainOnceTheSessionIsResumed(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	h.poll()

	path := h.transcript(firstSession)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}

	h.renameTab("billing migration")

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	readstest.Transcript(t, h.home, firstSession, generated)
	h.switchSession("")
	h.switchSession(firstSession)

	h.wantNames(firstSession, "billing migration")
}

func TestAClearInTheLastPollOfTheWaitNamesTheNewSession(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated, given("billing migration"))
	readstest.Transcript(t, h.home, secondSession, generated, given("billing migration"))
	h.poll()
	h.labelTab("invoices")
	h.client.SetPane(sessionPane("wE:p1", secondSession))
	h.wait(tabRenameWait)
	h.poll()

	h.wantNames(firstSession, "billing migration")
	h.wantNames(secondSession, "billing migration", "invoices")
}

func TestASessionThatComesBackStillTakesTheNameItWaitedFor(t *testing.T) {
	t.Parallel()

	h := startSession(t)
	h.poll()
	h.renameTab("billing migration")
	h.switchSession("")
	h.switchSession(firstSession)
	h.transcriptAppears(firstSession, generated, given("redirects"))

	h.wantNames(firstSession, "redirects", "billing migration")
}

func TestASessionAwayAsTheWaitEndsStillTakesTheName(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated, given("redirects"))
	h.poll()
	h.labelTab("billing migration")
	h.switchSession("")
	h.wait(tabRenameWait)
	h.switchSession(firstSession)

	h.wantNames(firstSession, "redirects", "billing migration")
}

func TestASessionQuitInThePollOfTheRenameStillTakesTheNameOnceBack(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated, given("redirects"))
	h.poll()
	h.client.SetPane(sessionPane("wE:p1", ""))
	h.renameTab("billing migration")
	h.switchSession(firstSession)

	h.wantNames(firstSession, "redirects", "billing migration")
}

func TestASessionClearedIntoDuringTheWaitIsTheOneTheNameWaitsFor(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	h.poll()
	h.labelTab("invoices")
	h.switchSession(secondSession)
	h.wait(tabRenameWait)
	h.switchSession("")
	h.switchSession(secondSession)
	h.transcriptAppears(secondSession, generated, given("billing migration"))

	h.wantNames(firstSession)
	h.wantNames(secondSession, "billing migration", "invoices")
}

func TestASessionStartedInATabRenamedOnceEmptyWaitsForNothing(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	readstest.Transcript(t, h.home, secondSession, generated)
	h.poll()
	h.labelTab("billing migration")
	h.switchSession("")
	h.labelTab("invoices")
	h.switchSession(secondSession)

	h.wantNames(secondSession, "invoices")
}

func TestANamedSessionResumedOnceTheAgentHasQuitKeepsItsName(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	readstest.Transcript(t, h.home, secondSession, generated, given("refunds"))
	h.poll()
	h.labelTab("billing migration")
	h.switchSession("")
	h.wait(tabRenameWait)
	h.switchSession(secondSession)
	h.poll()

	h.wantNames(secondSession, "refunds")
}

func TestAClosedTabTakesItsPendingNameWithIt(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	readstest.Transcript(t, h.home, secondSession, generated, given("refunds"))
	h.poll()
	h.labelTab("billing migration")
	h.client.CloseTab("wE:t1")
	h.client.ClosePane("wE:p1")
	h.poll()

	h.client.SetPane(sessionPane("wE:p1", secondSession))
	h.labelTab("billing migration")
	h.wait(tabRenameWait)

	h.wantNames(firstSession)
	h.wantNames(secondSession, "refunds")
}

func TestATabRenamedBeforeTheTranscriptAppearsReplacesTheInheritedName(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	h.poll()
	h.renameTab("billing migration")
	h.switchSession(secondSession)
	h.renameTab("invoices")
	h.transcriptAppears(secondSession, generated, given("billing migration"))

	h.wantNames(firstSession, "billing migration")
	h.wantNames(secondSession, "billing migration", "invoices")
}

func TestATabClaimedOnlyOnceItsSessionHasATitleStillReplacesTheInheritedName(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	readstest.Transcript(t, home, firstSession, generated)

	cfg := sessionConfig(home)
	cfg.SessionOnly = true

	h := namingHarness(startSessionConfigured(t, sessionClient(), cfg), home)
	h.polls(2)
	h.renameTab("billing migration")
	h.switchSession(secondSession)
	h.renameTab("invoices")

	readstest.Transcript(t, home, secondSession, generated, given("billing migration"))
	h.app.reads = newTestApp(t, cfg).reads
	h.polls(3)

	h.wantNames(secondSession, "billing migration", "invoices")
}

func TestATabRenamedBeforeANamedSessionIsResumedDoesNotReplaceItsName(t *testing.T) {
	t.Parallel()

	h := startSession(t)
	h.poll()
	h.renameTab("scratch")

	readstest.Transcript(t, h.home, secondSession, generated, given("refunds"))
	h.switchSession(secondSession)
	h.wait(tabRenameWait)

	h.wantNames(secondSession, "refunds")
}

func TestATabNamedWithoutASessionDoesNotReplaceTheNameOfOneResumedInIt(t *testing.T) {
	t.Parallel()

	h := startSession(t)
	h.switchSession("")
	h.labelTab("scratch")

	readstest.Transcript(t, h.home, secondSession, generated, given("refunds"))
	h.switchSession(secondSession)
	h.wait(tabRenameWait)

	h.wantNames(secondSession, "refunds")
}

func TestOnlyTheLastOfTwoQuickTabRenamesIsWritten(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	h.poll()
	h.labelTab("billing")
	h.wait(tabRenameWait - time.Millisecond)
	h.labelTab("billing migration")
	h.wait(tabRenameWait - time.Millisecond)
	h.wantNames(firstSession)

	h.wait(time.Millisecond)
	h.wantNames(firstSession, "billing migration")
}

func TestASessionIsNamedOnceClaudeHasFinishedItsLine(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	h.poll()
	h.appendToTranscript(`{"type":"assis`)
	h.renameTab("billing migration")
	h.appendToTranscript(`tant"}` + "\n")
	h.poll()

	h.wantNames(firstSession, "billing migration")
}

func TestNamingSessionsWithoutTranscriptsReadsNothingOfANamedTab(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	readstest.Transcript(t, home, firstSession, generated)

	cfg := sessionConfig(home)
	cfg.ReadSessions = false

	h := startNaming(t, sessionClient(), cfg, home)
	h.poll()
	h.renameTab("billing migration")

	before := h.client.ProcessReads()

	drawn := sessionPane("wE:p1", secondSession)
	for range 3 {
		drawn.Revision++
		h.client.SetPane(drawn)
		h.poll()
	}

	if got := h.client.ProcessReads(); got != before {
		t.Errorf("process reads = %d, want the %d made before", got, before)
	}

	h.wantNames(firstSession)
}

func TestARestartDoesNotNameASessionAgain(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	readstest.Transcript(t, home, firstSession, generated)

	cfg := sessionConfig(home)
	cfg.ManualPath = filepath.Join(t.TempDir(), "manual-names.json")

	client := sessionClient()
	h := startNaming(t, client, cfg, home)
	h.poll()
	h.renameTab("billing migration")
	h.renameInAgent("refunds")

	restarted := startNaming(t, client, cfg, home)
	restarted.polls(2)

	restarted.wantNames(firstSession, "billing migration", "refunds")
}

func TestATabWithSeveralAgentsNamesNoSession(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	readstest.Transcript(t, h.home, secondSession, generated)
	h.client.SetPane(sessionPane("wE:p2", secondSession))
	h.poll()
	h.renameTab("billing migration")

	h.wantNames(firstSession)
	h.wantNames(secondSession)
}

func TestAShellBesideTheAgentDoesNotStopItsSessionBeingNamed(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	h.client.SetPane(herdr.PaneInfo{
		PaneID: "wE:p2", TabID: "wE:t1", CWD: dashboard, Focused: true,
	})
	h.poll()
	h.renameTab("billing migration")

	h.wantNames(firstSession, "billing migration")
}

func TestClearingATabsNameLeavesTheSessionsAlone(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	h.poll()
	h.renameTab("billing migration")
	h.renameTab("")

	h.wantNames(firstSession, "billing migration")
}

func TestATabNameIsCleanedBeforeASessionTakesIt(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	h.poll()
	h.renameTab("\x1b[31mbilling\nmigration\x1b[0m")

	h.wantNames(firstSession, "billing migration")
}

func TestATabNameWithNothingToShowNamesNoSession(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated, given("redirects"))
	h.poll()
	h.renameTab("\u200b")

	h.wantNames(firstSession, "redirects")
}

func TestAFailedSessionRenameIsNotRepeatedEveryPoll(t *testing.T) {
	t.Parallel()

	h := startSession(t, generated)
	h.poll()

	path := h.transcript(firstSession)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}

	h.renameTab("billing migration")

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	readstest.Transcript(t, h.home, firstSession, generated)
	h.poll()
	h.wantNames(firstSession)

	h.renameTab("invoices")
	h.wantNames(firstSession, "invoices")
}
