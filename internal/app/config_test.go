package app

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kryptamine/herdr-auto-title/internal/resolver"
)

// setHome points os.UserHomeDir at dir. Unix reads HOME and Windows reads
// USERPROFILE, and setting both spares every fixture from knowing which.
func setHome(t *testing.T, dir string) {
	t.Helper()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
}

// isolate takes a test off the developer's machine: the home decides where
// the configuration file is looked for, and every variable Auto Title reads
// is removed so the test sees only what it sets.
func isolate(t *testing.T) {
	t.Helper()

	home := t.TempDir()
	setHome(t, home)
	// Looked in before the home on every platform, so the home alone does not
	// isolate anything until both point elsewhere.
	t.Setenv(envXDGConfigHome, "")
	t.Setenv("AppData", filepath.Join(home, "AppData", "Roaming"))

	names := []string{
		EnvDebug, EnvPoll, EnvMaxLength, EnvBranchMax, EnvDirectoryMax,
		EnvPosition, EnvManual, EnvTranscript, EnvSessionOnly, EnvAgentName, EnvPanes,
		EnvPreferAgent, EnvPaneID, EnvAgentHandle, EnvIcons, EnvAgentStatus, EnvDistinct,
		EnvWorkspaces, EnvWorkspaceMaxLength, EnvNameSessions,
		// Claude Code's own variable is cleared with ours: it now decides a
		// Config field, so a developer's real home would otherwise be read.
		EnvClaudeDirs, EnvClaudeConfigDir, EnvCodexHome, EnvForeignProcesses,
		EnvGrokConfigDir,
		EnvHermesHome, EnvHermesHomes,
	}

	for _, name := range names {
		// Setenv first for its cleanup, which then also undoes what the
		// configuration file sets; an empty variable is not an absent one.
		t.Setenv(name, "")

		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}
}

// writeConfig puts contents where loadConfig looks for the configuration file.
func writeConfig(t *testing.T, contents string) {
	t.Helper()

	path := ownPath(configFile)
	if path == "" {
		t.Fatal("no configuration directory")
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSessionOnlyIsOptIn(t *testing.T) {
	isolate(t)

	cfg, warnings := loadConfig()
	if len(warnings) != 0 || cfg.SessionOnly {
		t.Fatalf("default session-only = %v, warnings = %v", cfg.SessionOnly, warnings)
	}

	t.Setenv(EnvSessionOnly, "true")

	cfg, warnings = loadConfig()
	if len(warnings) != 0 || !cfg.SessionOnly {
		t.Fatalf("opt-in session-only = %v, warnings = %v", cfg.SessionOnly, warnings)
	}
}

func TestSessionOnlyWithoutTranscriptsWarns(t *testing.T) {
	isolate(t)
	t.Setenv(EnvSessionOnly, "true")
	t.Setenv(EnvTranscript, "false")

	if _, warnings := loadConfig(); len(warnings) != 1 ||
		!strings.Contains(warnings[0], EnvSessionOnly) {
		t.Fatalf("warnings = %v, want one naming %s", warnings, EnvSessionOnly)
	}
}

func TestNamingSessionsIsOptIn(t *testing.T) {
	isolate(t)

	cfg, warnings := loadConfig()
	if len(warnings) != 0 || cfg.NameSessions {
		t.Fatalf("default name-sessions = %v, warnings = %v", cfg.NameSessions, warnings)
	}

	t.Setenv(EnvNameSessions, "true")

	cfg, warnings = loadConfig()
	if len(warnings) != 0 || !cfg.NameSessions {
		t.Fatalf("opt-in name-sessions = %v, warnings = %v", cfg.NameSessions, warnings)
	}
}

func TestNamingSessionsWithoutTranscriptsWarns(t *testing.T) {
	isolate(t)
	t.Setenv(EnvNameSessions, "true")
	t.Setenv(EnvTranscript, "false")

	if _, warnings := loadConfig(); len(warnings) != 1 ||
		!strings.Contains(warnings[0], EnvNameSessions) {
		t.Fatalf("warnings = %v, want one naming %s", warnings, EnvNameSessions)
	}
}

//nolint:paralleltest // configuration is read from the environment
func TestLoadConfigDefaults(t *testing.T) {
	isolate(t)

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}

	if cfg.Debug {
		t.Error("debug is on by default")
	}

	if cfg.Poll != DefaultPoll {
		t.Errorf("poll = %s, want %s", cfg.Poll, DefaultPoll)
	}

	if cfg.MaxLength != resolver.DefaultMaxLength {
		t.Errorf("max length = %d, want %d", cfg.MaxLength, resolver.DefaultMaxLength)
	}

	if cfg.BranchMax != resolver.DefaultBranchMaxLength {
		t.Errorf("branch max = %d, want %d", cfg.BranchMax, resolver.DefaultBranchMaxLength)
	}

	if !cfg.ShowPosition {
		t.Error("positions are off by default")
	}

	if cfg.ShowAgentName {
		t.Error("agent names are shown by default")
	}

	if !cfg.RenamePanes {
		t.Error("panes are not named by default")
	}

	if cfg.ShowPaneID {
		t.Error("pane IDs are shown by default")
	}

	if cfg.DistinctTitles {
		t.Error("twin titles are qualified by default")
	}

	if cfg.ShowAgentHandle {
		t.Error("agent handles are shown by default")
	}

	if cfg.ShowIcons {
		t.Error("icons are shown by default")
	}

	if cfg.ShowAgentStatus {
		t.Error("agent status is shown by default")
	}

	if home, _ := os.UserHomeDir(); cfg.Home != home {
		t.Errorf("home = %q, want %q", cfg.Home, home)
	}
}

func TestLoadConfigTurnsPositionsOff(t *testing.T) {
	isolate(t)
	t.Setenv(EnvPosition, "false")

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}

	if cfg.ShowPosition {
		t.Error("positions are on despite being disabled")
	}
}

func TestLoadConfigTurnsTheAgentNameOn(t *testing.T) {
	isolate(t)
	t.Setenv(EnvAgentName, "true")

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}

	if !cfg.ShowAgentName {
		t.Error("agent names are hidden despite being enabled")
	}
}

func TestLoadConfigTurnsPaneNamingOff(t *testing.T) {
	// The way back to the goto panel Herdr draws on its own, for a user who
	// read the column of agent names as what it was for.
	isolate(t)
	t.Setenv(EnvPanes, "false")

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}

	if cfg.RenamePanes {
		t.Error("panes are named despite being turned off")
	}
}

func TestLoadConfigTurnsPaneIDsOn(t *testing.T) {
	isolate(t)
	t.Setenv(EnvPaneID, "true")

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}

	if !cfg.ShowPaneID {
		t.Error("pane IDs are hidden despite being turned on")
	}
}

func TestLoadConfigTurnsDistinctTitlesOn(t *testing.T) {
	isolate(t)
	t.Setenv(EnvDistinct, "true")

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}

	if !cfg.DistinctTitles {
		t.Error("twin titles are left alike despite being turned on")
	}
}

func TestLoadConfigTurnsAgentHandlesOn(t *testing.T) {
	isolate(t)
	t.Setenv(EnvAgentHandle, "true")

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}

	if !cfg.ShowAgentHandle {
		t.Error("agent handles are hidden despite being turned on")
	}
}

func TestLoadConfigTurnsIconsOn(t *testing.T) {
	isolate(t)
	t.Setenv(EnvIcons, "true")

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}

	if !cfg.ShowIcons {
		t.Error("icons are hidden despite being turned on")
	}
}

func TestLoadConfigTurnsAgentStatusOn(t *testing.T) {
	isolate(t)
	t.Setenv(EnvAgentStatus, "true")

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}

	if !cfg.ShowAgentStatus {
		t.Error("agent status is hidden despite being turned on")
	}
}

func TestLoadConfigFromEnvironment(t *testing.T) {
	isolate(t)
	t.Setenv(EnvDebug, "true")
	t.Setenv(EnvPoll, "250")
	t.Setenv(EnvMaxLength, "32")
	t.Setenv(EnvBranchMax, "20")

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}

	if !cfg.Debug {
		t.Error("debug is off despite being enabled")
	}

	if cfg.Poll != 250*time.Millisecond {
		t.Errorf("poll = %s, want 250ms", cfg.Poll)
	}

	if cfg.MaxLength != 32 {
		t.Errorf("max length = %d, want 32", cfg.MaxLength)
	}

	if cfg.BranchMax != 20 {
		t.Errorf("branch max = %d, want 20", cfg.BranchMax)
	}
}

func TestABranchWidthOfZeroIsAValue(t *testing.T) {
	// Zero is how branches are turned off, so it must pass where zero is
	// rejected everywhere else — and without a warning.
	isolate(t)
	t.Setenv(EnvBranchMax, "0")

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}

	if cfg.BranchMax != 0 {
		t.Errorf("branch max = %d, want 0", cfg.BranchMax)
	}
}

//nolint:paralleltest // configuration is read from the environment
func TestADirectoryIsUnboundedByDefault(t *testing.T) {
	isolate(t)

	cfg, _ := loadConfig()
	if cfg.DirectoryMax != 0 || cfg.HideDirectory {
		t.Errorf(
			"directory max = %d, hidden = %v, want neither",
			cfg.DirectoryMax,
			cfg.HideDirectory,
		)
	}
}

func TestANegativeDirectoryWidthIsRejected(t *testing.T) {
	isolate(t)
	t.Setenv(EnvDirectoryMax, "-1")

	cfg, warnings := loadConfig()
	if cfg.DirectoryMax != 0 || cfg.HideDirectory {
		t.Errorf(
			"directory max = %d, hidden = %v, want neither",
			cfg.DirectoryMax,
			cfg.HideDirectory,
		)
	}

	if len(warnings) != 1 {
		t.Errorf("warnings = %v, want one", warnings)
	}
}

func TestADirectoryWidthOfZeroHidesIt(t *testing.T) {
	isolate(t)
	t.Setenv(EnvDirectoryMax, "0")

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}

	if !cfg.HideDirectory {
		t.Error("the directory is shown despite a width of zero")
	}
}

func TestANegativeBranchWidthIsRejected(t *testing.T) {
	isolate(t)
	t.Setenv(EnvBranchMax, "-1")

	cfg, warnings := loadConfig()
	if cfg.BranchMax != resolver.DefaultBranchMaxLength {
		t.Errorf("branch max = %d, want the default", cfg.BranchMax)
	}

	if len(warnings) != 1 {
		t.Fatalf("warnings = %v, want one", warnings)
	}

	if !strings.Contains(warnings[0], "cannot be negative") {
		t.Errorf("warning %q does not say what is wrong", warnings[0])
	}
}

func TestLoadConfigKeepsDefaultsOnBadValues(t *testing.T) {
	isolate(t)
	t.Setenv(EnvDebug, "yes please")
	t.Setenv(EnvPoll, "-5")
	t.Setenv(EnvMaxLength, "plenty")

	cfg, warnings := loadConfig()
	if len(warnings) != 3 {
		t.Errorf("warnings = %v, want one per bad value", warnings)
	}

	if cfg.Debug {
		t.Error("debug was enabled by an unparseable value")
	}

	if cfg.Poll != DefaultPoll {
		t.Errorf("poll = %s, want the default %s", cfg.Poll, DefaultPoll)
	}

	if cfg.MaxLength != resolver.DefaultMaxLength {
		t.Errorf("max length = %d, want the default %d", cfg.MaxLength, resolver.DefaultMaxLength)
	}
}

func TestAnUnusableValueIsReportedInFull(t *testing.T) {
	isolate(t)
	t.Setenv(EnvMaxLength, "0")

	cfg, warnings := loadConfig()
	if cfg.MaxLength != resolver.DefaultMaxLength {
		t.Errorf("max length = %d, want the default %d", cfg.MaxLength, resolver.DefaultMaxLength)
	}

	if len(warnings) != 1 {
		t.Fatalf("warnings = %v, want one", warnings)
	}
	// The warning has to say which variable, what was in it, and what is being
	// used instead — it is all the user gets.
	for _, want := range []string{EnvMaxLength, `"0"`, "must be positive", strconv.Itoa(resolver.DefaultMaxLength)} {
		if !strings.Contains(warnings[0], want) {
			t.Errorf("warning %q does not mention %q", warnings[0], want)
		}
	}
}

//nolint:paralleltest // configuration is read from the environment
func TestLoadConfigReadsTheFile(t *testing.T) {
	isolate(t)
	writeConfig(t, `# every setting the file can carry
HERDR_AUTO_TITLE_DEBUG=true
HERDR_AUTO_TITLE_POLL_MS=800
HERDR_AUTO_TITLE_MAX_LENGTH=32
HERDR_AUTO_TITLE_BRANCH_MAX=0
HERDR_AUTO_TITLE_POSITION=false
HERDR_AUTO_TITLE_TRANSCRIPT=false
HERDR_AUTO_TITLE_AGENT_NAME=true
HERDR_AUTO_TITLE_MANUAL_FILE=/tmp/names.json
`)

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}

	if !cfg.Debug {
		t.Error("debug is off despite the file enabling it")
	}

	if cfg.Poll != 800*time.Millisecond {
		t.Errorf("poll = %s, want 800ms", cfg.Poll)
	}

	if cfg.MaxLength != 32 {
		t.Errorf("max length = %d, want 32", cfg.MaxLength)
	}

	if cfg.BranchMax != 0 {
		t.Errorf("branch max = %d, want 0", cfg.BranchMax)
	}

	if cfg.ShowPosition {
		t.Error("positions are on despite the file turning them off")
	}

	if cfg.ReadSessions {
		t.Error("transcripts are read despite the file turning them off")
	}

	if !cfg.ShowAgentName {
		t.Error("agent names are hidden despite the file turning them on")
	}

	if cfg.ManualPath != "/tmp/names.json" {
		t.Errorf("manual path = %q, want the one the file names", cfg.ManualPath)
	}
}

func TestTheEnvironmentBeatsTheFile(t *testing.T) {
	// The file is where a setting lives permanently; the environment is how it
	// is overridden for one run, which is what `make run` does with debug.
	isolate(t)
	writeConfig(t, "HERDR_AUTO_TITLE_POLL_MS=800\n")
	t.Setenv(EnvPoll, "250")

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}

	if cfg.Poll != 250*time.Millisecond {
		t.Errorf("poll = %s, want the 250ms the environment asked for", cfg.Poll)
	}
}

//nolint:paralleltest // configuration is read from the environment
func TestAMissingConfigFileIsSilent(t *testing.T) {
	isolate(t)

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}

	if cfg.Poll != DefaultPoll {
		t.Errorf("poll = %s, want the default %s", cfg.Poll, DefaultPoll)
	}
}

//nolint:paralleltest // configuration is read from the environment
func TestABrokenConfigFileCostsTheWholeFile(t *testing.T) {
	// godotenv parses the file or nothing, so a good line next to a bad one is
	// lost with it. The warning is all the user gets.
	isolate(t)
	writeConfig(t, "HERDR_AUTO_TITLE_POLL_MS=800\nHERDR_AUTO_TITLE_MAX_LENGTH=\"32\n")

	cfg, warnings := loadConfig()
	if len(warnings) != 1 {
		t.Fatalf("warnings = %v, want one", warnings)
	}

	if !strings.Contains(warnings[0], configFile) {
		t.Errorf("warning %q does not name the file", warnings[0])
	}

	if cfg.Poll != DefaultPoll {
		t.Errorf("poll = %s, want the default %s", cfg.Poll, DefaultPoll)
	}

	if cfg.MaxLength != resolver.DefaultMaxLength {
		t.Errorf("max length = %d, want the default %d", cfg.MaxLength, resolver.DefaultMaxLength)
	}
}

//nolint:paralleltest // configuration is read from the environment
func TestAKeyOfSomeoneElsesIsIgnored(t *testing.T) {
	// godotenv puts every key in the file into the environment; only the ones
	// Auto Title reads mean anything to it.
	isolate(t)
	writeConfig(t, "HERDR_AUTO_TITLE_POL_MS=800\nSOMETHING_ELSE=1\n")

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}

	if cfg.Poll != DefaultPoll {
		t.Errorf("poll = %s, want the default %s", cfg.Poll, DefaultPoll)
	}
}

func TestAnEmptyManualFileKeepsLocksInMemory(t *testing.T) {
	// The setting is a path and takes no sentinel, so asking for no file is
	// asking for no path. Only LookupEnv can tell that from not asking at all.
	isolate(t)
	t.Setenv(EnvManual, "")

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}

	if cfg.ManualPath != "" {
		t.Errorf("manual path = %q, want none so the locks stay in memory", cfg.ManualPath)
	}
}

//nolint:paralleltest // configuration is read from the environment
func TestAnUnsetManualFileKeepsTheDefault(t *testing.T) {
	isolate(t)

	cfg, _ := loadConfig()
	if want := ownPath(manualFile); cfg.ManualPath != want {
		t.Errorf("manual path = %q, want the default %q", cfg.ManualPath, want)
	}
}

// Reporting costs nothing until the user's sidebar rows ask for a topic, so it
// is on by default, and it no longer needs a file: nothing it writes is judged.
func TestWorkspaceTopicsAreReportedByDefault(t *testing.T) {
	isolate(t)
	t.Setenv(EnvManual, "")

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}

	if !cfg.ReportWorkspaces {
		t.Error("topics are not reported by default")
	}

	t.Setenv(EnvWorkspaces, "false")

	if cfg, _ = loadConfig(); cfg.ReportWorkspaces {
		t.Errorf("%s=false left reporting on", EnvWorkspaces)
	}

	t.Setenv(EnvWorkspaces, "true")

	if cfg, _ = loadConfig(); !cfg.ReportWorkspaces {
		t.Errorf("%s=true turned reporting off", EnvWorkspaces)
	}
}

// Unset, the topic's width is Herdr's to fit, and zero is how that is spelled:
// a user cannot set it, since zero is not a width.
//
//nolint:paralleltest // configuration is read from the environment
func TestATopicIsUnboundUnlessAWidthIsSet(t *testing.T) {
	isolate(t)

	for _, test := range []struct {
		raw      string
		want     int
		warnings int
	}{
		{raw: "", want: 0},
		{raw: "30", want: 30},
		{raw: "0", want: 0, warnings: 1},
	} {
		t.Setenv(EnvWorkspaceMaxLength, test.raw)

		cfg, warnings := loadConfig()
		if cfg.WorkspaceMaxLength != test.want || len(warnings) != test.warnings {
			t.Errorf("%s=%q: width %d with warnings %v, want %d with %d",
				EnvWorkspaceMaxLength, test.raw, cfg.WorkspaceMaxLength, warnings,
				test.want, test.warnings)
		}

		if cfg.MaxLength != resolver.DefaultMaxLength {
			t.Errorf("the topic's bound moved the tab bar's to %d", cfg.MaxLength)
		}
	}
}

func TestLoadConfigWarnsAboutAConfigHomeItCannotUse(t *testing.T) {
	// A home that is not a directory is reported, and the homes named beside
	// it are still read.
	isolate(t)
	// A usable home comes from t.TempDir() rather than a literal: a POSIX path
	// is not absolute on Windows, so a literal one would name nothing there and
	// the test would measure the platform instead of the rule.
	usable := t.TempDir()
	missing := filepath.Join(t.TempDir(), "never-created")
	t.Setenv(EnvClaudeDirs, strings.Join(
		[]string{missing, usable},
		string(os.PathListSeparator),
	))

	cfg, warnings := loadConfig()
	if len(warnings) != 1 {
		t.Fatalf("warnings = %v, want the unusable home alone reported", warnings)
	}

	// The warning quotes the path, which escapes a Windows separator, so the
	// quoted spelling is what to look for.
	if !strings.Contains(warnings[0], strconv.Quote(missing)) {
		t.Errorf("warning = %q, want the home it cannot read named", warnings[0])
	}

	// The warning is advisory: the home is still searched, because the user can
	// create it a minute after the plugin started.
	// The home Claude Code names itself comes first, then the entries added.
	if want := []string{claudeHome(), missing, usable}; !slices.Equal(cfg.ClaudeDirs, want) {
		t.Errorf("ClaudeDirs = %q, want %q", cfg.ClaudeDirs, want)
	}
}

// A trailing separator is what both tab completion and $PWD produce, and it
// names the same directory, so it is cleaned rather than complained about.
func TestAConfigHomeWrittenWithATrailingSeparatorIsRead(t *testing.T) {
	isolate(t)
	home := t.TempDir()
	t.Setenv(EnvClaudeDirs, home+string(os.PathSeparator))

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v, want none for a home that exists", warnings)
	}

	if want := []string{claudeHome(), home}; !slices.Equal(cfg.ClaudeDirs, want) {
		t.Errorf("ClaudeDirs = %q, want the cleaned home in %q", cfg.ClaudeDirs, want)
	}
}

func TestLoadConfigAcceptsConfigHomesItCanUse(t *testing.T) {
	isolate(t)
	t.Setenv(EnvClaudeDirs, t.TempDir())

	if _, warnings := loadConfig(); len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
}

func TestForeignProcessesFromEnv(t *testing.T) {
	isolate(t)
	t.Setenv(EnvForeignProcesses, "foo"+string(filepath.ListSeparator)+"bar")

	cfg, warnings := loadConfig()
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v, want none", warnings)
	}

	if want := []string{"foo", "bar"}; !slices.Equal(cfg.ForeignProcesses, want) {
		t.Errorf("ForeignProcesses = %v, want %v", cfg.ForeignProcesses, want)
	}
}

// The two modes' tab ids differ, so sharing a locks file would have each
// overwrite the other's.
func TestForDesktopKeepsItsOwnLocks(t *testing.T) {
	t.Parallel()

	cfg := Config{ManualPath: "/state/manual.json", Poll: time.Second}

	got := cfg.ForDesktop()
	if got.ManualPath != "/state/manual.json.desktop" {
		t.Errorf("ManualPath = %q", got.ManualPath)
	}

	if got.Poll != time.Second {
		t.Errorf("Poll = %v, want it left alone", got.Poll)
	}

	if cfg.ManualPath != "/state/manual.json" {
		t.Error("the configuration it was made from changed")
	}
}

// An empty path keeps the locks in memory, which a suffix would turn into a file.
func TestForDesktopKeepsLocksInMemoryWhenAsked(t *testing.T) {
	t.Parallel()

	if got := (Config{}).ForDesktop().ManualPath; got != "" {
		t.Errorf("ManualPath = %q, want empty", got)
	}
}
