package app

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"github.com/kryptamine/herdr-auto-title/internal/resolver"
)

// Environment variables Auto Title reads. The configuration file holds the
// same names; see docs/architecture/configuration.md.
const (
	EnvDebug        = "HERDR_AUTO_TITLE_DEBUG"
	EnvPoll         = "HERDR_AUTO_TITLE_POLL_MS"
	EnvMaxLength    = "HERDR_AUTO_TITLE_MAX_LENGTH"
	EnvBranchMax    = "HERDR_AUTO_TITLE_BRANCH_MAX"
	EnvDirectoryMax = "HERDR_AUTO_TITLE_DIRECTORY_MAX"
	EnvPosition     = "HERDR_AUTO_TITLE_POSITION"
	EnvManual       = "HERDR_AUTO_TITLE_MANUAL_FILE"
	EnvTranscript   = "HERDR_AUTO_TITLE_TRANSCRIPT"
	EnvAgentName    = "HERDR_AUTO_TITLE_AGENT_NAME"
	EnvPanes        = "HERDR_AUTO_TITLE_PANES"
	EnvPreferAgent  = "HERDR_AUTO_TITLE_PREFER_AGENT"
	EnvPaneID       = "HERDR_AUTO_TITLE_PANE_ID"
	EnvAgentHandle  = "HERDR_AUTO_TITLE_AGENT_HANDLE"
	EnvIcons        = "HERDR_AUTO_TITLE_ICONS"
	EnvAgentStatus  = "HERDR_AUTO_TITLE_AGENT_STATUS"
	EnvDistinct     = "HERDR_AUTO_TITLE_DISTINCT"
	EnvSessionOnly  = "HERDR_AUTO_TITLE_SESSION_ONLY"
	EnvNameSessions = "HERDR_AUTO_TITLE_NAME_SESSIONS"
	EnvCoreLayout   = "HERDR_AUTO_TITLE_CORE_LAYOUT"

	EnvForeignProcesses = "HERDR_AUTO_TITLE_FOREIGN_PROCESSES"

	EnvWorkspaces         = "HERDR_AUTO_TITLE_WORKSPACES"
	EnvWorkspaceMaxLength = "HERDR_AUTO_TITLE_WORKSPACE_MAX_LENGTH"

	EnvClaudeDirs  = "HERDR_AUTO_TITLE_CLAUDE_DIRS"
	EnvHermesHomes = "HERDR_AUTO_TITLE_HERMES_HOMES"
)

// EnvClaudeConfigDir is Claude Code's own variable, not one of ours: it names
// the configuration home Claude Code files its sessions under, and Herdr's
// server passes it through to the plugin. It is read here with every other
// setting so that nothing downstream goes to the environment on its own.
const EnvClaudeConfigDir = "CLAUDE_CONFIG_DIR"

// EnvCodexHome is Codex's own variable, naming the home it keeps sessions in,
// and read here for the same reason.
const EnvCodexHome = "CODEX_HOME"

// EnvGrokConfigDir is Grok Build's own variable, naming the home it files
// sessions under, and read here for the same reason.
const EnvGrokConfigDir = "GROK_CONFIG_DIR"

// EnvHermesHome is Hermes Agent's own variable, naming the home it keeps
// state.db in, and read here for the same reason.
const EnvHermesHome = "HERMES_HOME"

// DefaultPoll is how often the session is read. A six-pane snapshot measured
// 0.47 ms and 6 KB, so twice a second costs about a thousandth of a core, and
// a rename lands while the user is still looking at the tab.
const DefaultPoll = 500 * time.Millisecond

// Config is Auto Title's runtime configuration.
type Config struct {
	Debug bool
	Poll  time.Duration
	// MaxLength and BranchMax are measured in columns of the tab bar rather
	// than in characters: a CJK character or an emoji takes two.
	MaxLength int
	// BranchMax bounds what a git branch may add to a title. Zero leaves
	// branches out of titles entirely.
	BranchMax int
	// DirectoryMax bounds what the pane's directory may add to a title, and
	// zero leaves it unbounded. HideDirectory leaves it out instead, stated
	// this way round so that a Config built without it keeps the directory.
	DirectoryMax  int
	HideDirectory bool
	// ShowPosition puts each tab's position in front of its title, which is
	// the key that switches to that tab.
	ShowPosition bool
	// ManualPath is where tabs the user renamed by hand are remembered across
	// restarts. Empty keeps them in memory only.
	ManualPath string
	// ReadSessions lets a title come from an agent's own session files when
	// the agent has not titled its terminal. They hold what the user has been
	// saying to that agent, so the read can be turned off.
	ReadSessions bool
	// SessionOnly waits for native conversation titles instead of process fallbacks.
	SessionOnly  bool
	NameSessions bool
	// ShowAgentName puts the name of the agent running in a pane in front of
	// what it is working on. Turned off, a pane whose agent has said nothing
	// is named like any other pane in that directory.
	ShowAgentName bool
	// RenamePanes names each pane as well as its tab, which is what Herdr's
	// goto panel lists a pane by. It costs a read per pane rather than per
	// tab — see docs/architecture/poll-loop.md.
	RenamePanes bool
	// CoreLayout uses herdr-core directly when there is no local app window.
	CoreLayout bool
	// PreferAgentPane names a tab after its agent pane even when another pane
	// is focused, so opening an editor beside the agent leaves the title alone.
	PreferAgentPane bool
	// ShowPaneID puts each pane's Herdr ID in front of its label, the handle
	// a script or another agent addresses that pane by. Inert without
	// RenamePanes.
	ShowPaneID bool
	// ShowAgentHandle puts the name the user gave a pane's agent in front of
	// its label. Unlike ShowAgentName it is the user's word for the agent's
	// role, not the agent's kind. Inert without RenamePanes.
	ShowAgentHandle bool
	// ShowIcons puts a Nerd Font icon for what a pane runs in front of its tab
	// and pane labels. Off by default: without such a font each icon is a box.
	ShowIcons bool
	// ShowAgentStatus puts a mark for what a tab's agents are doing in front
	// of its title. Off by default: every change of status is another rename.
	ShowAgentStatus bool
	// DistinctTitles qualifies tabs whose titles would otherwise read the
	// same. Off by default: it renames a tab whenever its twin comes or goes.
	DistinctTitles bool
	// ReportWorkspaces reports what each workspace's active tab is doing as its
	// `topic` token. Herdr draws it only where the user's sidebar rows ask for
	// `$topic`, and the label is never touched.
	ReportWorkspaces bool
	// WorkspaceMaxLength bounds a topic, in columns. Zero, the default, leaves
	// the fitting to Herdr, which knows how wide the sidebar is.
	WorkspaceMaxLength int
	// ClaudeDirs are the configuration homes to read transcripts from, in
	// search order: the one CLAUDE_CONFIG_DIR gives, then any EnvClaudeDirs
	// adds. A home the user's shell picks per directory cannot be discovered,
	// so it is named.
	ClaudeDirs []string
	// CodexHome is the Codex home sessions are read from, or "" when there is
	// no home directory to find it under.
	CodexHome string
	// GrokHome is the Grok Build home session summaries are read from, or ""
	// when there is no home directory to find it under.
	GrokHome string
	// HermesHomes are the Hermes homes sessions are searched in, each with its
	// named profiles; a relative path among them is skipped.
	HermesHomes []string

	// Home is the user's home directory, or "" when there is none.
	Home string
	// ForeignProcesses are programs that own their tab and pane labels; Auto
	// Title leaves them alone. herdr-mirror is built in, so this only adds to
	// it.
	ForeignProcesses []string
}

// loadConfig reads configuration from the configuration file and the
// environment. Unusable values are reported as warnings and the default is
// kept, so a typo never stops the plugin from running.
func loadConfig() (Config, []string) {
	var warnings []string
	if warning := readConfigFile(); warning != "" {
		warnings = append(warnings, warning)
	}

	homes, unreadable := configHomes()
	for _, dir := range unreadable {
		warnings = append(
			warnings,
			fmt.Sprintf("%s=%q is not a directory, so there is nothing to read in it yet",
				EnvClaudeDirs, dir),
		)
	}

	cfg := Config{
		HermesHomes:      hermesHomes(),
		Poll:             DefaultPoll,
		MaxLength:        resolver.DefaultMaxLength,
		BranchMax:        resolver.DefaultBranchMaxLength,
		ShowPosition:     true,
		ManualPath:       ownPath(manualFile),
		ReadSessions:     true,
		RenamePanes:      true,
		ReportWorkspaces: true,
		ClaudeDirs:       homes,
		CodexHome:        codexHome(),
		GrokHome:         grokHome(),
		Home:             userHome(),
		// ShowAgentName stays false: most sessions run one agent, whose name
		// would repeat on every tab.
	}

	cfg.Debug = fromEnv(&warnings, EnvDebug, cfg.Debug, boolean)
	cfg.Poll = fromEnv(&warnings, EnvPoll, cfg.Poll, milliseconds)
	cfg.MaxLength = fromEnv(&warnings, EnvMaxLength, cfg.MaxLength, count)
	// Zero is meaningful here: it leaves branches out of titles.
	cfg.BranchMax = fromEnv(&warnings, EnvBranchMax, cfg.BranchMax, countOrNone)
	cfg.DirectoryMax, cfg.HideDirectory = directoryFromEnv(&warnings)
	cfg.ShowPosition = fromEnv(&warnings, EnvPosition, cfg.ShowPosition, boolean)
	loadSessionOptions(&cfg, &warnings)
	loadLabelOptions(&cfg, &warnings)
	cfg.CoreLayout = fromEnv(&warnings, EnvCoreLayout, cfg.CoreLayout, boolean)
	cfg.ReportWorkspaces = fromEnv(&warnings, EnvWorkspaces, cfg.ReportWorkspaces, boolean)
	cfg.WorkspaceMaxLength = fromEnv(
		&warnings,
		EnvWorkspaceMaxLength,
		cfg.WorkspaceMaxLength,
		count,
	)
	// A path needs neither parsing nor checking, so it does not go through
	// fromEnv: any string the user set is the path they meant, and an empty
	// one asks for locks that do not outlive the process.
	if raw, set := os.LookupEnv(EnvManual); set {
		cfg.ManualPath = raw
	}

	if raw := os.Getenv(EnvForeignProcesses); raw != "" {
		cfg.ForeignProcesses = filepath.SplitList(raw)
	}

	return cfg, warnings
}

func loadLabelOptions(cfg *Config, warnings *[]string) {
	cfg.ShowAgentName = fromEnv(warnings, EnvAgentName, cfg.ShowAgentName, boolean)
	cfg.RenamePanes = fromEnv(warnings, EnvPanes, cfg.RenamePanes, boolean)
	cfg.PreferAgentPane = fromEnv(warnings, EnvPreferAgent, cfg.PreferAgentPane, boolean)
	cfg.ShowPaneID = fromEnv(warnings, EnvPaneID, cfg.ShowPaneID, boolean)
	cfg.ShowAgentHandle = fromEnv(warnings, EnvAgentHandle, cfg.ShowAgentHandle, boolean)
	cfg.ShowIcons = fromEnv(warnings, EnvIcons, cfg.ShowIcons, boolean)
	cfg.ShowAgentStatus = fromEnv(warnings, EnvAgentStatus, cfg.ShowAgentStatus, boolean)
	cfg.DistinctTitles = fromEnv(warnings, EnvDistinct, cfg.DistinctTitles, boolean)
}

func loadSessionOptions(cfg *Config, warnings *[]string) {
	cfg.ReadSessions = fromEnv(warnings, EnvTranscript, cfg.ReadSessions, boolean)
	cfg.SessionOnly = fromEnv(warnings, EnvSessionOnly, cfg.SessionOnly, boolean)
	cfg.NameSessions = fromEnv(warnings, EnvNameSessions, cfg.NameSessions, boolean)

	if cfg.SessionOnly && !cfg.ReadSessions {
		*warnings = append(*warnings, fmt.Sprintf(
			"%s=true with %s=false reads no session name, so nothing is renamed",
			EnvSessionOnly, EnvTranscript,
		))
	}

	if cfg.NameSessions && !cfg.ReadSessions {
		*warnings = append(*warnings, fmt.Sprintf(
			"%s=true with %s=false finds no session file, so no session is named",
			EnvNameSessions, EnvTranscript,
		))
	}
}

// hermesHomes are the homes Hermes sessions are searched in: the one Hermes
// names itself, any EnvHermesHomes adds, then the one it defaults to.
func hermesHomes() []string {
	var homes []string
	if home := os.Getenv(EnvHermesHome); home != "" {
		homes = append(homes, home)
	}

	homes = append(homes, filepath.SplitList(os.Getenv(EnvHermesHomes))...)
	if home := userHome(); home != "" {
		homes = append(homes, filepath.Join(home, ".hermes"))
	}

	return homes
}

// readConfigFile puts the file's settings into the environment, which is how a
// setting reaches a plugin the Herdr server starts: that process inherits the
// server's environment, never the user's shell.
func readConfigFile() string {
	path := ownPath(configFile)
	if path == "" {
		return ""
	}
	// Load leaves a variable already in the environment alone, which is what
	// makes the environment win over the file.
	err := godotenv.Load(path)
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		return ""
	}
	// One bad line costs the whole file: godotenv parses it or nothing.
	return fmt.Sprintf("%s %s, so nothing in it is used", path, err)
}

// configHomes is every configuration home to look for a transcript in, in
// search order: the one Claude Code names itself first, then the entries
// EnvClaudeDirs adds, cleaned. unreadable are those added entries that are not
// directories right now. An entry is kept either way — a home can be created
// after the plugin starts, and the search costs one miss until it is — so the
// second list only feeds a warning. The first home is never warned about: an
// installation with no sessions yet is ordinary, not a typo.
func configHomes() (dirs, unreadable []string) {
	if base := claudeHome(); base != "" {
		dirs = append(dirs, base)
	}

	for _, entry := range filepath.SplitList(os.Getenv(EnvClaudeDirs)) {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		// Cleaning rather than refusing: a trailing slash is what both tab
		// completion and $PWD produce, and it names the same directory.
		entry = filepath.Clean(entry)
		//nolint:gosec // the path is configured, never terminal-derived
		if info, err := os.Stat(entry); err != nil || !info.IsDir() {
			unreadable = append(unreadable, entry)
		}

		dirs = append(dirs, entry)
	}

	return dirs, unreadable
}

// claudeHome is the configuration directory Claude Code names itself, and the
// default it uses when the variable says nothing. It is empty only when there
// is no home directory to fall back to, which leaves nothing to read.
func claudeHome() string {
	if dir := os.Getenv(EnvClaudeConfigDir); dir != "" {
		return dir
	}

	home := userHome()
	if home == "" {
		return ""
	}

	return filepath.Join(home, ".claude")
}

// codexHome is the home Codex names itself, else the one it defaults to.
func codexHome() string {
	if dir := os.Getenv(EnvCodexHome); dir != "" {
		return dir
	}

	home := userHome()
	if home == "" {
		return ""
	}

	return filepath.Join(home, ".codex")
}

// grokHome is the home Grok Build names itself, else the one it defaults to.
func grokHome() string {
	if dir := os.Getenv(EnvGrokConfigDir); dir != "" {
		return dir
	}

	home := userHome()
	if home == "" {
		return ""
	}

	return filepath.Join(home, ".grok")
}

func userHome() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	return home
}

// fromEnv returns what the environment says name is, or fallback when it says
// nothing usable. Nothing here fails: a typo must not stop the plugin
// starting, so it warns instead.
func fromEnv[T any](warnings *[]string, name string, fallback T, convert converter[T]) T {
	raw := os.Getenv(name)
	if raw == "" {
		return fallback
	}

	value, err := convert(raw)
	if err != nil {
		*warnings = append(*warnings, fmt.Sprintf("%s=%q %s, using %v", name, raw, err, fallback))
		return fallback
	}

	return value
}

type converter[T any] func(raw string) (T, error)

// directoryFromEnv reads EnvDirectoryMax, whose zero hides the directory where
// Config's zero leaves it unbounded, so it does not go through fromEnv.
func directoryFromEnv(warnings *[]string) (maxLength int, hide bool) {
	raw := os.Getenv(EnvDirectoryMax)
	if raw == "" {
		return 0, false
	}

	value, err := countOrNone(raw)
	if err != nil {
		*warnings = append(*warnings,
			fmt.Sprintf("%s=%q %s, leaving it unbounded", EnvDirectoryMax, raw, err))

		return 0, false
	}

	return value, value == 0
}

// The reasons a variable is rejected. Each reads as the middle of the warning
// it lands in: `HERDR_AUTO_TITLE_POLL_MS="0" must be positive, using 500ms`.
var (
	errNotBoolean  = errors.New("is not a boolean")
	errNotNumber   = errors.New("is not a number")
	errNotPositive = errors.New("must be positive")
	errNegative    = errors.New("cannot be negative")
)

func boolean(raw string) (bool, error) {
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return false, errNotBoolean
	}

	return value, nil
}

// count reads a number that must be positive. Zero would stop the plugin doing
// anything: a poll interval of zero spins, and a title of no length is no title.
func count(raw string) (int, error) {
	return atLeast(raw, 1, errNotPositive)
}

// countOrNone reads a number that may be zero, for a setting where zero means
// "none of this" rather than a value that would stop the plugin working.
func countOrNone(raw string) (int, error) {
	return atLeast(raw, 0, errNegative)
}

func atLeast(raw string, lowest int, tooSmall error) (int, error) {
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, errNotNumber
	}

	if value < lowest {
		return 0, tooSmall
	}

	return value, nil
}

// milliseconds reads a duration written as a count of them, which is easier to
// pass through a shell than "500ms".
func milliseconds(raw string) (time.Duration, error) {
	value, err := count(raw)
	if err != nil {
		return 0, err
	}

	return time.Duration(value) * time.Millisecond, nil
}

// ForDesktop is this configuration for the desktop app, whose tab ids need a
// locks file of their own, or this mode and TUI's would overwrite each other's.
func (c Config) ForDesktop() Config {
	if c.ManualPath != "" {
		c.ManualPath += ".desktop"
	}

	return c
}
