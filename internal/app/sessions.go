package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/kryptamine/herdr-auto-title/internal/desktop"
	"github.com/kryptamine/herdr-auto-title/internal/labels"
	"github.com/kryptamine/herdr-auto-title/internal/reads"
	"github.com/kryptamine/herdr-auto-title/internal/resolver"
	"github.com/kryptamine/herdr-auto-title/internal/state"
)

const (
	tabRenameWait     = desktop.SessionRefresh
	waitReadsExpireBy = tabRenameWait + desktop.SessionRefresh
)

type pendingName int

const (
	nothingPending pendingName = iota
	nameUnnamed
	replaceName
)

type tabSession struct {
	id        string
	label     string
	pending   pendingName
	renamedAt time.Time
	replaceIn string
	follows   bool
	confirmed bool
}

func (t tabSession) replaces(sessionID string) bool {
	return t.pending == replaceName &&
		(t.follows || sessionID == "" || sessionID == t.replaceIn)
}

type sessionNames struct {
	tabs map[string]tabSession
	now  func() time.Time
	log  *slog.Logger
}

func newSessionNames(cfg Config, log *slog.Logger) *sessionNames {
	if !cfg.NameSessions || !cfg.ReadSessions {
		return nil
	}

	return &sessionNames{
		tabs: make(map[string]tabSession),
		now:  time.Now,
		log:  log,
	}
}

func (n *sessionNames) rename(
	ctx context.Context,
	pass *labels.Pass,
	poll *reads.Poll,
	tabs []state.TabState,
) {
	live := make(map[string]tabSession, len(tabs))
	for _, tab := range tabs {
		live[tab.ID] = n.renameIn(ctx, poll, tab, pass.TabLocked(tab.ID))
	}

	n.tabs = live
}

func (n *sessionNames) renameIn(
	ctx context.Context,
	poll *reads.Poll,
	tab state.TabState,
	claimed bool,
) tabSession {
	pane := soleAgent(tab)
	session, nameable := poll.Session(pane)
	seen := n.observe(tab, session.ID)

	if !nameable || seen.pending == nothingPending || seen.follows {
		return seen
	}

	seen = n.confirm(ctx, poll, pane, session, seen)
	if !claimed || (seen.pending == replaceName && !seen.confirmed) {
		return seen
	}

	current, found := poll.SessionName(ctx, pane)
	if !found {
		return seen
	}

	name := resolver.Sanitize(tab.CurrentName, 0)
	if name == "" || name == current || (current != "" && seen.pending != replaceName) {
		seen.pending = nothingPending
		return seen
	}

	renamed, err := session.Rename(name)
	if err != nil {
		seen.pending = nothingPending

		n.log.Warn(
			"session rename failed",
			"tab_id", tab.ID,
			"session_id", session.ID,
			"name", name,
			"error", err,
		)

		return seen
	}

	if !renamed {
		return seen
	}

	seen.pending = nothingPending

	n.log.Info("session renamed",
		"tab_id", tab.ID,
		"session_id", session.ID,
		"old", current,
		"new", name,
	)

	return seen
}

func (n *sessionNames) observe(tab state.TabState, sessionID string) tabSession {
	last := n.tabs[tab.ID]
	// Polls can stop for longer than the wait, and a session found only after
	// that may be one the user resumed.
	if !n.readsMayBeStale(last) {
		last.follows = false
	}

	seen := last
	seen.id, seen.label = sessionID, tab.CurrentName

	tabRenamed := last.label != seen.label
	sessionChanged := last.id != seen.id

	switch {
	case tabRenamed && last.id != "":
		seen.pending, seen.renamedAt = replaceName, n.now()
		seen.replaceIn, seen.follows, seen.confirmed = last.id, true, false
	case tabRenamed, sessionChanged && !last.replaces(seen.id):
		seen.pending, seen.follows = nameUnnamed, false
	}

	if seen.follows {
		if seen.id != "" {
			seen.replaceIn = seen.id
		}

		seen.follows = n.now().Sub(seen.renamedAt) < tabRenameWait
	}

	return seen
}

func (n *sessionNames) confirm(
	ctx context.Context,
	poll *reads.Poll,
	pane *state.PaneState,
	session reads.Session,
	seen tabSession,
) tabSession {
	if seen.pending != replaceName || seen.confirmed {
		return seen
	}

	held, err := poll.StillHolds(ctx, pane, session)
	if err != nil {
		n.log.Debug("could not reread a session", "session_id", session.ID, "error", err)
	}

	seen.confirmed = held
	seen.follows = !held && n.readsMayBeStale(seen)

	return seen
}

func (n *sessionNames) readsMayBeStale(tab tabSession) bool {
	return n.now().Sub(tab.renamedAt) < waitReadsExpireBy
}

func soleAgent(tab state.TabState) *state.PaneState {
	var sole *state.PaneState

	for _, pane := range tab.Panes {
		if !pane.HasAgent() {
			continue
		}

		if sole != nil {
			return nil
		}

		sole = pane
	}

	return sole
}
