---
type: doc
title: 'Title Resolution'
description: 'How a tab becomes a name: which pane speaks for the tab, the confidence ladder the sources order themselves by, what each source contributes, the rules that keep a title from repeating itself, and why the tab position rides in front of it.'
tags: [architecture]
created: 2026-08-25
generated: { by: claude-code/opus-5, at: 2026-08-25T12:46:22+03:00 }
---

# Title Resolution

A title reads as a path from the general to the particular, with one separator
throughout, behind the number of the tab it names:

```
3 · self-care-portal › nvim › auth.provider.ts
```

Where a part came from — a directory, a program, a file — is not something a
separator can convey, and a second one would only ask the reader to learn a
distinction they cannot see. So every part shares one, `Separator`
(`internal/resolver/sanitize.go`). The number in front is not a part of the
title, and [carries a mark of its own](#the-position-is-not-a-part-of-the-title).

Structurally a title is four fields, `Parts{Context, Branch, Agent, Activity}`
(`internal/resolver/resolver.go`), formatted in that order: *where* the user is
and *what* they are doing. The branch belongs to the first of those — it
qualifies the directory rather than standing beside it as a separate kind of
thing. The agent's name is a field rather than a prefix on the activity because
[the user decides whether it is shown](#the-agents-name-is-optional), and
because holding it apart is what lets the repetition check see the activity as
it is.

A pane label can lead with a fifth field, `Handle`: the name the user gave the
pane's agent with `herdr agent rename`, read from the snapshot's `agents` list
and set only when `HERDR_AUTO_TITLE_AGENT_HANDLE` asks for it. No source
supplies it and `Resolve` never sets it, so tab titles never carry one. It is
sanitized as it is read, so the checks below compare what is shown. When the
handle equals the context, the context goes rather than the handle: a
worktree is often named after the ticket its agent holds, and the tab above
often drops that context, so dropping the handle as its repeat would leave the
label naming neither. When it equals the agent's kind, the kind goes. When it
equals the activity, the handle goes and the activity stays.

## One pane speaks for the tab

A tab holding several panes is named after one of them, never after a blend of
both. `TabFrom` (`internal/state/tab.go`) picks it once, as `TabState.Context`,
in order:

1. the pane focused within the tab — its layout's `focused_pane_id`, not
   `PaneInfo.focused`, which marks one pane in the whole session; read that
   way, a tab not shown would be named after another of its panes and change
   its title the moment it was switched to;
2. failing that, a pane running an agent that is `working` or `blocked` — a
   split where the user left an agent running is about that agent, even though
   the pane below it saw the last update;
3. failing that, a pane carrying no tokens — a plugin's own pane, such as a
   docked sidebar, reports tokens through `pane.report_metadata` and redraws
   constantly, so on recency alone it would name every tab not in view;
4. failing that, the pane that changed most recently.

Every tab Herdr lays out has a focused pane, so rules 2 to 4 decide only a tab
whose layout is missing or names none of its panes. A working agent beside a
focused shell therefore leaves the tab named after the shell, shown or not;
`HERDR_AUTO_TITLE_PREFER_AGENT=true` is what names it after the agent.

Tokens are not an ownership flag: a plugin pane that reports none still
competes on recency, and Herdr offers no way to ask which plugin owns a pane.

Each rule takes the pane that changed most recently among those it accepts,
and ties break on pane ID, so identical state always yields the same choice.
Both halves of the name then come from that pane alone.

With `HERDR_AUTO_TITLE_PREFER_AGENT=true` a pane running an agent comes before
all four, so an editor opened beside the agent leaves the tab named after the
agent instead of flipping with focus. That rule takes an agent in any state,
unlike rule 2: a user who asked for it has said the tab is about its agent,
and an agent that finished is still what that tab was opened for.

## The confidence ladder

Each source states its own place, and the resolver sorts itself by those numbers
rather than by the order the sources happen to be listed in
(`internal/resolver/resolver.go`):

| Confidence | Source | File | Contributes |
|---:|---|---|---|
| 90 | Agent title | `agent.go` | Activity |
| 80 | Terminal title | `terminal.go` | Activity |
| 75 | Session transcript | `transcript.go` | Activity |
| 70 | Foreground process | `process.go` | Activity |
| 60 | Remote session | `remote.go` | Context |
| 40 | Git branch | `git.go` | Branch |
| 30 | Working directory | `cwd.go` | Context |
| 10 | Generic fallback | `resolver.go` | the whole name (`Shell`) |

The tab's position is not on this ladder, and [why is below](#the-position-is-not-a-part-of-the-title).

**A source never overrides a field a higher-priority source already supplied**,
but a lower one can still complete the other half. That is why the working
directory at 30 fills the context of a title whose activity came from an agent
at 90.

The numbering lives in one block because a source's place is only meaningful
relative to the others, and the gaps are what make room for the next one.

## What each source knows

### Agent

Herdr recognizes agents directly, and their process lists do not: a coding agent
shows up as a `caffeinate`, several `node`s and an MCP helper, with its own name
nowhere among them. When an agent reports a title, that title is the most direct
statement of what a tab is for that Auto Title will ever see, so it outranks
everything.

In practice most agent context arrives one rung lower. `PaneInfo.title` was null
for every Claude Code pane observed; that agent reports its topic through the
terminal title instead. An agent that echoes its own name (`Claude Code`) is
rejected as an activity — it is compared against the agent Herdr recognized in
the pane rather than against a list — and reappears as a *kind*, so with the
name [turned on](#the-agents-name-is-optional) a tab reads `dashboard › claude`
until there is something to report and
`dashboard › claude › Implement OAuth scopes` after.

### Terminal title

The richest source in practice, and the one that carries most agent context. Its
value is cleaned hard before it is trusted — see
[sanitization](./sanitization.md).

Some agents use their title for something other than the work, so
`agentTitle` (`internal/resolver/agenttitle.go`) decides per agent what the
title is worth before it is read; a pane it declines is named by its session
[one rung down](#the-session-transcript).

Codex's default title items are the activity, the thread name and the project,
so it reads `<project>` until the session has a name and `<name> | <project>`
once Codex has generated one or `/rename` has set it; while it waits on the user
it blinks `[ ! ] Action Required` and `[ . ] Action Required` in front. Herdr
strips the braille spinner but not that prefix, nor the `●` voice mode puts
before it. `codex.ThreadName` (`internal/codex/title.go`) drops all three
and the last ` | ` item, which is always the project: Codex names it after the
repository root and cuts it at 24 characters, so it is not matched against the
pane's directory. A title with no ` | ` left is the project alone and declines.
A session the transcript has read declines the title outright: the title cuts
the name at 48 characters, and the session index holds it whole. That makes
the title the judge of whether the session is still the pane's: Herdr learns of
a Codex session only at its first prompt, so after `/new` or `/resume` it goes
on reporting the one before while the title already shows the next. A session
whose name the title does not show, or that has a name the title lacks, is not
read, and the pane is titled as if no session had been reported. A name shown
whole has to match whole, since one session's name can start another's; only
a name the title cut, which ends in `...`, is matched by its start. A user
who reconfigured `tui.terminal_title` breaks this reading, so a `config.toml`
under the Codex home that assigns the key turns the check off, and the session
files still name the tab. The file is scanned for the key rather than parsed: a
false match only skips the check, and a miss would drop every session's name.

Grok Build titles its terminal `<name> - grok` while idle and
`<spinner> - <status> - <name> - grok` while it works, the status being
`Thinking`, `Responding` or `Waiting for response…`. `withoutGrokFrame`
(`internal/resolver/grok.go`) keeps only the name, so the tab does not change
with every step Grok takes, and declines a title in any other shape. The title
follows `/resume` at once, which Herdr's session id does not (see
[the socket API](./herdr-socket-api.md)). Grok cuts a long name with `…`; when
the summary below has the whole of that name, the title declines and the
summary names the pane.

OpenCode titles its terminal `OC | <title>` once a session has a title, and
`OpenCode` before then. `withoutOpenCodeFrame` (`internal/resolver/opencode.go`)
takes the `OC | ` off, so the tab reads the session's title rather than the
frame; the bare `OpenCode` passes through, and the agent's own name is dropped
from a title as any agent's is. Nothing reads an OpenCode session from disk, so
a title OpenCode cut short stays cut.

Pi is read with one more step, because its title has a grammar of its own: Pi
titles its terminal `π - <dir>` and, once `/name` has given the session a name,
`π - <name> - <dir>`. The first says which program sits where, and the context
already says where; the second carries the name inside that frame.
`withoutPiFrame` (`internal/resolver/pi.go`) takes the glyph and the directory
off a Pi pane's title before it is read, so an unnamed session declines here and
falls through to [the transcript](#the-session-transcript), and a named one is
titled by its name alone. The directory is matched against the pane's own,
which is Pi's working directory; a title Pi did not frame — one an extension set
— is read as it is, and so is any other agent's title that happens to start the
same way.

oh-my-pi, which Herdr reports as `omp`, frames its title differently:
`π <state> <name>`, the name being the session's or, until it has one, the
directory's. The state is `>` idle, `!` waiting on the user, and while omp
works a spinner frame redrawn every 80 ms — braille by default, a pulsing moon
`○◔◑◕●` or `- \ | /` by setting. Read as it is, that title is a new one on
every frame and renames the tab as often. `withoutOmpFrame`
(`internal/resolver/omp.go`) takes the glyph and the one state grapheme off, or the
`π:` of a frame with the state turned off; a name that is the pane's
directory declines like Pi's. The format is omp's `buildTerminalTitleWithState`.

DeepSeek Harness (`dsh-tui`) titles its terminal `<state> 🐋 <title>`, where
the state is `✦` idle and `⠂` or `⠐` while it works. Herdr strips the leading
braille spinner and leaves `✦`, so `terminal_title_stripped` moves between
`✦ 🐋 <title>` and `🐋 <title>` as the agent starts and stops, and an untitled
session reads `✦ 🐋` or `🐋`. `withoutDshFrame` (`internal/resolver/dsh.go`)
takes the `🐋` and the `✦` or braille state before it off, and declines the
frame alone; any other glyph before the `🐋` is the title's own.

### The session transcript

Hermes uses this same source for its native `sessions.title` in read-only
`state.db`, without reading chat messages. See [Hermes session titles](hermes-session-titles.md)
for identity, profile selection, WAL updates and bounded database access.

An agent that has titled its terminal has already said what it is doing, sooner
and for free. This source answers when it has not, which is a real and repeatable
case rather than an edge: Claude Code derives its terminal title from the user's
own prompts, so **a session opened with a slash command and answered by the
agent alone never gets one**. Its tab read `3 · claude` however long it ran.

Herdr's own integration hook is what makes the transcript reachable.
`herdr integration install claude` writes a `SessionStart` hook that reports the
session id through `pane.report_agent_session`, and it arrives in the snapshot
as `PaneInfo.agent_session` — no extra request. Without the hook the field is
null, this source declines, and every other rung works as it always did.

`herdr integration install codex` reports a Codex session id the same way, and
`internal/codex/session.go` reads two files under `CODEX_HOME`, else `~/.codex`.
Codex files the rollout under the day the session started, as
`sessions/YYYY/MM/DD/rollout-<timestamp>-<id>.jsonl`, so its `transcript.Layout`
has no directory to try first; a reverted session goes on in a new file whose
name adds a rollout id after the session's, and the layout's `Pick` takes the
newest match, where Claude's takes the first. A layout that picks is searched
again every `transcript.LocateRetry` while the session is read, since the newer
file can appear after the first was found; the follower then reads it from its
start, over what the first one said.
Two things can name a session:

- the session index, `session_index.jsonl`, one line per name with the last for
  an id winning. Codex writes the title it generates from the first prompt
  there, and `/rename` too; one file holds every session's names.
- failing that, the first prompt in the rollout, which is what Codex's resume
  picker shows for an unnamed session. Up to Codex 0.146 it is a `user_message`
  event; from 0.149 on, an `item_completed` event holding a `UserMessage` item,
  its `text` parts joined. Both are read, so older rollouts still name their
  sessions. Only the first line is kept; what Codex injects arrives as
  `response_item` lines and is not read.

The rollout's `session_meta` line says where the session started and each
`turn_context` line where it went on, and the last of them is where its branch
is read from. Both files are followed through `transcript.Follower`: the
rollout's head and tail, the index whole, `MaxScan` a poll, since a name is
written to it once and an index past `MaxScan` read from its tail would lose
every older session's. Codex compresses a rollout to `.jsonl.zst` only once
it is a week old, which is not a session a pane still holds.

`herdr integration install grok` reports a Grok Build session id the same way,
and its name is `generated_title` in `summary.json` under the Grok home
(`internal/grok/summary.go`), which is `GROK_CONFIG_DIR`, else `~/.grok`.

The project directory under `sessions/` is the starting directory encoded as
UTF-8 bytes with percent escapes. On Windows, Grok 1.0.70 stores the illustrative
path `C:\work\demo` as `C%3A%5Cwork%5Cdemo`: the colon and backslashes are
encoded too. Spaces become `%20`, plus signs `%2B`, and literal percent signs
`%25`; punctuation and Unicode were checked through isolated ACP sessions.
`slugOf` uses `url.QueryEscape` with its space marker replaced by `%20` so a
direct lookup reaches the directory Grok wrote. At 254 and 255 encoded bytes
the full name is kept; above 255, Grok uses a slug and hash and records the
original path in `.cwd`. The scan fallback finds those summaries without
depending on the hash algorithm, as it does sessions moved to another project.

The transcript is then read from disk (`internal/claude/transcript.go`). Claude
Code files its sessions under the configuration home `CLAUDE_CONFIG_DIR` names,
and a user may have more than one — a second home for work under one client,
say, whose sessions are invisible to a plugin reading only the first.
`HERDR_AUTO_TITLE_CLAUDE_DIRS` names the others, and `transcript.Layout.Find`
tries each home in order, with its own two-step lookup inside each, so a session
found in the first costs what it cost before the setting existed. The homes are
named rather than discovered: a scan for anything shaped like a configuration
home would read directories the user never pointed the plugin at, which is the
one thing this source does not do. Both settings are read in
`internal/app/config.go` with every other one and reach the reader as
`Config.ClaudeDirs`, already in search order, so `internal/claude` reads no
environment at all: a reader is built over the homes it is handed, and no home
at all answers nothing. An entry that is not a directory when
the plugin starts is reported and searched anyway: a home can be created a
minute later, and a miss costs one glob.

Three lines in a transcript can name a session, in this order:

- `custom-title`, the name the session was given: at launch, where it is the
  first record and no `ai-title` ever follows, or later with `/rename`. Claude
  Code keeps writing the old `ai-title` beside it after a rename, alternating
  the two to the end of the file, so the name is kept apart from the generated
  title and outranks it whatever order they arrive in. The terminal title
  already follows a rename, so this matters where the terminal title is
  missing, or after `/clear`, whose new transcript carries the name and no
  `ai-title` at all.
- failing that, `ai-title`, the title Claude Code generates and puts in its
  terminal title. It is generated once, from the first prompt, and the same
  record is then repeated for the rest of the session: it does not follow the
  work, and none of two hundred transcripts held a second distinct one. The
  name moves only when the user gives the session one, which is the line above.
- failing that, the **first prompt the user actually typed**, which is what
  Claude Code's own session list shows for an untitled session. A prompt that is
  a slash command yields the command and what it was called with
  (`/code-review spec.md` → `code-review spec.md`): the argument is usually what
  tells one run of a command from the next.

Telling the user's prompt from the rest is not cosmetic. A slash command expands
into the conversation as further user messages, and a resumed session opens with
a caveat block written by the tool; either would name a tab after the plumbing.
The transcript marks what the user typed with `origin.kind: "human"`, and only
those lines are read.

Pi's session file is read the same way (`internal/pi/transcript.go`), with the
differences that follow from how Herdr and Pi behave. Herdr reports a Pi session
as `kind: "path"` — the absolute path of the `.jsonl` file the pane's Pi holds —
so there is no home to search and nothing to configure:
`herdr.AgentSessionInfo.Path` refuses a path unless it is absolute and already
clean, `internal/pi` refuses one that does not end in `.jsonl`, and it is then
opened as it is. Pi derives no title of its own, so two lines can name a session:

- `session_info`, which `/name` and `--name` write. The last one wins, and one
  without a name is the user clearing it.
- failing that, the first prompt the user typed, which is what Pi's own session
  picker shows for an unnamed session. Only its first line is kept.

The header line says where the session was started, which is where its branch
is read from. Pi documents its format (`docs/session-format.md` in its package),
so unlike Claude Code's it is not expected to change without notice. A session
first seen long after it started is read at both ends — the head for where it
started and its first prompt, the tail for the name it was last given — and
from wherever it grows after that; the Claude reader reads the tail alone,
because a title Claude Code has given a session is repeated there. Both follow
their files through `internal/transcript.Follower`, which keeps the offset,
starts over on a file that shrank and waits for a half-written last line; the
head read is its `HeadAndTail` catch-up, so each package parses only its own
lines.

Three costs are worth stating plainly:

- **It reads what the user said to their agent.** That is why it can be turned
  off with `HERDR_AUTO_TITLE_TRANSCRIPT=false`, and why nothing else in the
  plugin reads a file it was not pointed at. The one thing it writes there, and
  only when asked to, is [a name the user gave the tab](./session-names.md).
- **The format is undocumented.** `custom-title`, `ai-title` and
  `origin.kind` are Claude Code's internals and can change in any release. A
  transcript that no longer carries them yields nothing and the source
  declines — the failure mode is the tab named as it was before this existed,
  not a wrong name.
- **The session id becomes part of a path.** It arrives over the socket, so
  `herdr.AgentSessionInfo.ID` refuses it unless it is shaped like a UUID rather
  than cleaning it, for every agent whose files are found by id.

#### Antigravity CLI annotations

Antigravity CLI sets no terminal title at all, so without this source its tab
carries nothing but the agent's name. Herdr's `agy` integration reports the
session id the same way the Claude hook does, as `agent_session` with
`agent: "agy"`, and the agent keeps a title it generated for every session in
`~/.gemini/antigravity-cli/annotations/<id>.pbtxt`: protobuf text format
holding one field, `title:"Casual Greeting And Request"`.

`internal/antigravity` reads that field and nothing else. The agent's state
directory is not configurable, so the reader builds it from the home directory
rather than taking it from a variable. The same switch turns it off,
`HERDR_AUTO_TITLE_TRANSCRIPT=false`, and the session id is refused the same way.

Two differences from the transcript are worth knowing:

- **The title is written once**, when the session opens, and is not revised as
  the conversation moves on. A tab names what the session started as.
- **It says nothing of where the agent works**, so the topic carries no
  directory and the branch is the pane's own. The file is a few dozen bytes and
  is read whole on every poll; nothing is remembered between polls.

### Foreground process

Only a lone process names a pane. An editor reports as `nvim`; a build tool
reports as `esbuild` and five `node`s, and picking one of those would be
guesswork when the pane's terminal title already says what it is doing. A shell
as the foreground process means there is no activity, not that the shell is the
name.

An interpreter is not a kind either. A Python program runs as `python3.13`
under uv and as `Python` under a macOS framework build, and either way the name
says the language, not the program, which the terminal title already names.
`runtimeName` refuses it here, in `paneKind`, and not in `isGeneric`: a terminal
title that is only the interpreter, which fish sets for a bare REPL, is still
the activity, so `python3.15` keeps its version.

What this source produces is a **kind** — the program, not the work.
`qualify` binds a kind to whatever a higher source found, and `stripKind` drops
a kind a detail already carries, so `nvim › auth.provider.ts - Nvim` does not say
the same thing twice. A kind with nothing left to add stands alone:
`dashboard › nvim` for an editor with no file open. An agent is the one kind
that is not bound here — only stripped — because it is a field of its own, which
the user can switch off.

A workspace's topic (`HERDR_AUTO_TITLE_WORKSPACES`) is read by a chain without
this source (`topicChain`), which reads the terminal title without binding a kind
either, so a topic says `auth.ts` where the tab says `nvim › auth.ts`. A
workspace outlives every command typed in it, and a topic that followed the
process would rewrite itself at every prompt — which is what the tab under it is
already for.

A mapping from command lines to friendlier names (`yarn dev` → `Dev`) was
specified and is deliberately not built: the commands it would map are invisible
in the process table, visible only in the terminal title, and a source below the
terminal title can never fill an activity the terminal title has already filled.

**On Windows this source and the remote one below are mostly silent.** Herdr lists
only the pane's shell or a recognized agent as what a pane there is running —
see [the socket API](./herdr-socket-api.md) — so an editor or an ssh or mosh
session never reaches either source, and its tab is named from the terminal
title and the directory alone. Process names arrive there with an `.exe` the state package
strips, so `pwsh.exe` is read as the shell it is.

### Remote sessions

A pane running `ssh` is named after the machine it reached, not the directory it
was launched from: `ssh › prod-01`, and
`ssh › prod-01 › Restart the queue workers` once the remote shell has something
to report.

Which panes are remote sessions is answered in one place, the `remotes` table
in `remote.go`. A row names the process that runs the session, the mark it puts
in a title, how its arguments yield the host, which runs open no remote shell,
and the prefix the program puts before the remote title, if any. The source,
the terminal title, the foreground process, the git branch and the workspace
topic each ask that table rather than naming a transport, so another transport
is one more row. ssh is the first; its host parsing lives in `ssh.go`. The
source reports itself as `remote` in the debug log, whatever the transport.

**The mark goes on the host rather than into the activity slot**, because the
activity is contested — a remote shell sets a terminal title, that title
outranks anything this source could put there, and the tab would stop saying it
is remote at exactly the moment it has most to say. Nothing else names a
machine, so the host slot has no such competition.

The user is dropped: `root@prod-01` and `deploy@prod-01` are the same machine,
and a tab bar has no room to say who is logged in. Options are parsed rather
than guessed at, so `ssh -p 2222 prod-01` and
`ssh prod-01 tail -f /var/log/syslog` both yield `prod-01`.

A destination that cannot be read leaves the mark standing alone, as `ssh`,
rather than letting the working directory take the context. It briefly did the
opposite — with no host to bind to, the mark went into the activity slot — and
that put it back in the contested half, where the remote shell's own title
outranked it and a remote tab read exactly like a local one.

**Only the pane's foreground process marks it remote**, the last one
`pane.process_info` lists. Everything before it is a descendant, and programs
start ssh of their own: `git push` to a GitHub remote, Claude Code checking it
can reach GitHub, and ssh itself for a `-J` jump host. When any ssh in the list
counted, an agent's tab read `ssh › github.com` while the check ran, and a jump
named the tab after the bastion rather than the destination.

While ssh connects, the terminal title is still the local shell's, and a shell
that titles its window with the command it runs says `ssh root@prod-01` — which
read `ssh › prod-01 › ssh root@prod-01` until the remote prompt replaced it. A
title opening with the word `ssh` in a pane running ssh is therefore not an
activity. It is recognized by that word rather than by the host because fish
trims the command to twenty columns, leaving `ssh deploy@productio`.

### Mosh

A mosh session is the second row of the table, marked the same way and for the
same reasons: `mosh › devbox`, or `mosh` alone when the host cannot be read.

What runs is `mosh-client`, which the `mosh` wrapper execs once the connection
is set up. The wrapper hands on its own arguments as one argument,
`-# <arguments joined by spaces> |`, ahead of the server's address and port, so
the host is the first word there that is not one of mosh's options or an
option's value. A quoted `--ssh` value arrives split into words too, so the
words after `--ssh` are read as ssh's options: in `--ssh="ssh -i key" prod-01`
the key is not taken for the host. A remote command follows the host and is
left to the terminal title, as with ssh. Options are read as mosh's
Getopt::Long reads them: a long name after one dash or two, or any prefix of
it, so `-port 60001` and `--serv PATH` are skipped like `--port`. A prefix that
is ambiguous or names no option makes the wrapper exit before mosh-client
runs, so it never reaches a pane and needs no reading.

The joined line loses what the shell quoted, which leaves two cases it reads
wrong. A space inside an ssh option's value (`-o ProxyCommand="nc %h %p"`)
splits it, so a piece of the value is taken for the host. And after a spaced
`--ssh` value, mosh's own `-o` cannot be told from ssh's, which takes a value,
so the host is skipped and the tab reads `mosh` alone.

mosh-client puts `[mosh]` before the remote title, which only repeats the mark,
so it is dropped in a mosh pane and nowhere else. The local shell's `mosh devbox`
title is refused while mosh-client connects, as `ssh root@prod-01` is.

The wrapper itself, while it sets the connection up over ssh, is not read:
that phase lasts a moment and its tab is named as before.

### The git branch

The branch a pane is on, read from the files under `.git` and never by running
git: `git rev-parse` measured 12.37 ms against 0.019 ms for reading `HEAD`, on a
poll whose whole snapshot costs 0.47 ms. The reading is not cached between polls
— at 0.038 ms including the walk up to the repository, a fresh answer costs less
than remembering a stale one, and a checkout shows up in the tab within one
poll. It is read only for the panes the poll reads at all
([the poll loop](./poll-loop.md)), and once per directory however many share it.

**Which directory the branch is read from is not the pane's alone.** A coding
agent sent into a worktree never moves the pane's directory: it enters the
worktree internally, so the branch came back from the repository root as the
trunk, and the trunk contributes nothing — fourteen agent panes on fourteen
feature branches read alike. Both checkouts are therefore read — the pane's own
directory and the agent's — and the agent's answer is preferred when it belongs
to the same repository and has something to say. It is an override with a
fallback rather than a replacement, so a pane never loses a branch it used to
show: where the agent has nothing usable to say, the answer is the one this
source always gave.

Where the agent is working comes from the session transcript already opened for
its topic, as `claude.Topic.Dir` (`internal/claude/transcript.go`), and is `""`
when the transcript names none — no extra read, and nothing is opened that was
not going to be read anyway. The transcript carries a `cwd` on its `user`,
`assistant`, `system` and `attachment` lines but not on `custom-title`,
`ai-title`, `last-prompt`, `mode` and several other types, so the reader
remembers the last line that carried one. It is reported as the transcript
spelled it, and only an empty value is refused, because that would erase the
directory the session last named; whether a path can be a checkout at all is
settled where one is read. It is cleared by the truncation reset and
survives the lost-path reset, exactly as the topic does — a transcript that was
replaced says nothing until it has been read again, and one whose file has gone
missing still says what it last said.

**The choice happens after both are labelled**, in `Git.Resolve`
(`internal/resolver/git.go`): the pane's checkout is labelled, and a non-empty
label from the agent's checkout replaces it when
`git.Checkout.SameRepository` holds. Labelling first is the whole reason there
is no second set of rules. An agent on a trunk labels to `""` and loses without
anything here testing for a trunk; a detached agent labels to its short hash and
wins without anything here testing for detachment. An earlier version decided
between the two *checkouts*, before either had a label, and had to re-derive
both of those facts to do it.

The equivalence holds where a repository records no default too, but only
because the trunk rule below reads a conventional name as one. Without that, an
agent standing on `main` there would label non-empty and take the tab from the
pane's own branch, since there is no recorded default for the label to match.

**Belonging is settled two ways** (`belongsToPane`), because a pane that holds a
repository and a pane that holds none are answerable by different evidence.
`SameRepository` compares `CommonDir`, the directory holding the refs a
repository shares with its worktrees, identical for a repository and every
worktree of it. Two checkouts outside any repository do compare equal there, and
are stopped by the agent's label being empty rather than by a guard, which would
be one that could never change an answer.

A pane whose own directory holds no repository has no common directory to offer,
and nothing of its own to lose, so containment decides instead: the agent's
answer is taken when its directory lies under the pane's. That admits a pane
sitting in a directory of checkouts — a shape one pane per project produces
often — and still refuses an agent that has walked out of the pane's tree.
Containment is tested with `filepath.Rel` and a refusal of any `..`, not with a
prefix of the spelling, because `code-review` begins with `code` and is not
inside it. It is offered only to a pane with no checkout: a pane that has one
must not gain a nested clone's branch this way, which is a real shape wherever a
vendored dependency carries its own `.git`.

**A directory that is gone is refused where directories are read**, in
`git.discover`, beside the empty and relative paths it already rejects. A
worktree is removed while a transcript that named it keeps saying so, and the
walk up from a path that no longer exists lands on the repository above it —
whose branch is a real one, and would stand in for the pane's. That is not this
source's problem alone: a shell left in a deleted directory reports its parent's
branch the same way.

It catches a path that is gone, and only that. A directory that outlived its own
`.git` file still exists, so the walk up still answers with the repository above
it — a shape no check here can tell from a legitimate subdirectory of a
checkout, which this source deliberately resolves upward.

**The two common directories are compared cleaned and not resolved.** Both sides
come out of `git.discover` (`internal/git/git.go`), which already cleans the path
it walks from, so the comparison is exact on two clean absolute paths. Where a
checkout is reached through a symlink or an alias on one side only, the two
spellings differ and `SameRepository` is false: the pane keeps its own branch,
which is today's behaviour and never a wrong label. Resolving symlinks instead
would cost two extra stat-walks per pane per poll on the hot path, against a
case where the feature merely does not activate. It is a deliberate trade, not
an oversight.

**The context does not follow the agent — only the branch does.** Two reasons,
and the second is the sharper one. A worktree's directory names nothing worth
leading a title with: `annotation-drift` says nothing about the project `dashboard`,
which is what the pane's own directory still says. And the rule below, that [a
branch equal to its context is
dropped](#a-worktree-does-not-say-its-branch-twice), would then delete the branch
outright — a `.claude/worktrees/<branch>` directory's basename *is* the branch, so
context and branch would arrive identical and the segment this source exists for
would silently go.

*Within* one poll the answer is memoized by directory (`Poll.checkout`,
`internal/reads/reads.go`), because the tabs of a project usually share one: six
tabs of the same checkout walked the same tree six times, and a memo that is
thrown away with the poll that filled it cannot hand back a stale answer, which
is the only thing the refusal to cache between polls is about. A pane whose agent
sits in a different directory costs a second walk, so a poll walks once per
**distinct directory** rather than once per tab — and two panes whose agents
share a worktree still collapse to one.

A branch says which slice of a project a tab is on, so it qualifies the
**context**: `dashboard › feat/oauth › nvim › auth.ts`. Three rules keep it from
saying anything it has not earned:

- **The trunk contributes nothing.** Which branch that is comes from the
  repository itself, `refs/remotes/origin/HEAD`, rather than from a list of
  names: a team whose trunk is `develop` gets the same silence, and a branch
  actually called `main` off a `develop` trunk still shows. A repository with
  no remote records no default, and nothing else in it says which branch the
  others were cut from, so there alone a name only a trunk carries — `main`,
  `master`, `trunk` — is taken to be one. Compared exactly, so `Main` is still
  a branch.
- **A name that fits is left whole.** `feat/oauth` keeps the namespace that
  tells it from `fix/oauth`. Only a name too wide for `BranchMax` is reduced,
  and then an issue key wins outright (`bugfix-asa-cpanel-uapi-mc-13675` →
  `MC-13675`) because it identifies the work whatever convention wraps it;
  failing that the namespace goes and the rest is cut at a whole word. A name
  with no slash marks no namespace, so when the cut would leave its first word
  standing alone, that word is taken for one:
  `chore-prettierignore-nested-worktrees` would otherwise read `chore`, which
  every branch in that convention begins with. No list of known namespaces is
  involved, because a list fits only the team it was written for.
- **A detached HEAD says so**, with the short hash — it is where commits get
  lost, and silence there is indistinguishable from sitting on the trunk. A
  rebase is the exception: it detaches HEAD but records the branch it set aside,
  and that branch is still where the user is, so the tab keeps its name instead
  of taking a new hash on every step.

A worktree and a submodule are followed through the `gitdir:` file to their own
HEAD, and to the shared refs their default branch lives in.

**Following the agent live makes the branch flicker.** Across the longest
sampled session, 18 worktrees in one transcript, there were 90 transitions and
89 branch segments: median life 423 s, p25 75 s, 14 under 30 seconds and two
under 5. Almost all were worktree → root → worktree, so the reader watches a
segment appear and disappear rather than one name change into another. Two
things do not go wrong — the tab's position is a decorator in front of the title
and does not move, and the rename rate is the poll interval, so nothing renames
faster than a tab already could — but one does: a branch appearing re-truncates
the activity tail at `MaxLength`, so the end of the title changes for a reason
the reader cannot see. That is the honest cost of following the agent live, which
is what was chosen over damping it.

**This source was here before, and was removed** (2d90d74). It sat at the same
confidence but filled the *activity* slot, where the terminal title outranked it
— so it spoke only for a plain shell in a repository, and there it guessed:
`fix/filter-sentry-errors-…` became `filter`, and `develop` became a word every
tab carried alike. Moving it into the context is what makes it visible beside an
agent or an editor; reading the trunk from the repository is what retires the
guess that produced the noise.

It stays out of an ssh or mosh pane. The branch is read from the directory
ssh or mosh was launched in, which says nothing about the machine on the other
end, and a branch printed beside `prod-01` reads as that machine's.

### Working directory and the fallback

The basename of the pane's directory, which is normally the project name.
`foreground_cwd` is preferred over the shell's own `cwd`, with `cwd` behind it
for the panes Herdr reports no foreground directory for. `cwd` is the pane's
shell, and a subshell leaves it behind in the directory that shell was started
from: `chezmoi cd` runs `$SHELL` in the source directory, and the pane keeps
reporting the old `cwd` for as long as the subshell lives — the tab would go on
naming a project the user has left. The foreground process follows what is
running right now, which is the point: what is running right now is what the
pane is showing.

Both of those are the snapshot's guess, and the pane a tab is named from does
better: `pane.process_info` reports each foreground process with the directory
it is itself in, and the entry whose `pid` is the foreground process group's is
the pane's own foreground process; the client moves it last, and its directory
is the pane's. That is what the poll reads, and the
snapshot's pair stays behind it for the panes nothing is read for.

The difference is what an agent spawns. `foreground_cwd` is the deepest
descendant's, and an agent's descendants are its own machinery: an MCP server
started as `uv run --directory ~/gimp-mcp` is a foreground process of the pane,
so a tab holding that agent was named after the server's directory. Reading the
agent's own directory instead names the project it is working in — which is not
the shell's `cwd` either, because that shell was left behind when the user
moved on.

Directories that say nothing — the home directory, the filesystem root, a
relative path — yield nothing, and a tab left with no name at all becomes
`Shell`. On Windows the home directory is matched without regard to case, which
is how Windows spells one. The title oh-my-posh sets by default,
`pwsh in dashboard`, is refused as a shell prompt is: it names the shell and
the directory the context already names.

A directory is read in the syntax it is spelled in, not this computer's: one
spelled from `/` is a Unix path on any client. The desktop app reports a
connected machine's directories as that machine has them, and Windows'
`filepath` reads `/srv/app` as relative, so a Windows client named every Linux
tab `Shell`. A Windows path on a Unix client is not handled; no connected
Windows machine has been measured.

## A worktree does not say its branch twice

`git worktree add ../feat-oauth feat-oauth` makes a directory and a branch of
the same name, and the two are one fact rather than two: the title would read
`feat-oauth › feat-oauth › nvim`. The branch is dropped when it matches the
directory exactly, because the directory leads the title and the branch only
qualifies it. The whole name is compared, before any cut to `BranchMax`: cut
down, `chore-prettierignore-nested-worktrees` no longer matches its directory,
and the title would say the one fact twice, in two spellings.

The rule is about a pane whose *own* directory is a worktree — a user who moved
into one and is working there themselves. A branch that came from an agent's
directory never reaches it: the context stays the pane's, so the two halves are
read from different directories and are two facts rather than one.

Exactly, and no more than that — the rule below makes the same trade. A worktree
whose directory spells its branch differently (`xl-knp-3` against `xl-knp.3`)
keeps both, because nothing here can tell a near-miss from two real facts.

## Session-only mode

`HERDR_AUTO_TITLE_SESSION_ONLY=true` names a tab or pane only from the name its
agent session holds, and leaves the label alone until one exists:

| Agent           | Name used                                                 |
| --------------- | --------------------------------------------------------- |
| Claude Code     | its custom or generated title                             |
| Codex           | its index name                                            |
| Pi              | its session name                                          |
| Hermes          | its native title, when `title_source` is `llm` or `user`  |
| Antigravity CLI | its annotation title                                      |
| Grok Build      | its summary's `generated_title`                           |

Opening-prompt fallbacks are skipped, and nothing else stands in: no terminal
title, process or directory. A missing name, or one that sanitizes to a generic
fallback, keeps the existing label, including after the agent exits or `/new`.
Only Hermes says where its title came from (`derived` is its provisional
opening-prompt title, and is skipped), so another agent's stored name may still
be prompt text.

The position, pane ID, icon and status decorations still apply to a usable
name. Workspace topics keep their own resolver but share the session reads, so
they skip the same fallbacks. With `HERDR_AUTO_TITLE_TRANSCRIPT=false` there is
nothing left to read, so Auto Title warns and renames nothing. How the mode
treats existing names at startup is in
[manual rename protection](manual-rename-protection.md#session-only-startup-and-persisted-names).

## The workspace topic

The sidebar row under a workspace's name shows its `topic` token, which is what
the workspace's active tab is doing: its agent's name and activity from the
chain without the foreground process, formatted as one string (`Topics`). The
directory and the branch are left out, because the label above names the
project and Herdr draws the branch beside it on its own. An ssh or mosh
session is the exception: its host is the task rather than the project, so
`ssh › prod-01` leads the topic. An agent's name alone says only that it is
there, so an agent that has not said what it is doing, like a bare shell or
editor, has no topic, and an empty topic clears the token rather than falling
back to `Shell`.

The topic is cut only when `HERDR_AUTO_TITLE_WORKSPACE_MAX_LENGTH` is set. By
default it is sent whole and Herdr fits it to the sidebar, which knows how wide
it is; a guessed width would be wrong at every other one.

## The workspace is not repeated

Herdr shows the workspace above its tabs, so a tab in the workspace it is named
after spends half its width repeating what is already on screen. That half is
dropped: in a workspace called `dashboard`, a tab reads `nvim › auth.ts` rather
than `dashboard › nvim › auth.ts`.

The label is whatever its owner typed, or the basename of the directory Herdr
took it from: opaque text that says where a tab is and nothing else. It is
matched whole and against the context alone. A label an earlier Auto Title
wrote, `kids-study › worktree › Pair Pau's iPad`, matches no context, so a tab
under it says its project again until that workspace is renamed or closed.

It is dropped only when something else remains — a tab reduced to nothing has
lost more than it saved — and only on an exact match, so a tab whose directory
has left its workspace behind is exactly the one that keeps saying where it is.
A branch counts as something remaining, and the match is against the directory
alone, so a tab in the workspace of the repository it is in reads
`feat/oauth › nvim`: the half that repeats goes, the half that distinguishes
stays. An agent's name counts too, but only while it is going to be shown —
which is why it is dropped before this runs rather than after.

## The directory can be bounded or hidden

The directory leads a title, so in a narrow tab bar it can take most of it:
with `MAX_LENGTH=15`, `SiteLine › ` is eleven columns of fifteen. The rule
above drops it only under a workspace of the same name, and a workspace named
after the work rather than the repository never matches.
`HERDR_AUTO_TITLE_DIRECTORY_MAX` bounds it in columns, and `0` hides it.

It is called the directory and not the repository because that is what it is:
the basename of the pane's directory, `web` in `SiteLine/web`. A remote host
sits in the same slot and is never bounded, because it is the one thing a row
of remote shells is told apart by.

The bound applies after every comparison. Each of them matches whole names, and
cut down to `Sit`, a directory no longer matches the workspace or the branch it
repeats. A cut can also make the directory equal a branch or a workspace that
differed from it whole, `web` in `web-v2` on the branch `web`, or `web-admin`
under the workspace `web`, so both passes run again on what is left. A bound
narrower than the directory's first character, a wide one under a bound of one,
keeps that character rather than cutting the directory to nothing. Hidden, the
directory still names a tab that has nothing else to say, for the reason the
workspace rule keeps it.

Only a tab title is bounded. A workspace topic keeps its directory whole, and so
does a pane label: under its tab, a pane's own directory is often the very thing
that tells it apart, `api › nvim` beside a tab in `dashboard`, and the tab row
above already drops a directory the two share.

Hiding is different: `0` reaches pane labels too. It says the directory names
nothing worth reading, and the case it is set for most is a split of agents in
their own git worktrees, `.claude/worktrees/s1107-165441` beside
`.claude/worktrees/s1107-164218`. Kept on the pane the tab is not named after,
the folder leads the one row that says what that agent is doing, and it moves
to the other pane whenever focus does. A pane with nothing but its directory
still keeps it, by the same guard as a tab.

## A pane is named for what tells it from its tab

Pane naming is on unless it is turned off ([configuration](./configuration.md)).
The same chain names a pane, from that pane's own state rather than from
the pane its tab speaks through — which is the point, because a tab speaks
through one pane and the goto panel lists them all.

The panel puts a pane's row **under** its tab's, so the rule of the section
above applies again with the tab in the workspace's place: a part the tab's
title was built from is worth less on the pane's row than a part that tells the
two apart. It is the same rule in the code too (`withoutAbove`): a title drops
what each row shown above it carries, the workspace for a tab and then the tab
for a pane, and keeps everything when that would leave nothing. A split of two
agents in one repository reads

```
pane-rename › herdr-auto-title pane      the tab, truncated
  herdr-auto-title pane 重命名            the pane the tab speaks through
  herdr-reviewr                          the pane doing something else
```

The comparison is against what the tab was built from, **not** against the tab's
finished title. Those differ whenever the tab dropped a part for repeating the
workspace: the workspace is still on screen above them both, so a pane that
picked it back up would put it there a third time. What the tab is built from is
read from the tab's own pane, so that pane is read even when the user has claimed
the tab — unread, it would have no branch, and whether a pane kept the branch
would depend on the order the panes happened to be named in.

**The activity is never dropped, whatever the tab says.** Where a pane is has a
row of its own above it; what it is doing is the whole of what a pane's row is
for. That is why the first row above keeps its activity and loses the directory
— and why it ends up carrying more than the tab, which had to truncate the same
words to fit the directory in front of them.

**Two panes of one tab are therefore asymmetric, and it reads as a bug.** Two
agents on two worktrees of one repository leave the tab named from the pane it
speaks through, so that pane's row loses the branch the tab already carries
while its sibling keeps its own:

```text
dashboard › feat/oauth › claude › Poll loop rework   the tab
  Poll loop rework                                   the pane the tab speaks through
  fix/token › Token refresh                          the pane doing something else
```

One row shows a branch and the other does not, which is the rule working rather
than failing. It only bites where the speaking pane has an activity: with
nothing but a context and a branch, everything it has is on the tab already, and
the `kept == (Parts{})` guard hands it back, so the row reads `feat/oauth ›
claude` instead of nothing.

**A pane whose only fact is its directory keeps it**, and then does repeat its
tab. There is nothing else known about such a pane, and the alternative is what
Herdr shows for a pane with no label at all: the name of the agent in it, which
is the same word on every row of the session and the reason this setting
exists.

## The agent's name is optional

The agent's name is left out of every title unless
`HERDR_AUTO_TITLE_AGENT_NAME=true` asks for it. Most sessions run a single
agent, so its name repeats on every tab without telling any two apart, and some
terminals say which agent holds a pane on their own; either way the name costs
columns the work could use.

Off means off, including the case where the name is the entire title: a pane
whose agent has reported nothing then reads as its directory, `dashboard`, or as
the generic fallback where there is no directory either. Keeping the name for
that one case would make the setting a rule with an exception, and the exception
would have to be explained to everyone who set it.

The name is still stripped from the *edges* of an activity that carries it,
under either value, so an agent signing its terminal title cannot smuggle the
name back in as text. Nothing looks for the name anywhere else in an activity: a
repository called `claude-mcp` keeps its title.

**It is a switch, not a format string.** A template — `{agent} › {activity}`,
with the name dropped by leaving `{agent}` out — is the more general answer, and
it costs a grammar to parse, validate and document, plus a rule for the
separator a placeholder leaves dangling when it resolves to nothing. That last
case is not hypothetical: an agent that never reports its work is ordinary, and
`{agent}: {activity}` would leave `dashboard › claude:` in the tab bar. One bit
was what was asked for, so one bit is what is stored.

Because the name is a field of its own rather than a prefix glued onto the
activity, the repetition check sees the activity as it is. A tab whose agent
titles its terminal after the project it was started in reads
`dashboard › claude` rather than `dashboard › claude › dashboard`.

## The position is not a part of the title

Every title carries the tab's place in its workspace in front of it, which is
the key that switches to that tab: `3 · dashboard › nvim`. Herdr labels an
unnamed tab with that same position, so naming a tab is what takes the number
away — and a tab bar of names is a tab bar the user has to count along to reach
the fourth one.

**It is a decorator, `Numbered` (`internal/resolver/position.go`), not a
source.** A source answers what a tab is about from what a pane holds; the
position says nothing about that and comes from the workspace instead. Wrapping
the resolver keeps the ladder about content, and keeps `Resolve` returning the
label that will actually be set — which is what the manual-rename bookkeeping
compares against.

Three things follow from what the tab bar does with a title:

- **The position leads.** Truncation cuts the tail (see
  [Sanitization](sanitization.md)), so a position at the end is the first thing
  a long title loses — exactly the titles a user is scanning when they reach
  for a key. In front it also puts every number in one column.
- **The mark is `·`, not `›`.** The parts separator would read as if the
  position were one more thing the title says about the tab.
- **It is counted against `MaxLength`, not added to it.** The decorator reads
  that bound off the resolver it wraps rather than being handed one of its own,
  so there are not two numbers to keep in step. The body is only cut to what
  the prefix leaves — it arrives sanitized, and truncating an already-truncated
  title again is the same cut, one column further in. Where nothing would be
  left — a tab bar narrower than the number itself — the number goes and the
  name stays.

`HERDR_AUTO_TITLE_POSITION=false` drops the decorator.

## The pane ID is not a part of the label either

`HERDR_AUTO_TITLE_PANE_ID=true` puts each pane's Herdr ID in front of its label:
`[w1:p2] billing › claude`. The ID is what `herdr agent prompt`, `pane read` and
every other pane command address a pane by, and without it a user handing one
agent the pane of another had to look it up with `herdr pane list` first.

It is a second decorator, `PaneIDs` (`internal/resolver/pane_id.go`), for the
reasons the position is one: it says nothing about what a pane holds, and the
label it returns is the one that will be set, which the manual-rename
bookkeeping compares against. It follows the position's rules too — the ID
leads, it is counted against `MaxLength`, and where nothing would be left of the
name the ID goes and the name stays. The brackets rather than `·` keep it from
reading as a tab position when the goto panel lists both. It is off by default:
the ID is noise to anyone not addressing panes by hand.

## The icon is not a part of the title either

`HERDR_AUTO_TITLE_ICONS=true` puts a Nerd Font icon for what a pane runs in
front of its tab and pane labels: a robot for an agent, a server for an ssh
or mosh session, a program's own mark for the common ones (`nvim`, `git`,
`docker`, `psql`, `htop`, `cargo`...), a gear for any other program and a prompt
for a bare shell. The table is `programIcons` in `internal/resolver/icons.go`.

It is a pair of decorators, `IconedTitles` and `IconedPanes`, for the reasons
the position and the pane ID are: the icon says nothing a source could supply,
and the label it returns is the one the manual-rename bookkeeping compares
against. It sits inside both — `1 · <icon> billing`, `[w1:p2] <icon> api` —
because those two are keys a user types, and keys lead.

The icon is read off the foreground process alone, the one
`PaneProcesses` lists last. A descendant is not what the pane is for:
Neovim runs its language servers under `node` and `git push` runs `ssh`, and
either would otherwise take the icon. It is not `paneKind` either, which
declines a runtime such as `node` and a remote session: neither says what the
work is, so neither names a title, but each is still a kind of program.

It is off by default. The glyphs are in the Private Use Area, a terminal
without a Nerd Font draws each as a box, and the plugin runs in the server,
where nothing says what font the client that draws the tab bar uses.

The glyphs need Nerd Fonts 3.0 or later: the agent's robot is an Octicon that
2.3 lacks. On Windows only two icons ever show, the agent's and the shell's,
because `pane.process_info` there lists nothing that runs under the shell.

## Twin titles can be told apart

Every tab is named on its own, so two tabs whose agents chose the same title
read the same, and the rule above that drops a workspace's directory makes that
likelier: two Claude Code sessions titled `Fix OAuth redirect`, one in a
workspace `dashboard` and one in `api`, both read `1 · Fix OAuth redirect`.
The workspace row tells them apart only where it is on screen beside them.

`HERDR_AUTO_TITLE_DISTINCT=true` compares the tabs a poll can name, across the
whole session, by the title the chain gives each before any decorator, so the
position does not hide a twin. Each group of tabs that read the same climbs a
ladder (`Deterministic.Qualifiers`) and takes the first rung that leaves every
tab in the group with a title no other tab in the session carries:

1. **The directory, cut to `DIRECTORY_MAX`**, so the activity keeps the width
   the bound left it: `dash › Fix OAuth redirect` beside `api › Fix OAuth
   redirect` under a bound of four.
2. **The whole context**, as the chain found it, before the workspace row or
   the bound took it away: `dashboard-web › Fix OAuth redirect` where the bound
   made both read `dashboard`.
3. **The start of the agent's session id**, the first group of its UUID:
   `3fa9c1d2 › Fix OAuth redirect`. It takes the context's place rather than
   adding to it, since the context is what the twins share.

A bound is respected where it can be and given up where it cannot, but
`DIRECTORY_MAX=0` is never undone: whoever set it asked never to see the
directory, so under `0` both directory rungs are skipped and twins go straight
to their sessions. Twins with no session to tell them apart keep their title.

A rung is judged on the finished titles, against every tab rather than the
group alone: in a workspace `other`, a third tab already reading
`dashboard › Fix OAuth redirect` keeps the first rung from giving a twin the
same title, and the group moves on to its sessions. Groups are taken in the
order of their titles, so which one claims a title first does not depend on
the order the session lists them.

A tab `HERDR_AUTO_TITLE_SESSION_ONLY` leaves alone, one whose session has no
title yet, is no twin either. Every such tab reads as the generic fallback, and
a qualifier would put a directory or a session id where that setting shows
only a session's own title.

A tab with no value of its own, a pane in the home directory beside one in a
project, keeps its title: once its twin says where it is, the two already
differ. A group no rung tells apart, two shells in one directory, is left as it
is, because a made-up difference would be worse than none. The branch is not on
the ladder: twins on different branches already read differently, unless
`BRANCH_MAX` cut both to the same words, and a dropped trunk is the same trunk.

The qualifier is decided again at every poll, from that poll's tabs alone, so a
tab whose twin closes reads as it would have without one. That is the cost, and
why it is off by default: a twin coming or going renames the other tab. Three
cases look like flapping and are not, or only once:

- **A read that fails** answers with the pane's last one, so a twin read once is
  still compared; only a tab never read is left out, and it is not named
  either.
- **A tab another program starts labelling** stops being a twin, because it is
  no longer Auto Title's to name, and its twin loses the qualifier.
- **A tab the user renames** is still compared in the poll that first sees the
  new label, since that poll is the one that claims it; the next leaves it out,
  so its twin is renamed once more.

Only tabs are compared; a pane is named against its own tab already, and the
workspace topic is not a label anyone switches by.

## The agent status is not a part of the title either

`HERDR_AUTO_TITLE_AGENT_STATUS=true` puts a mark for what a tab's agents are
doing in front of its title: `◉` idle, `◐` working, `●` blocked and `✓` done. A
tab with no agent reports `unknown` and carries no mark.

It is a decorator, `StatusTitles` (`internal/resolver/status.go`), for the
reasons the icon is one. It sits between the position and the icon —
`1 · ◐ <icon> billing` — because the position is a key and keeps the lead,
while the status is what changes and reads first after it. Only tabs carry it:
a pane label is reached through the goto panel, which is not where a user
glances to see whether an agent is done.

The mark is the tab's `agent_status` as Herdr aggregates it, not the context
pane's, so a tab named after an editor still says its agent is blocked. Herdr
ranks a finished agent above a working one
([the socket API](./herdr-socket-api.md#what-the-objects-carry)), and the mark
follows that rather than ranking on its own: it then agrees with Herdr's own
sidebar, and `done` is what asks for a look.

It costs nothing to read, because the snapshot already carries the status, but
every change of it is a rename, and focusing a tab that reads `done` is one
more. That is why it is off by default. The marks are plain Unicode, so no
Nerd Font is needed; `◉`, `◐` and `●` are East Asian Ambiguous, and a terminal
set to draw those wide gives each two columns where the bound counts one.
