// Package resolver turns a pane's read state into a title, for the tab that
// pane speaks for or for the pane itself. Resolution is deterministic: no
// network call and no LLM, and identical state yields an identical decision.
package resolver

import (
	"cmp"
	"slices"
	"strings"
	"unicode"

	"github.com/kryptamine/herdr-auto-title/internal/state"
)

// DefaultMaxLength bounds a generated title, in columns of the tab bar.
const DefaultMaxLength = 50

// GenericFallback names a tab whose context tells us nothing.
const GenericFallback = "Shell"

// ReasonGenericFallback is the reason a decision gives when it names
// GenericFallback.
const ReasonGenericFallback = "generic_fallback"

// Confidence levels form the resolution ladder, and the resolver orders itself
// by them. A source never overrides a field a higher one already supplied. The
// gaps are what make room for the next source.
const (
	ConfidenceFallback      = 10
	ConfidenceCWD           = 30
	ConfidenceGit           = 40
	ConfidenceRemote        = 60
	ConfidenceProcess       = 70
	ConfidenceTranscript    = 75
	ConfidenceTerminalTitle = 80
	ConfidenceAgent         = 90
)

// Parts are the components a source contributes to a title, formatted as
// "<handle> › <context> › <branch> › <agent> › <activity>". A source may
// supply any of them but the handle, which only a pane label carries.
type Parts struct {
	// Handle is the name the user gave the pane's agent. Only pane labels
	// carry one; a tab title never does.
	Handle  string
	Context string
	// Branch qualifies the context rather than standing on its own: a branch
	// is part of where the user is, not of what they are doing.
	Branch string
	// Agent names the agent running in the pane. It stands apart from the
	// activity because the user can turn it off, which is a decision the whole
	// title makes rather than the source that read it.
	Agent    string
	Activity string
}

// activityFrom turns an untrusted value into the activity of a title, bound to
// the kind of program the pane is running. No limit is applied: truncation
// belongs to the assembled name.
func activityFrom(pane *state.PaneState, value string) (Parts, bool) {
	return activityAs(pane, value, paneKind(pane))
}

// activityAs takes the kind rather than reading it off the pane, for a chain
// that leaves the foreground process out and must not learn it from the title.
func activityAs(pane *state.PaneState, value, kind string) (Parts, bool) {
	activity, ok := Meaningful(Sanitize(value, 0))
	if !ok {
		return Parts{}, false
	}

	if echoesAgentName(pane, activity) {
		return Parts{}, false
	}

	return partsFrom(pane, kind, activity), true
}

// partsFrom places a pane's kind: an agent's name is a field of its own, any
// other kind qualifies the activity. An agent's activity is stripped of the
// name whether or not it is shown, so it cannot come back as text.
func partsFrom(pane *state.PaneState, kind, activity string) Parts {
	if pane.HasAgent() {
		return Parts{Agent: kind, Activity: stripKind(activity, kind)}
	}

	return Parts{Activity: qualify(activity, kind)}
}

// echoesAgentName reports an activity that is no more than the agent's own
// name. That is as generic as anything in genericValues, but the name differs
// per agent, so it is compared against the pane instead of being listed.
func echoesAgentName(pane *state.PaneState, activity string) bool {
	return strings.EqualFold(activity, pane.Agent) ||
		strings.EqualFold(activity, pane.DisplayAgent)
}

// Source contributes title parts from a pane's context.
type Source interface {
	// Name identifies the source in the rename reason.
	Name() string
	// Confidence is the source's place on the resolution ladder. It belongs to
	// the source rather than to each result it returns: a source is trusted for
	// what it reads, not for what it happened to find this time.
	Confidence() int
	// Resolve reports the parts this source derives, or false when the pane
	// carries nothing this source recognizes. The pane is never nil.
	Resolve(pane *state.PaneState) (Parts, bool)
}

type Decision struct {
	Name       string
	Confidence int
	Reason     string
}

type TitleResolver interface {
	Resolve(tab state.TabState) Decision
}

// PaneResolver names the panes of a tab rather than the tab. Herdr's goto panel
// lists a pane under its tab, so a pane is named for what tells it from that tab.
type PaneResolver interface {
	// ResolvePanes names every pane of tab, in the order tab.Panes holds them.
	// tab.Context is read from too, so it must be filled first.
	ResolvePanes(tab state.TabState) []Decision
}

// Options are the settings a title is assembled under, as opposed to the ones
// a single source reads.
type Options struct {
	MaxLength int
	BranchMax int
	// DirectoryMax bounds the pane's directory in a title, in columns. Zero
	// leaves it unbounded; HideDirectory leaves it out.
	DirectoryMax  int
	HideDirectory bool
	// HideAgentName leaves the agent's name out of a title. It is stated this
	// way round so that the zero value keeps the name, which is what a resolver
	// built without options wants.
	HideAgentName bool
	// ShowHandle leads a pane label with the name the user gave its agent.
	ShowHandle bool
	// Home is the user's home directory, which names no project.
	Home string
}

// Deterministic resolves titles from a fixed priority list of sources.
type Deterministic struct {
	sources       []Source
	maxLength     int
	directoryMax  int
	hideDirectory bool
	hideAgentName bool
	showHandle    bool
}

var (
	_ TitleResolver = (*Deterministic)(nil)
	_ PaneResolver  = (*Deterministic)(nil)
)

// New builds a resolver from sources, ordering them by confidence rather than
// by the order they are listed in. Equal confidences keep the order given.
func New(opts Options, sources ...Source) *Deterministic {
	if opts.MaxLength <= 0 {
		opts.MaxLength = DefaultMaxLength
	}

	ordered := slices.Clone(sources)
	slices.SortStableFunc(ordered, func(a, b Source) int {
		return cmp.Compare(b.Confidence(), a.Confidence())
	})

	return &Deterministic{
		sources:       ordered,
		maxLength:     opts.MaxLength,
		directoryMax:  opts.DirectoryMax,
		hideDirectory: opts.HideDirectory,
		hideAgentName: opts.HideAgentName,
		showHandle:    opts.ShowHandle,
	}
}

// Default builds the chain Auto Title ships with, so nothing else has to list
// what it contains.
func Default(opts Options) *Deterministic {
	return New(opts,
		NewAgent(),
		NewTerminalTitle(),
		NewTranscript(),
		NewProcess(),
		NewRemote(),
		NewGit(opts.BranchMax),
		NewCWD(opts.Home),
	)
}

// Resolve names a tab in three steps: ask the sources what they see, drop the
// parts that only repeat something already on screen, and assemble the rest.
func (d *Deterministic) Resolve(tab state.TabState) Decision {
	found := d.collect(tab.Context)
	workspace := tab.WorkspaceName

	// A qualifier takes the context's place whole: the workspace row, a hidden
	// directory or a bound would take away what tells this tab from its twin.
	if tab.Qualifier != "" {
		found.parts.Context = tab.Qualifier
		found.directory = false
		workspace = ""
	}

	return d.nameUnder(found, workspace, d.directoryMax)
}

// ResolvePanes names each pane of a tab by what tells it from that tab. The row
// above a pane is the tab's parts, not its finished title, for the reason in
// docs/architecture/title-resolution.md.
func (d *Deterministic) ResolvePanes(tab state.TabState) []Decision {
	above := d.collect(tab.Context).parts

	decisions := make([]Decision, len(tab.Panes))
	for i, pane := range tab.Panes {
		found := d.collect(pane)
		if d.showHandle {
			// Sanitized here so the repetition checks compare what is shown.
			found.parts.Handle = Sanitize(pane.Handle, 0)
		}

		decisions[i] = d.nameUnder(found, tab.WorkspaceName, 0, above)
	}

	return decisions
}

// nameUnder assembles what the chain found into a title, dropping what the
// workspace row above it says and then what any nearer row does, and cutting
// its directory to bound, where 0 leaves it whole.
func (d *Deterministic) nameUnder(
	found collected,
	workspace string,
	bound int,
	rows ...Parts,
) Decision {
	// A hidden directory is dropped as if a row above showed it, so a title
	// with nothing else to say keeps it.
	if d.hideDirectory && found.directory {
		rows = append(rows, Parts{Context: found.parts.Context})
	}

	parts := withoutAbove(withoutRepetition(found.parts), Parts{Context: workspace})

	for _, row := range rows {
		parts = withoutAbove(parts, row)
	}

	// Cut only now: every comparison above matches the whole name, and `Sit`
	// no longer matches the workspace `SiteLine` it repeats. The cut can make
	// it equal what the first pass kept, `web` from `web-admin`, so it reruns.
	if found.directory && bound > 0 {
		parts.Context = truncateToGrapheme(parts.Context, bound)
		parts = withoutAbove(withoutRepetition(parts), Parts{Context: workspace})
	}

	name := Format(parts, d.maxLength)
	if name == "" {
		return Decision{
			Name:       GenericFallback,
			Confidence: ConfidenceFallback,
			Reason:     ReasonGenericFallback,
		}
	}

	return Decision{Name: name, Confidence: found.confidence, Reason: found.reason}
}

// collected is what the chain produced: the parts of a title, and the source
// that answers for it.
type collected struct {
	parts      Parts
	reason     string
	confidence int
	// directory reports that the context is the pane's directory. The context
	// also carries a remote host, which DirectoryMax does not bound.
	directory bool
}

// collect walks the sources in ladder order, filling each field with the first
// source that supplies it. The two are filled independently, so a low source
// can complete a title a higher one only half answered.
func (d *Deterministic) collect(pane *state.PaneState) collected {
	var found collected

	// A tab with no panes has nothing for any source to read, which is what
	// lets every one of them take a pane it can dereference.
	if pane == nil {
		return found
	}

	for _, source := range d.sources {
		parts, ok := source.Resolve(pane)
		if !ok {
			continue
		}

		found.take(source, parts)

		if found.complete() {
			break
		}
	}

	// Dropped before any repetition check, so a title left with nothing but its
	// directory keeps it rather than losing it to a name it will not show.
	if d.hideAgentName {
		found.parts.Agent = ""
	}

	return found
}

// take fills whatever this source supplies and nothing already has.
func (c *collected) take(source Source, parts Parts) {
	// The activity is what a title is about, so its source answers for the
	// title whenever one turns up. Every other part is credited only while
	// nothing has been.
	if c.parts.Activity == "" && parts.Activity != "" {
		c.parts.Activity = parts.Activity
		c.credit(source)
	}

	if c.parts.Agent == "" && parts.Agent != "" {
		c.parts.Agent = parts.Agent
		if c.reason == "" {
			c.credit(source)
		}
	}

	if c.parts.Branch == "" && parts.Branch != "" {
		c.parts.Branch = parts.Branch
		if c.reason == "" {
			c.credit(source)
		}
	}

	if c.parts.Context == "" && parts.Context != "" {
		c.parts.Context = parts.Context

		_, c.directory = source.(CWD)
		if c.reason == "" {
			c.credit(source)
		}
	}
}

func (c *collected) credit(source Source) {
	c.reason = source.Name()
	c.confidence = source.Confidence()
}

// complete stops the walk once both halves of a title are answered, an agent's
// name counting as the activity half. The branch is not required: a tab outside
// a repository has none, and waiting for one only walks outranked sources.
func (c *collected) complete() bool {
	return c.parts.Context != "" && (c.parts.Activity != "" || c.parts.Agent != "")
}

// withoutRepetition drops the parts of a title that only say again what another
// part of it says.
func withoutRepetition(parts Parts) Parts {
	// A shell that titles its window after its directory would otherwise
	// produce `dashboard › dashboard`.
	if strings.EqualFold(parts.Activity, parts.Context) {
		parts.Activity = ""
	}

	// A prompt that carries the branch in the window title would otherwise
	// produce `feat/oauth › feat/oauth`.
	if parts.Branch != "" && strings.EqualFold(parts.Activity, parts.Branch) {
		parts.Activity = ""
	}

	// A branch cut down to the directory's name, `feature/dashboard-redesign`
	// in `dashboard`, would otherwise produce `dashboard › dashboard`. The
	// directory leads, so the branch goes.
	if parts.Branch != "" && strings.EqualFold(parts.Branch, parts.Context) {
		parts.Branch = ""
	}

	// An agent named after its directory, a worktree named after the ticket
	// its agent holds, says it once as the handle: the tab above may drop the
	// context, and the handle would go with it.
	if strings.EqualFold(parts.Handle, parts.Context) {
		parts.Context = ""
	}

	// An agent named after its kind says it once: the handle is the user's word.
	if strings.EqualFold(parts.Handle, parts.Agent) {
		parts.Agent = ""
	}

	// An agent named after its task would say it twice; the activity stays.
	if strings.EqualFold(parts.Handle, parts.Activity) {
		parts.Handle = ""
	}

	return parts
}

// sameContext matches a directory name against a workspace label someone spelled
// out, so "deploy-social" is the same place as "Deploy Social" or "deploy_social".
func sameContext(a, b string) bool {
	return strings.EqualFold(a, b) || (contextKey(a) != "" && contextKey(a) == contextKey(b))
}

// contextKey keeps only the letters and digits of a name, folded to lower case.
func contextKey(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}

		return -1
	}, s)
}

// withoutAbove drops the parts a row shown above the title already carries: the
// workspace above a tab, the tab above a pane. The activity is what a row is
// for and always stays, and a title left with nothing keeps what it had.
func withoutAbove(parts, above Parts) Parts {
	kept := parts

	if sameContext(kept.Context, above.Context) {
		kept.Context = ""
	}

	if strings.EqualFold(kept.Branch, above.Branch) {
		kept.Branch = ""
	}

	if strings.EqualFold(kept.Agent, above.Agent) {
		kept.Agent = ""
	}

	// The handle is never above a pane, so it alone does not count as kept.
	if kept == (Parts{Handle: kept.Handle}) {
		return parts
	}

	return kept
}
