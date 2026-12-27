---
type: doc
title: 'Session Names'
description: 'How a tab name the user set by hand reaches the agent session in that tab, which names are written and when, why nothing is typed into the agent, and what Claude Code still remembers of the old name.'
tags: [architecture]
created: 2026-12-21
---

# Session Names

Rename a tab by hand and Auto Title leaves it alone, but the agent session in it
keeps the name it had. Once the tab is gone, `claude --resume` lists that session
under a generated title, and the name the user knew it by is nowhere.

With `HERDR_AUTO_TITLE_NAME_SESSIONS=true` the session is given the tab's name.
The rule is in `internal/app/sessions.go`, which session a pane holds and how it
is renamed in `internal/reads/session.go`, and what is written in
`internal/claude/rename.go`.

## Which names are written

Only the name of a tab the user has claimed
([manual rename protection](./manual-rename-protection.md)), so Auto Title's own
titles never reach a session. What a claim gets wrong this inherits: a label
`HERDR_AUTO_TITLE_SESSION_ONLY` claims at startup counts as the user's here too.

The name goes through `resolver.Sanitize` without a length limit. `tab.rename`
stores a newline or an escape sequence as it is given, and another program is
about to print this one.

A tab is skipped unless exactly one of its panes runs an agent: with two, the
name says nothing about which it was meant for. A pane on a connected machine is
skipped because its transcript is on that machine.

## When a name is written

Each poll compares the session and the label a tab has with those it had on the
poll before:

| What changed | The session has no name | The session has a name |
|---|---|---|
| The label, by hand | written | written |
| The session: started, resumed or after `/clear` | written | left alone |
| Neither | left alone | left alone |

**The last thing the user named wins.** A tab renamed while the session is in it
is newer than any name the session had. A session that arrives already named was
named by the user somewhere else, and resuming it in a tab called `scratch` must
not cost it that name. A `/rename` in the agent changes neither side, so it stays
until the tab is renamed again.

"Has a name" means `custom-title`, which the user gives at launch or with
`/rename`. The `ai-title` Claude Code generates does not count. A transcript first
seen past `transcript.MaxScan` (2 MiB) is read from its tail, so a name counts
only if it is repeated there. Claude Code repeats it, but not within a long turn:
Auto Title restarted during one that wrote more than that takes the session for
unnamed.

**Nothing is persisted.** After a restart every session looks newly arrived. One
that was given the tab's name has a name by then, as does one the user renamed
since, so both are left alone and only a session still without a name is written
to.

A session whose transcript is not found is asked about again on the next poll.
Claude Code creates the file at the first prompt and a search that missed is
repeated after `transcript.LocateRetry`, so a new session can wait that long for
its name. A write that fails is logged and not repeated, which
would log the same error twice a second.

**A renamed tab waits before its name is written**, until the first poll
`desktop.SessionRefresh` (5 s) or more after its last rename, and the session it
holds by then takes the name. After `/clear` a poll can go on seeing the session
the user just left: the desktop client reuses a read for that long, and in TUI the
session moves only once Claude Code's hook has reported it. Written at once, the
name would stay on the old conversation. A session that arrives in a tab named
earlier waits for nothing, since a session that has just moved is not a stale one.

**The wait alone does not outlast a reused read**, because a read made during it
is reused past its end. So once it is over the desktop client reads the session
again (`herdr.SessionRereader`), and no session loses its name before that read
agrees with the snapshot. A read that fails or disagrees leaves the decision to
the next poll, and the session found there takes the name. Ten seconds after the
rename no read made during the wait is left, so a session found only then is one
that arrived later, and keeps its name. The same holds when polls stop for that
long, as when snapshots fail: a session the user cleared into meanwhile then
keeps the name it was created under, since nothing tells it from a resumed one.

Once the read agrees, the name belongs to that session. It takes it when its
transcript is found, even if the tab has just moved on. Otherwise the session
just left is named only if the write comes as the user runs `/clear`: before the
agent has moved on, or in TUI before the hook has reported it.

**What is still to be written is kept for each tab**: nothing, a name for a
session that has none, or a name that replaces the one it has. It stays until the
transcript is found, so a tab renamed between `/clear` and the first prompt still
replaces the name the new session was created under.

**A replacement is for one session**: the one the tab holds as the wait ends, or
the last one a poll saw in it if the agent has quit or a second one has joined by
then. It is kept while that session is away and written once it is back, unless
another has been in the tab since. Any other session that arrives after the wait
is one the user brought in, and keeps its name. So does one resumed in a tab in
which no session had been seen when it was renamed. A `/clear` made while two
agents share the tab can go unseen, and the new session then keeps the name it was
created under.

The wait has a price, paid only by what happens within it:

- The session the tab leaves for another, by `/clear` or `/resume`, keeps its old
  name. So does one whose tab is closed or whose Auto Title is restarted.
- A named session resumed there is given the tab's name in place of its own:
  nothing tells it from the session `/clear` creates.
- A `/rename` is replaced by the tab's name.

## How a name is written

Two lines are appended to the transcript in one write, the ones `/rename` writes:

```json
{"type":"custom-title","customTitle":"billing migration","sessionId":"..."}
{"type":"agent-name","agentName":"billing migration","sessionId":"..."}
```

The file is opened for appending and never created, so a transcript that is gone
stays gone. One whose last line is unfinished is left for a later poll: Claude
Code may still be writing that line, and anything appended would end up inside it.

**Typing `/rename` into the prompt was ruled out.** A message the user has half
written there is submitted along with it.

## What Claude Code undoes

Measured on Claude Code 2.1.353, writing to a session while it runs: the name
showed in `claude --resume` every time, through further turns, after exit, and
when it was written in the middle of an answer. A running session is therefore
named while it runs rather than when it ends.

Claude Code goes on holding the name it knew in memory, though. For a session
that had a name of its own this leaves two traces of the old one:

- on exit it appends the old `agent-name` again, so the prompt border shows the
  old name once the session is resumed. The resume list goes by `custom-title`
  and is right, and Auto Title reads nothing else, so no tab title is affected.
- after `/clear` the new session is created under the old name. It arrives
  already named, so it is left alone.

A session that never had a name shows neither.

## Adding an agent

An agent is named through two methods, `Name` and `Rename` (`namer` in
`internal/reads/session.go`), and an entry in `Reader.namers`. `Name` reports the
name the user gave the session, never a generated one, and false while the
session has not been found. It is asked through `Poll.SessionName`, which fills
the pane first. `Rename` reports false without an error when the session cannot
take the name yet, and is then asked again on the next poll.
