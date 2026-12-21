package claude

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
)

var errNoTranscript = errors.New("the session has no transcript yet")

type nameEntry struct {
	Type        string `json:"type"`
	CustomTitle string `json:"customTitle,omitempty"`
	AgentName   string `json:"agentName,omitempty"`
	SessionID   string `json:"sessionId"`
}

func (r *Reader) Name(sessionID string) (name string, found bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	held, known := r.sessions[sessionID]
	if !known || held.search.Path == "" {
		return "", false
	}

	return held.topic.Custom, true
}

func (r *Reader) Rename(sessionID, name string) (renamed bool, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	held, known := r.sessions[sessionID]
	if !known || held.search.Path == "" {
		return false, errNoTranscript
	}

	var lines bytes.Buffer

	encoder := json.NewEncoder(&lines)
	for _, entry := range []nameEntry{
		{Type: "custom-title", CustomTitle: name, SessionID: sessionID},
		{Type: "agent-name", AgentName: name, SessionID: sessionID},
	} {
		if err := encoder.Encode(entry); err != nil {
			return false, err
		}
	}

	file, err := os.OpenFile(held.search.Path, os.O_APPEND|os.O_RDWR, 0)
	if err != nil {
		return false, err
	}

	appended, err := appendAfterWholeLine(file, lines.Bytes())

	return appended, errors.Join(err, file.Close())
}

func appendAfterWholeLine(file *os.File, lines []byte) (appended bool, err error) {
	info, err := file.Stat()
	if err != nil {
		return false, err
	}

	if info.Size() > 0 {
		last := make([]byte, 1)
		if _, err := file.ReadAt(last, info.Size()-1); err != nil {
			return false, err
		}

		if last[0] != '\n' {
			return false, nil
		}
	}

	_, err = file.Write(lines)

	return err == nil, err
}
