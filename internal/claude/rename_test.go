package claude

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func (p project) content() string {
	p.t.Helper()

	content, err := os.ReadFile(p.path())
	if err != nil {
		p.t.Fatal(err)
	}

	return string(content)
}

func TestRenameAppendsTheLinesClaudeWrites(t *testing.T) {
	t.Parallel()

	p := newProject(t)
	p.write(human("fix the redirect"), aiTitle("OAuth redirect fix"))
	before := p.content()

	r := p.reader()
	r.Topic(session, started)

	if _, err := r.Rename(session, "billing migration"); err != nil {
		t.Fatal(err)
	}

	want := before + customTitle("billing migration") + "\n" +
		`{"type":"agent-name","agentName":"billing migration","sessionId":"` + session + `"}` + "\n"
	if got := p.content(); got != want {
		t.Errorf("transcript = %q, want %q", got, want)
	}
}

func TestARenamedSessionIsReadUnderItsNewName(t *testing.T) {
	t.Parallel()

	for _, name := range []string{`say "hi" \ bye`, "R&D <spike>", "発注 🚀"} {
		p := newProject(t)
		p.write(aiTitle("OAuth redirect fix"), customTitle("redirects"))

		r := p.reader()
		r.Topic(session, started)

		if _, err := r.Rename(session, name); err != nil {
			t.Fatal(err)
		}

		r.Topic(session, started)

		if got, found := r.Name(session); got != name || !found {
			t.Errorf("name = %q, %v, want %q", got, found, name)
		}
	}
}

func TestALineClaudeIsStillWritingIsNotSplit(t *testing.T) {
	t.Parallel()

	p := newProject(t)
	p.write(human("fix the redirect"))

	unfinished := p.content() + `{"type":"assis`
	if err := os.WriteFile(p.path(), []byte(unfinished), 0o600); err != nil {
		t.Fatal(err)
	}

	r := p.reader()
	r.Topic(session, started)

	if renamed, err := r.Rename(session, "billing migration"); renamed || err != nil {
		t.Errorf("rename = %v, %v, want it left for later", renamed, err)
	}

	if got := p.content(); got != unfinished {
		t.Errorf("transcript = %q, want %q", got, unfinished)
	}
}

func TestOnlyANameTheSessionWasGivenIsItsName(t *testing.T) {
	t.Parallel()

	p := newProject(t)
	p.write(human("fix the redirect"), aiTitle("OAuth redirect fix"))

	r := p.reader()
	r.Topic(session, started)

	if got, found := r.Name(session); got != "" || !found {
		t.Errorf("name = %q, %v, want a session found without one", got, found)
	}
}

func TestASessionWithoutATranscriptIsNotRenamed(t *testing.T) {
	t.Parallel()

	p := newProject(t)
	r := p.reader()

	for range 2 {
		if _, found := r.Name(session); found {
			t.Error("found a session with no transcript")
		}

		if _, err := r.Rename(session, "billing migration"); err == nil {
			t.Error("renamed a session with no transcript")
		}

		r.Topic(session, started)
	}

	if entries, _ := filepath.Glob(filepath.Join(p.root, "*")); len(entries) != 0 {
		t.Errorf("created %v, want nothing", entries)
	}
}

func TestATranscriptThatIsGoneIsNotCreatedAgain(t *testing.T) {
	t.Parallel()

	p := newProject(t)
	p.write(aiTitle("OAuth redirect fix"))

	r := p.reader()
	r.Topic(session, started)

	if err := os.Remove(p.path()); err != nil {
		t.Fatal(err)
	}

	if _, err := r.Rename(session, "billing migration"); err == nil {
		t.Error("renamed a session whose transcript is gone")
	}

	if _, err := os.Stat(p.path()); !os.IsNotExist(err) {
		t.Errorf("stat = %v, want the transcript still gone", err)
	}
}

func TestRenamingLeavesOtherSessionsAlone(t *testing.T) {
	t.Parallel()

	const other = "1d0a7f36-52c1-4f0e-9a83-6b1f3f0c2f11"

	p := newProject(t)
	p.write(aiTitle("OAuth redirect fix"))

	path := filepath.Join(filepath.Dir(p.path()), other+".jsonl")
	line := strings.ReplaceAll(customTitle("untouched"), session, other) + "\n"

	if err := os.WriteFile(path, []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}

	r := p.reader()
	r.Topic(session, started)
	r.Topic(other, started)

	if _, err := r.Rename(session, "billing migration"); err != nil {
		t.Fatal(err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if string(content) != line {
		t.Errorf("other transcript = %q, want %q", content, line)
	}
}
