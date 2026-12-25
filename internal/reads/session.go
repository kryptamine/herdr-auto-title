package reads

import (
	"context"

	"github.com/kryptamine/herdr-auto-title/internal/herdr"
	"github.com/kryptamine/herdr-auto-title/internal/state"
)

type namer interface {
	Name(sessionID string) (name string, found bool)
	Rename(sessionID, name string) (renamed bool, err error)
}

type Session struct {
	ID    string
	namer namer
}

func (s Session) Rename(name string) (renamed bool, err error) {
	return s.namer.Rename(s.ID, name)
}

func (p *Poll) Session(pane *state.PaneState) (Session, bool) {
	if pane == nil || pane.Machine != "" || pane.AgentSession == nil {
		return Session{}, false
	}

	namer, supported := p.reader.namers[pane.AgentSession.Agent]
	if !supported {
		return Session{}, false
	}

	id, ok := pane.AgentSession.ID()
	if !ok {
		return Session{}, false
	}

	return Session{ID: id, namer: namer}, true
}

func (p *Poll) StillHolds(
	ctx context.Context,
	pane *state.PaneState,
	session Session,
) (bool, error) {
	client, reuses := p.client.(herdr.SessionRereader)
	if !reuses {
		return true, nil
	}

	held, err := client.RereadSession(ctx, pane.ID)
	if err != nil {
		return false, err
	}

	id, _ := held.ID()

	return id == session.ID, nil
}

func (p *Poll) SessionName(ctx context.Context, pane *state.PaneState) (name string, found bool) {
	session, ok := p.Session(pane)
	if !ok {
		return "", false
	}

	p.Fill(ctx, pane)

	if spent(ctx) {
		return "", false
	}

	return session.namer.Name(session.ID)
}
