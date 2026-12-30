package labels_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kryptamine/herdr-auto-title/internal/herdr"
	"github.com/kryptamine/herdr-auto-title/internal/herdr/herdrtest"
	"github.com/kryptamine/herdr-auto-title/internal/labels"
	"github.com/kryptamine/herdr-auto-title/internal/resolver"
	"github.com/kryptamine/herdr-auto-title/internal/state"
)

func TestOwnedTabsAndPanesAreSavedAndReloadedAcrossModes(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "names.json")
	info := herdr.PaneInfo{PaneID: "wE:p1", TabID: theTab}
	client := herdrtest.New([]herdr.TabInfo{{TabID: theTab, Label: "1"}}, []herdr.PaneInfo{info})
	l := load(path)
	pass, tab := open(t, l, client)
	pass.Tab(context.Background(), tab, resolver.Decision{Name: "Owned tab"})
	pass.Pane(
		context.Background(),
		client,
		state.PaneFrom(info, "", time.Time{}),
		resolver.Decision{Name: "Owned pane"},
	)
	pass.Settle()

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var saved struct {
		Tabs  map[string]string `json:"owned_tabs"`
		Panes map[string]string `json:"owned_panes"`
	}
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}

	if saved.Tabs[theTab] != "Owned tab" || saved.Panes[info.PaneID] != "Owned pane" {
		t.Fatalf("missing persisted names: %s", raw)
	}

	reloaded := labels.Load(path, nil, slog.New(slog.DiscardHandler), true)
	pass, tab = open(t, reloaded, client)
	pass.Tab(context.Background(), tab, resolver.Decision{Name: "Updated tab"})

	info.Label = "Owned pane"
	pass.Pane(
		context.Background(),
		client,
		state.PaneFrom(info, "", time.Time{}),
		resolver.Decision{Name: "Updated pane"},
	)

	if pass.TabLocked(theTab) || pass.PaneLocked(info.PaneID) {
		t.Fatal("owned names became manual")
	}

	wantRenames(t, client, "Owned tab", "Updated tab")

	if got := client.PaneRenames(); len(got) != 2 || got[1].Label != "Updated pane" {
		t.Fatalf("pane renames = %v", got)
	}
}

func writeOwned(t *testing.T, path, label string) {
	t.Helper()

	raw, err := json.Marshal(map[string]map[string]string{"owned_tabs": {theTab: label}})
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

// A reloaded name is proof a label is ours, never that one is the user's:
// default mode must not lock a tab renamed while the plugin was down.
func TestDefaultModeDoesNotLockATabRenamedWhileDown(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "names.json")
	writeOwned(t, path, "1 · old")

	client := session("1 · changed while down")

	l := load(path)
	name(t, l, client, "Wanted")

	if pass, _ := open(t, l, client); pass.TabLocked(theTab) {
		t.Fatal("default mode locked a tab on its first poll")
	}

	if pass, _ := open(t, load(path), client); pass.TabLocked(theTab) {
		t.Fatal("the lock reached the file")
	}

	wantRenames(t, client, "Wanted")
}

// Session-only mode still claims a name that differs from the one saved.
func TestSessionOnlyClaimsATabRenamedWhileDown(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "names.json")
	writeOwned(t, path, "Ours")

	client := session("Mine")

	pass, tab := open(t, labels.Load(path, nil, slog.New(slog.DiscardHandler), true), client)
	pass.Tab(context.Background(), tab, resolver.Decision{Name: "Wanted"})

	if !pass.TabLocked(theTab) {
		t.Fatal("session-only mode renamed over a name changed while down")
	}

	wantRenames(t, client)
}

// A default-mode run that renamed nothing must still record its labels, or
// switching to session-only would lock every one of them.
func TestStableDefaultRunRecordsItsLabelsForSessionOnly(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "names.json")
	client := session("Ours")

	l := load(path)
	name(t, l, client, "Ours")
	name(t, l, client, "Ours")

	pass, tab := open(t, labels.Load(path, nil, slog.New(slog.DiscardHandler), true), client)
	pass.Tab(context.Background(), tab, resolver.Decision{Name: "Session name"})

	if pass.TabLocked(theTab) {
		t.Fatal("session-only mode locked a label the default run left in place")
	}

	wantRenames(t, client, "Session name")
}

// inBothModes runs test in default and in session-only mode, handing it a way
// to load the names saved at path as a restart would.
func inBothModes(
	t *testing.T,
	test func(t *testing.T, path string, restart func() *labels.Labels),
) {
	t.Helper()

	for mode, sessionOnly := range map[string]bool{"default": false, "session only": true} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "names.json")
			test(t, path, func() *labels.Labels {
				return labels.Load(path, nil, slog.New(slog.DiscardHandler), sessionOnly)
			})
		})
	}
}

// emptied is a poll the desktop app answered before it had loaded its tabs.
func emptied(t *testing.T, l *labels.Labels) {
	t.Helper()

	pass, _ := open(t, l, herdrtest.New(nil, nil))
	pass.Settle()
}

// nameAll runs one whole pass over tabs, wanting each named as want says, and
// returns the renames it made.
func nameAll(
	t *testing.T,
	l *labels.Labels,
	want map[string]string,
	tabs ...herdr.TabInfo,
) map[string]string {
	t.Helper()

	client := herdrtest.New(tabs, nil)

	pass, _ := open(t, l, client)

	for _, info := range tabs {
		tab := state.TabFrom(info, "", 1, nil, false)
		pass.Tab(context.Background(), tab, resolver.Decision{Name: want[info.TabID]})
	}

	pass.Settle()

	renamed := make(map[string]string)
	for _, rename := range client.Renames() {
		renamed[rename.TabID] = rename.Label
	}

	return renamed
}

// At login the desktop app can answer before it has loaded its tabs, and a name
// set the day before must not read as the user's once they appear.
func TestAnOwnedNameSurvivesAnEmptyFirstSnapshot(t *testing.T) {
	t.Parallel()

	inBothModes(t, func(t *testing.T, path string, restart func() *labels.Labels) {
		t.Helper()
		writeOwned(t, path, "Old topic")

		// Restarted once more: the empty poll must not have wiped the file either.
		emptied(t, restart())

		l, client := restart(), session("Old topic")
		emptied(t, l)
		name(t, l, client, "New topic")

		wantRenames(t, client, "New topic")
	})
}

// An empty snapshot later on must cost neither kind of name: the user's stays
// locked and Auto Title's stays its own, across a restart too.
func TestNamesSurviveAnEmptySnapshotAndARestart(t *testing.T) {
	t.Parallel()

	inBothModes(t, func(t *testing.T, _ string, restart func() *labels.Labels) {
		t.Helper()

		const usersTab = "wE:t2"

		ours := herdr.TabInfo{TabID: theTab, Label: "1"}
		users := herdr.TabInfo{TabID: usersTab, Label: "1"}
		want := map[string]string{theTab: "Old topic", usersTab: "api"}

		l := restart()
		nameAll(t, l, want, ours, users)

		ours.Label, users.Label = "Old topic", "Mine"
		nameAll(t, l, want, ours, users)
		emptied(t, l)

		want[theTab] = "New topic"

		renamed := nameAll(t, restart(), want, ours, users)
		if len(renamed) != 1 || renamed[theTab] != "New topic" {
			t.Fatalf("renamed %v, want only Auto Title's own tab", renamed)
		}
	})
}

// A save made while a connected machine is out of view must keep its names, or
// a restart before it is back locks every tab it holds.
func TestASaveKeepsTheNamesOfAMachineOutOfView(t *testing.T) {
	t.Parallel()

	inBothModes(t, func(t *testing.T, _ string, restart func() *labels.Labels) {
		t.Helper()

		const remoteTab = "box/t1"

		local := herdr.TabInfo{TabID: theTab, Label: "1"}
		remote := herdr.TabInfo{TabID: remoteTab, Label: "1"}

		l := restart()
		nameAll(t, l, map[string]string{theTab: "api", remoteTab: "db"}, local, remote)

		local.Label, remote.Label = "api", "db"
		nameAll(t, l, map[string]string{theTab: "web"}, local)

		local.Label = "web"

		renamed := nameAll(t, restart(), map[string]string{remoteTab: "cache"}, local, remote)
		if renamed[remoteTab] != "cache" {
			t.Fatal("the machine's tab was locked on a name Auto Title set")
		}
	})
}
