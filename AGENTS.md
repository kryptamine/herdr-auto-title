# AGENTS.md

Herdr Auto Title — a Herdr plugin, written in Go, that generates tab titles from
each tab's current context. Long-running process that polls the Herdr session,
no LLM and no external service; the desktop mode alone asks GitHub once a day
whether a newer release is out.

## Repository layout

```
cmd/herdr-auto-title  the binary
internal/app          the poll loop and its configuration
internal/herdr        the socket client; herdrtest beside it is its stub
internal/desktop      that client's interface, answered by the desktop app and herdr-core
internal/state        a session snapshot turned into what each tab is doing
internal/reads        what a snapshot cannot say about a pane, once per poll
internal/resolver     that state turned into a title, one source at a time
internal/labels       that title put on, unless the label is the user's own
internal/claude       what a Claude Code session is about, from its transcript, and its name written there
internal/codex        what a Codex session is about, from its rollout and index
internal/antigravity  what an Antigravity CLI session is about, from its annotation
internal/grok         what a Grok Build session is about, from its summary
internal/pi           what a Pi session is about, from its session file
internal/hermes       native Hermes session titles, from read-only SQLite
internal/transcript   an append-only session file followed a poll at a time
internal/files        this computer's files, or a connected machine's as last fetched
internal/git          what a repository has checked out, read from .git
internal/release      when a newer release is out, for the desktop mode's popup
internal/instance     one Auto Title per session, and the restart handoff
internal/autostart    desktop login startup through launchd, systemd or Task Scheduler
scripts/              the Python probes, and the install step
mod/                  the gallery mod that installs the desktop mode
docs/architecture/    how the plugin works and why
```

Each package's doc comment says the rest.

## Language rule (mandatory)

**Everything written into this repository is in English.** Code comments, commit
messages, log and error messages, documentation, test names, ticket text — all
English, with no exceptions. This holds regardless of the language the request
was made in; only the conversation with the user follows the user's language.

## Commit convention (mandatory)

Commits follow [Conventional Commits](https://www.conventionalcommits.org):

```
<type>(<optional scope>): <subject>

<optional body explaining why, wrapped at 72 columns>
```

Types in use: `feat`, `fix`, `docs`, `test`, `refactor`, `perf`, `chore`.
Scope is a package or area (`resolver`, `state`, `herdr`, `app`), or `deps`
for a dependency update.

- Subject in the imperative mood, lowercase, no trailing period, ≤72 characters
  ("add manual rename protection", not "Added manual rename protection.").
- The body explains why, not what — the diff already says what.
- One logical change per commit.
- Never add a co-author trailer.
- **A dependency update is `chore(deps)`, whatever it updates**, and so cuts
  no release; [docs/development.md](docs/development.md#dependency-updates)
  says why, and what Renovate is configured to do.

## Branches and pull requests (mandatory)

**Never commit to `main`.** Branch from it first, named `<type>/<kebab-summary>`
with the types the commits use: `feat/optional-agent-name`,
`docs/security-policy`, `chore/tighten-the-linter-set`.

- **Pull requests are merged by rebase.** Merge commits and squashing are both
  disabled, and each broke something: GitHub puts the conventional PR title into
  a merge commit, so release-please counted every change twice, and a squash
  collapses a pull request into one changelog line, losing the granularity that
  "one logical change per commit" exists to produce.
- **`CHANGELOG.md`, the tags, the version in `herdr-plugin.toml` and the
  gallery mod's `VERSION` belong to release-please.** Never edit one by hand.
- Keep a pull request to one thing. A refactor, a feature and a formatting sweep
  are three pull requests.
- **A pull request body follows
  [.github/pull_request_template.md](.github/pull_request_template.md)**:
  Summary, Evidence, Merge Danger and the checklist, every section filled and
  no attribution line. How to fill each section is in
  [.claude/skills/pr/SKILL.md](.claude/skills/pr/SKILL.md), for any agent.

## Type rule (mandatory)

**A struct field exists only if code reads it.** Herdr's wire objects carry far
more than Auto Title needs; mirroring them in full makes a type claim a
dependency the code does not have, and every unread field is a promise to keep
something working that nothing exercises. Add a field when the code that reads
it lands in the same change, and delete a field the moment its last reader goes.
The same holds for methods, constants and event payload types.

## Script rule (mandatory)

**Everything in `scripts/` is Python 3 and uses the standard library only.**
Shell stays where it belongs: the one-line recipes in the Makefile. Anything
with a loop, a branch or a data structure is a Python script.

Two scripting languages in one repository means two sets of portability traps to
remember — `stat -f` against `stat -c`, `trap` against signal handlers, quoting
rules that differ per shell — for tooling nobody should have to think about.
Python was already here for the probes, so it is what the rest is written in.

Each script is executable, opens with `#!/usr/bin/env python3` and a module
docstring saying what it is for, and takes no dependency outside the standard
library. `make lint-scripts` holds them to ruff and to `mypy --strict`, both
pinned in `uv.lock`; a tool that checks a script is not a dependency of it. The
scripts still run on the Python 3.9 macOS ships, and little checks that: ruff
covers syntax and annotations, and importing them on 3.9 runs only module-level
code, so a newer call inside a function passes. Read a new stdlib call for it.

**The one exception is the install step**, `scripts/install.sh` and
`scripts/install.cmd`. It runs where there may be neither Go nor Python.
POSIX `sh` owns installation; CMD locates Git Bash or builds with Go directly.
`scripts/test_install.py` exercises the manifest's command on each platform
([installation](docs/architecture/installation.md) says why).
The gallery mod uses `mod/mods/auto-title/install.sh` on Unix. On Windows,
`install.cmd` prefers Git Bash and falls back to Windows PowerShell 5.1
(`install.ps1`) only when Bash is unavailable. `scripts/test_mod_install.py`
exercises these routes on all six release platforms;
`make lint-scripts` holds the shell installer to shellcheck too.

## Comment rule (mandatory)

**A comment is at most three lines**, in every language in the repository, and
it says what is surprising rather than what is visible. A decision that needs a
paragraph goes in [docs/architecture](docs/architecture/), with one line in the
code pointing at it.

The rule in full, in Go terms and with worked examples of what to keep and what
to delete, is in [.claude/rules/comments.md](.claude/rules/comments.md).

## Commands

```sh
make            # list every target
make check      # fmt + vet + lint + test   ← the gate before any commit
make lint       # golangci-lint, pinned in tools/go.mod, for both platforms
make fmt-scripts # ruff format and ruff check --fix for scripts/
make lint-scripts # shellcheck, ruff, mypy, a Python 3.9 import, needs uv
make check-ci   # the CI passed job needs every other CI job
make test       # go test -race ./...
make run        # build and run in the current Herdr session, DEBUG logging
make dev        # the same, restarting on every source change
make run-desktop # the same as run, against the open desktop window
make dev-desktop # the same as dev, against the open desktop window
make check-mod  # herdr-app check on the gallery mod, needs the desktop app
make ps         # show running plugin/watcher instances
make stop       # stop them
make tabs       # current tab names
make watch-tabs # ...refreshed every second
make probe-snapshot # the session snapshot the plugin polls
make probe-workspaces # each workspace's active tab and reported tokens
make probe-desktop  # the desktop app's tabs, joined to herdr-core's terminals
```

`go test -race` is the gate, not `go test`: the state a poll carries between
polls is shared, two tests still run the loop in a goroutine of its own, and a
future reset action will touch that state from outside the loop. Tests run in
parallel so the detector has something to catch, and a test therefore takes
its settings from the `Config` it builds, never from the environment; the few
that exercise reading the environment itself run serially: `t.Setenv` refuses
a parallel test, and one that reaches the environment through a helper says so
in a `//nolint:paralleltest`.

The linter lives in `tools/go.mod`, a module of its own, so its dependency tree
stays out of the plugin's: the main module keeps a small dependency set and still
builds on Go 1.27, which is what an install without a release binary needs. An
error swallowed on purpose is dropped with `_ =`, which is what `errcheck` asks
for; only a `Close` made through `io.Closer` or on a `net.Listener` is
exempt, which is how connections and listeners are held here, and a file's
is not.

## Herdr socket API — the traps

The originating specification is wrong on several protocol details, so each
fact here was probed against a live Herdr; the record below names the version
it was measured on. **Probe before assuming anything** (`make probe-*`,
`scripts/probe.py`).

The facts in full — the measured costs, the field inventories, the event kinds,
what every object carries — are in
[docs/architecture/herdr-socket-api.md](docs/architecture/herdr-socket-api.md),
which is the record. **A probe that teaches something new goes there.** Below
are only the facts that would otherwise mislead the code in silence.

- **One request per connection.** Herdr closes the connection after answering,
  so every `call` dials its own. That is why nothing here reconnects.
- **A call that gives up has not undone its request.** Herdr carries out a
  request it has read even after the caller hangs up, so a stalled server can
  apply a `tab.rename` seconds after the poll's deadline. That label is still
  Auto Title's own when it lands, so `call` marks a failure after sending
  `ErrUnanswered`, and `claims.sent` keeps that label.
- **On Windows the socket is a named pipe**, `\\.\pipe\` followed by the whole
  of `HERDR_SOCKET_PATH`. The path itself names a small text file, and dialing
  it as a Unix socket is refused; `dial_windows.go` opens the pipe, and nothing
  else in the client differs.
- **On Windows `pane.process_info` lists only the pane's shell or a recognized
  agent**, never an editor, a build or an ssh session running under the shell.
  Names arrive with `.exe` and a process's `cwd` with a trailing backslash; the
  state package strips both as they arrive, so no reader of a pane sees either.
- **On Linux `pane.process_info` lists zombies**, with a `pid` and a `name` and
  no `argv` or `cwd`, so an idle pane would be named after a process that has
  exited; the state package drops them. On macOS Herdr leaves them out.
- In TUI, Auto Title uses six methods and no others: `session.snapshot`,
  `pane.process_info`, `tab.rename`, `pane.rename`,
  `workspace.report_metadata` unless `HERDR_AUTO_TITLE_WORKSPACES=false`, and,
  from the restart action alone, `notification.show`.
- **A pane carries no label until it has one, and an empty one clears it.**
  Herdr omits `label` from a pane object entirely until the pane is named, and
  `pane.rename` clears rather than stores an empty label — the opposite of
  `tab.rename`. So a pane has one unnamed spelling and a tab has two.
- **Do not reintroduce an event subscription.** `events.subscribe` replays
  about ten seconds of backlog per pane before anything live, with no cursor to
  skip it, so a subscriber opens by reacting to a session that is gone. A
  snapshot describes the present and costs less than the rename that follows it.
- **No single field is a pane's directory.** `cwd` is the pane's own shell,
  which a subshell leaves behind; `foreground_cwd` is the _deepest
  descendant's_, so anything a program starts elsewhere takes the pane with it.
  The directory is the foreground process's own `cwd`, which only
  `pane.process_info` reports — found by `pid`, since the list's order is not
  the same on every Herdr.
- **A revision does not track what is running in a pane.** Measured, the
  foreground processes changed nine times while the revision moved four. A
  revision says the pane drew: a hint that a process read is due, never a
  promise that one is not.
- **`TabInfo.number` is not the label an unnamed tab carries.** Herdr labels an
  unnamed tab with its _position_, which slides down when a tab to its left
  closes, while `number` counts every tab the workspace has held and never
  repeats. Reading `number` as the label once locked every tab made after start.
- **An unnamed tab reports one of two labels**: its position, or the empty
  string `tab.rename` stores verbatim when given one. Code reading the label to
  mean "nobody named this" must accept either.
- **A pane moved to another workspace takes a new id and keeps its label.** A
  pane first seen already named is not necessarily one the user named; see
  [docs/architecture/manual-rename-protection.md](docs/architecture/manual-rename-protection.md).
- **An unnamed workspace's label follows its pane's directory, and any rename
  freezes it.** Herdr relabels a workspace nobody renamed as its shell changes
  directory, so that label moves on its own; a rename, even to `""`, stops that
  for good, and no call hands the label back to Herdr.
- **A workspace's active tab is `active_tab_id`, not `TabInfo.focused`.**
  `focused` marks only the one tab a client is looking at, so every other
  workspace's tabs all read `false`.
- **A tab's focused pane is its layout's `focused_pane_id`, not
  `PaneInfo.focused`.** That flag marks one pane in the whole session, so in a
  tab not shown no pane has it, and switching to the tab would rename it.
- **`workspace.report_metadata` clears a token with `null`.** `tokens` is a
  required map of string or `null`; a string-only map cannot clear, and
  leaving the key out changes nothing. A token is keyed by its name alone:
  another source's report replaces it and that source's `null` clears it.
- **A tab label is one line.** `tab.rename` takes a newline and stores it
  verbatim, but the tab bar renders one row and Herdr exposes no height setting.
- **`PaneInfo.title` is the agent's own title, and is null in practice.** Claude
  Code reports its topic through `terminal_title_stripped` instead, and
  `agent_session` stays null until that agent's integration is installed.
- **`agent_session.kind` is decided per agent.** Claude Code's session arrives
  as `id` even when its hook reported the path too; Pi's arrives as `path`, the
  absolute path of its session file. A reader keyed on one kind reads nothing
  for the other. Codex's hook reports only the id, though Codex hands it the
  path, and only at a session's first prompt: after `/new` or `/resume` the
  reported session lags the terminal title until the user types.
- **oh-my-pi is `agent: "omp"`, not `pi`, and its spinner survives
  stripping.** It titles the terminal `π <state> <name>`, the state a spinner
  frame redrawn every 80 ms while it works; Herdr strips only a leading
  spinner, so that title read as it is renames the tab on every frame.
- **DeepSeek Harness is `agent: "dsh-tui"`, and Herdr strips only half its
  title frame.** It titles the terminal `✦ 🐋 <title>` idle and `⠂ 🐋 <title>` /
  `⠐ 🐋 <title>` while working; Herdr strips the leading braille spinner and
  keeps `✦`, so `terminal_title_stripped` moves between `✦ 🐋 <title>` and
  `🐋 <title>`, and an untitled session reads `✦ 🐋` or `🐋`.
- **A plugin the server starts inherits the server's environment**, not the
  shell of whoever installed it, which is why `HERDR_AUTO_TITLE_*` settings
  arrive through `config.env` (see
  [docs/architecture/configuration.md](docs/architecture/configuration.md)).
- **Herdr keeps no handle on a plugin it started.** A startup hook is spawned
  and forgotten: the server stops nothing when it stops, and runs the hooks
  again at every start and live handoff, so an instance that stayed would run
  beside its successor and lock the tabs the two name differently.
  `App.superseded` is what makes it leave instead; the loop must not survive
  a change of server (see
  [docs/architecture/poll-loop.md](docs/architecture/poll-loop.md)).
- **Herdr starts a plugin at server start and at nothing else** — not on
  install, link, enable or a configuration reload. Restarting Auto Title alone
  is the `restart` action, which is a newer instance claiming the session in
  `internal/instance` and the older one leaving; the poll loop note has it.
- **A process an action leaves behind must not inherit the action's stdio.**
  Herdr reads an action's output to EOF, so a child holding the pipes keeps
  the action "running" and one of the thirty-two plugin command slots with it.
  The restart starts the new instance on the null device, detached.
- **In TUI, a pane on a saved SSH machine is not in the local snapshot.** That
  machine runs its own Herdr server, and the Auto Title installed there names
  its tabs from its own filesystem, transcripts included. Nothing marks a pane
  remote because no remote pane ever reaches the local socket.
- **Desktop `ls` and core `terminal.list` include connected machines.** Match
  complete machine-qualified ids; never send their PIDs or directories to
  local session or Git readers. `hc ls --json` is only a reduced CLI view.
  Their files reach the same Go readers through `files.Machine`, asked over
  `machine.exec` with argv and base64 stdin, never a shell; `ErrUnfetched` is
  not a missing file. [desktop-api.md](docs/architecture/desktop-api.md#connected-machines)
  has the join, the refresh and what a failed batch keeps.
- **One action id per manifest, whatever the platforms.** Herdr rejects a
  duplicate id even when the two entries' `platforms` do not overlap, so
  there is no Windows twin naming the `.exe`; Herdr 0.9.0 on Windows appends
  it to `./herdr-auto-title` itself, and older Herdr there has no action.

## Working here

- Windows Desktop uses a Unix socket for the app and a named pipe for core.
  The measured scope and remaining gaps are in
  [desktop-api.md](docs/architecture/desktop-api.md#windows-transport-probe).
- Windows mod scripts take literal `-File` arguments. `terminal.open` returns
  no ID; the script closes its own `HC_TERMINAL_ID`. See the measured
  [gallery protocol](docs/architecture/desktop-api.md#gallery-mod-on-windows).

- Work from the issue the change belongs to; [CONTRIBUTING.md](CONTRIBUTING.md)
  says when one is needed. If an issue turns out to rest on something false
  about Herdr, correct it there rather than silently working around it.
- Development runs against the user's real Herdr session, so **their tab names
  change while you work**. Run the plugin in the foreground, never in the
  background, and check `make ps` when something behaves oddly.
- **Decide from freshly read state.** Every poll reads the session and throws
  the result away again. What is carried between polls is only what a snapshot
  cannot say: when each pane last changed, what it was running when it was last
  asked — reused only until that pane's revision moves, and for no longer than
  `processRefresh` either way, because a revision does not track what runs in a
  pane — how far each agent transcript has been read, because a transcript
  only grows and re-reading megabytes twice a second to find one new line would
  cost more than the rest of the loop together, and what each workspace was
  last reported and when, because the snapshot's tokens name no source and
  carry no expiry. With `HERDR_AUTO_TITLE_NAME_SESSIONS` it also keeps which
  session each tab held under which label, and the name still to be written,
  because a snapshot does not say which of the two moved. The desktop client also
  keeps which session each pane's agent holds, for `SessionRefresh`, because
  finding out takes a `ps` and an `lsof`.
- **The code is the source of truth, then `docs/architecture`, then a comment.**
  A doc that contradicts the code is a bug in the doc, so fix it in the change
  that found it rather than leaving the next reader to rediscover the same
  thing.
- **An agent's session files are read, and written in one case only**: with
  `HERDR_AUTO_TITLE_NAME_SESSIONS=true`, a tab name the user set by hand is
  appended to the transcript of the session in that tab. Auto Title's own titles
  never are, and nothing is typed into an agent. The rule and its limits are in
  [session-names.md](docs/architecture/session-names.md).
- Never pass terminal-derived values to a shell. Renames go over the socket API.
- How the plugin works and why — the poll loop, title resolution, sanitizing
  untrusted values, manual rename protection — is in
  [docs/architecture](docs/architecture/). Record a design decision there rather
  than in the README, which is for people using the plugin.
- The full workflow is in [docs/development.md](docs/development.md);
  installation and configuration are in [README.md](README.md).
