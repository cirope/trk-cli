# trk CLI: what we want

This document is the brief for building `trk`, a command-line client for
[trk](../trk) (Hullop's support board, `trk.hullop.com`). It describes the
product, the server contract it depends on, and how it must be built. It
contains no code: the implementation starts from here.

Read it together with `../trk/AGENTS.md`, which is the source of truth for
how trk itself works. Where the two disagree about trk's behaviour, trk's
code wins and this document is wrong.

## 1. Why

trk has a built-in agent: a card moved to "In progress" on a board with a
repository is picked up by an agent that answers it or opens a pull
request. That covers simple cards.

For anything more complex, people want to work the card **with their own
agent in their own environment**: Claude Code, another coding agent, or
just their editor. Today that means clicking "Download" on the card,
unzipping it, turning the agent off by hand, moving the card, and
remembering the branch name so the pull request finds its way back.

The CLI makes that one command, from the terminal the agent already runs
in, and gives the agent a clean, scriptable way to read the card.

### Who uses it

1. **A developer at a terminal**, who wants `trk` to feel like `gh`:
   obvious commands, good help, fast.
2. **A coding agent** running in that terminal, which needs stable,
   machine-readable output, clear exit codes, and files on disk it can
   open.

Both matter equally. Every command must work well for both.

### What "awesome" means here

- From nothing to a card on disk in under a minute: install, `trk login`,
  `trk card pull <id>`.
- No secret is ever typed or pasted.
- Nothing surprising: no command changes the board unless its name says
  so, and each says what it did.
- An agent can use it with no documentation beyond `trk --help`.

## 2. Scope

### In the first version

- Sign in and out, by approving in the browser.
- List my cards; show one; download one with its files.
- **Take** a card: one command that sets it up for outside work.

### Next (designed for, not built first)

- Reply on a card's conversation, with files.
- Move a card; link a pull request by URL.
- List boards.

### Not this tool

- No replacement for the web app: no board management, no members, no
  settings.
- No personal access tokens typed by hand in v1 (see 6.4).
- No offline mode or local cache of cards.
- It does not run agents. It hands cards to whatever agent the person
  uses.

## 3. How trk works (what the CLI must respect)

A summary of the parts of trk the CLI touches. Details are in
`../trk/AGENTS.md`.

- **Organizations.** Every board belongs to one organization. A person can
  belong to several. Everything the CLI does happens inside one
  organization, the one the session was approved for.
- **Boards and columns.** A board has columns; up to four have a role:
  `todo`, `doing`, `review`, `done`. Moving a card into `doing` starts
  trk's agent (when the board has a repository and the card's agent
  switch is on). Moving into `done` closes the card and merges its pull
  request.
- **Subprojects.** A board can be part of another (`parent`). The CLI
  shows the chain where it helps ("Producto › Implementación Acme").
- **Board status.** `active`, `on_hold`, `completed`. A label only.
- **Cards.** A card has a title, description, `type` (question, feature,
  bug, security), `priority` (low, normal, high, urgent), a due date,
  owners, tags, customers, time entries, files, and a conversation with
  the agent. `state` is `open`, `review` ("ready for a person") or
  `waiting` ("the agent asked something").
- **The agent switch.** `cards.agent` (on by default). Off means trk's
  agent never starts on that card. This is what a person turns off when
  they take a card elsewhere.
- **The way back.** On a board with a repository, a pull request opened
  from the branch `trk/card-<card id>` attaches to its card by itself:
  the card goes to review and shows the pull request, and moving the card
  to `done` merges it. This is the single most important convention for
  the CLI to carry.
- **Customer notes.** What the team wrote about a card's customers is
  context for whoever works the card. The card's Markdown includes it,
  and it must never end up in a repository, commit or pull request.
- **Ids.** Every id is a 12-character string (`BaHtsbhzVDa9`), never an
  integer. A card's address is `/boards/<board id>/cards/<card id>`.
- **Nothing is loaded whole.** trk pages every list (30 at a time). The
  API and the CLI do the same.

## 4. Commands

Names follow `gh`: `trk <noun> <verb>`, with the most common action on a
noun as its default. All commands accept the global flags in 4.7.

### 4.1 `trk login`

Signs this machine in. See section 6 for the flow.

```
$ trk login
Open this page to approve:
  https://trk.hullop.com/cli/approve?code=WDJB-MJHT

Waiting for approval... done.
Signed in as Franco Catena (Hullop).
```

- Opens the browser when it can; always prints the URL too (an agent's
  terminal, SSH, a container).
- `--host <url>` for another install (default `https://trk.hullop.com`,
  or `TRK_HOST`).
- `--no-browser` never tries to open one.
- `--read-only` asks for a session that can only read. The person can also
  choose that in the browser, so the CLI goes by what `/me` says, and says
  "read only". A server that gives a session that can make changes anyway
  (older than this) gets it revoked: nothing is kept, exit 5.
- Signing in again replaces the session for that host.
- With several organizations, the person picks one **in the browser**,
  while approving. The CLI never asks.

### 4.2 `trk logout`, `trk whoami`

- `trk logout` revokes the token on the server, then forgets it locally.
  It succeeds even when the server cannot be reached (it says so). A
  401 means the token no longer works, so it counts as revoked (see 6.3).
- `trk whoami` prints the person, the organization, the host, and when
  the session expires, and says when it only reads. Exit code 4 when not
  signed in (see 4.8).

### 4.3 `trk cards` (alias of `trk card list`)

My open cards, across every board, grouped the way "My cards" is in the
web app: overdue, this week, later, no date.

```
$ trk cards
OVERDUE
  BaHtsbhzVDa9  CSV export loses accents          Soporte · In progress   due Nov 10  urgent
THIS WEEK
  Xk29LmQp77aB  Rework the importer               Producto › Acme · To do due Nov 15
NO DATE
  ...
```

- `--board <id|name>` only that board's cards, not only mine.
- `--all` on a board, includes closed ones.
- `--state open|review|waiting`, `--type`, `--priority`: filters, as the
  board's filter bar.
- `--limit <n>` (default 30) and `--page-token <token>`; with more to
  show, the last line says how to get them.

### 4.4 `trk card show <card>`

The card as a person reads it: title, where it is, its fields, the
description, the conversation, the files, and the pull request with its
checks when there is one.

- `<card>` is an id, or the card's URL as copied from the browser.
- `--web` opens it in the browser instead.
- `--markdown` prints exactly the Markdown the server builds (the same
  document as the web app's Download), to pipe into an agent:
  `trk card show <id> --markdown | claude -p "..."`.

### 4.5 `trk card pull <card>`

Downloads the card to disk, for an agent to read as files.

```
$ trk card pull BaHtsbhzVDa9
Wrote .trk/cards/BaHtsbhzVDa9/card.md
Wrote .trk/cards/BaHtsbhzVDa9/attachments/trace.log (35 B)
```

- Default directory: `.trk/cards/<card id>/` under the current directory.
  `--dir <path>` for another.
- `card.md` is the server's Markdown; files go under `attachments/`, and
  `card.md` links to them by relative path.
- Inside a git repository, it adds `/.trk/` to `.git/info/exclude` (not
  `.gitignore`, which would be committed), exactly as trk's own agent
  does, and says so once. Card content and customer notes must not be
  committed by accident.
- Pulling again updates the directory: new and changed files are written,
  files removed from the card are deleted. It never touches anything
  outside its directory.
- `--no-files` writes only `card.md`.
- File names come from the server and are **untrusted**: a name may not
  escape `attachments/` (see 8.4).

### 4.6 `trk card take <card>`

Sets a card up for work outside trk. One command, four effects, each
reported:

1. Makes me an owner of the card (if I am not).
2. Turns the agent off for the card.
3. Moves the card to the board's In progress column (if it is not
   there or further along).
4. Pulls the card (as 4.5).

Then it prints the branch to use:

```
$ trk card take BaHtsbhzVDa9
You own it now.
Agent: off for this card.
Moved to In progress.
Wrote .trk/cards/BaHtsbhzVDa9/card.md

Work on this branch, and the pull request finds its card:
  git switch -c trk/card-BaHtsbhzVDa9
```

- `--branch` creates and switches to the branch itself, when the current
  directory is a clean checkout of the board's repository. It refuses,
  explaining why, on a dirty tree, another repository, or an existing
  branch of that name (which it offers to switch to).
- On a board without a repository there is no branch: steps 1 to 4 still
  happen and the branch hint is left out.
- **Order matters**: the agent is turned off *before* the card is moved,
  so the move never starts trk's agent.
- If a step fails, the ones already done stay done and are reported; the
  command exits non-zero and says what is left. It is safe to run again:
  every step is a no-op when already true.
- `--no-pull` skips step 4.

### 4.6.1 `trk guide`

Prints the server's guide for agents (`/agents.md`), untouched, in English
as the rest of the CLI. Public: it works without signing in and never sends
the token. `--json` gives `url` and `markdown`.

### 4.7 Global flags and environment

| Flag | Environment | Meaning |
|---|---|---|
| `--json` | | Machine-readable output (4.9) |
| `--host <url>` | `TRK_HOST` | Which install |
| `--no-color` | `NO_COLOR` | No ANSI colours |
| `--quiet`, `-q` | | Only errors and the essential result |
| `--verbose`, `-v` | `TRK_DEBUG=1` | Requests and timings on stderr; never tokens |
| `--version` | | Version, commit, build date |
| `--help`, `-h` | | Help for any command |

`TRK_TOKEN` is read when set, and takes precedence over the stored
session. It exists for tests and for a future CI story; v1 documents it
without offering a way to create such a token (see 6.4).

### 4.8 Exit codes

Stable, documented, and tested. An agent branches on these.

| Code | Meaning |
|---|---|
| 0 | Done |
| 1 | Something failed (network, server error, unexpected) |
| 2 | Wrong usage (unknown flag, missing argument) |
| 3 | Not found, or not yours (the server answers the same for both) |
| 4 | Not signed in, or the session expired or was revoked |
| 5 | Refused: the request was understood and is not allowed |

### 4.9 Output rules

- **Human output goes to stdout, diagnostics and progress to stderr.** A
  command's result can always be piped.
- **`--json`** prints one JSON document to stdout and nothing else there.
  Its shape is part of the public contract: fields are added, never
  renamed or removed, within a major version. Errors under `--json` are a
  JSON object on stderr with `code` and `message`.
- No colour, no spinners and no wrapping tricks when stdout is not a
  terminal. `NO_COLOR` is respected.
- Dates are shown in the machine's time zone for people and as RFC 3339
  UTC in JSON.
- Times ("2 hours ago") are for people only; JSON has timestamps.
- Language: **English** in v1. Card content is shown as written, whatever
  its language. (trk's web app is Spanish-first; a CLI for developers and
  agents is conventionally English. See 10.)

### 4.10 Later commands (reserve the names)

- `trk card say <card> [message]`: reply on the conversation. Reads the
  message from an argument, `--file`, or stdin. `--attach <path>`
  (repeatable) sends files with it. Note that on a card with the agent
  on, a reply starts an agent turn: the command says so before sending.
- `trk card move <card> <column>`: by column name or role.
- `trk card link <card> <pull request url>`: for work done on another
  branch.
- `trk boards`: boards with their subprojects and status.
- `trk completion <shell>`: shell completions (ship in v1 if the command
  framework gives it for free).

## 5. Using it with an agent

The README must show this, since it is the reason the tool exists:

```
trk card take BaHtsbhzVDa9 --branch
claude "Read .trk/cards/BaHtsbhzVDa9/card.md and its attachments, then do what the card asks."
git push -u origin HEAD && gh pr create --fill
```

The pull request, opened from `trk/card-BaHtsbhzVDa9`, attaches to the
card by itself.

`card.md` already ends with a "Bringing it back" section that names the
branch. The CLI adds nothing to the Markdown: one source of truth, the
server.

## 6. Signing in

### 6.1 The flow

OAuth 2.0 Device Authorization Grant ([RFC 8628]), because it needs no
local web server, works over SSH and inside containers, and never puts a
secret in the clipboard.

1. The CLI asks the server for a device code.
2. The server answers with a `device_code` (secret, for the CLI), a short
   `user_code` (shown to the person), a `verification_uri`, a
   `verification_uri_complete`, an `interval` and an `expires_in`.
3. The CLI shows `verification_uri_complete` and opens it in the browser.
4. The person, already signed in to trk in that browser (passkey or
   single sign-on), sees who is asking ("trk CLI on franco-mbp"), checks
   the code matches, picks the organization if they have several, and
   approves.
5. Meanwhile the CLI polls for the token at `interval`, honouring
   `slow_down`, until approved, denied or expired.
6. The CLI stores the token and prints who it is signed in as.

[RFC 8628]: https://www.rfc-editor.org/rfc/rfc8628

### 6.2 The token

- Opaque, random, at least 256 bits, shown to nobody. The server stores
  only a hash.
- Belongs to one person **in one organization**. It can do what that
  person can do there, through the same context functions as the web app,
  and nothing else.
- Stops working the moment the person leaves the organization or the
  token is revoked.
- Expires. Proposed: 90 days, extended on use, with a hard limit of one
  year. (Decision for trk's owner: see 10.)
- Listed in the person's account settings in trk ("Sessions on other
  devices": name, created, last used), each with a "Revoke" button.

### 6.3 Single sign-on

trk's rule is that an identity provider vouches for its own organization
only. A CLI token is approved inside a browser session that already
passed that organization's gate, and is scoped to that organization, so
it respects the rule. Two consequences the server must enforce:

- The approval page is an organization page: behind the same gate as
  boards.
- When an organization turns single sign-on on, or a membership loses the
  access the token was approved under, tokens approved before that are no
  longer valid.

A token approved through single sign-on answers 401 while the person's
last sign-in through it, from any browser, is more than 14 days old, and
works again once they sign in on the web. So a 401 does not mean the token
is dead: the CLI keeps it, and suggests signing in on the web as well as
`trk login`. Signing out is the exception: the server revokes the token
whether or not single sign-on has lapsed.

### 6.4 Why no pasted tokens in v1

Franco chose browser approval. A token created in settings and pasted
into a terminal is simpler to build, but the secret passes through the
clipboard and shell history. `TRK_TOKEN` is honoured so that CI can be
added later without changing the CLI.

### 6.5 Where the token lives

- The operating system's keychain (macOS Keychain, Windows Credential
  Manager, Secret Service on Linux), one entry per host.
- When there is no keychain (a container, a headless server): a file in
  the user's config directory with mode `0600`, and a one-line note on
  stderr the first time saying where it is.
- Never in the repository, never in an environment file the CLI writes,
  never in logs or `--verbose` output, never in an error message.
- Non-secret settings (default host) live in
  `<user config dir>/trk/config.toml` (or JSON; pick one, document it).
  Use the platform's config directory (`os.UserConfigDir`), not a
  dotfile in `$HOME`.

## 7. The server contract

**None of this exists in trk yet.** It is the other half of the work and
is built in `../trk`, following that repository's rules (contexts take
the organization from the scope; another organization's id reads as one
that does not exist; everything broadcast; everything audited; nothing
loaded whole). This section is the contract between the two.

### 7.1 General

- Base path `/api/v1`. JSON in and out, UTF-8.
- `Authorization: Bearer <token>` on everything except the device flow's
  first two calls.
- `User-Agent: trk-cli/<version> (<os>; <arch>)`. The server may refuse
  versions it no longer supports with `426` and a message saying to
  update; the CLI shows that message.
- Errors: a consistent body, `{"error": {"code": "...", "message":
  "..."}}`, with these statuses: `400` bad request, `401` no or bad
  token, `403` understood and refused, `404` missing **or another
  organization's** (indistinguishable, as in the web app), `409`
  conflict, `422` validation (with `fields`), `429` slow down (with
  `Retry-After`), `5xx` server trouble.
- With a read-only token, everything but a GET is `403 read_only`, with a
  message to show as it comes. Signing out (`DELETE /api/v1/session`) is
  the exception.
- Lists are paged: `?limit=` (default 30, at most 100) and
  `?page_token=`; the answer has `items` and, when there is more,
  `next_page_token`. Counts come separately when the CLI needs them.
- Timestamps are RFC 3339 UTC. Dates are `YYYY-MM-DD`.
- The API never returns a field the web app would not show that person.

### 7.2 Endpoints for v1

| Method and path | Purpose |
|---|---|
| `POST /api/v1/device/code` | Start signing in. Body: `client_name` (e.g. the hostname) and, optionally, `access`: `read` or `full` (the default), the most the person can approve; with `full` they choose. Anything else is `400 {"error": "invalid_request"}`. |
| `POST /api/v1/device/token` | Poll. Body: `device_code`. Answers the token, or `authorization_pending`, `slow_down`, `access_denied`, `expired_token`. |
| `GET /cli/approve` | The browser page (a LiveView), not part of the API. |
| `DELETE /api/v1/session` | Revoke this token. |
| `GET /api/v1/me` | Person, organization, token expiry and `session.access` (`full` or `read`). |
| `GET /agents.md` | The guide for agents, public Markdown, outside `/api/v1`. `?lang=` (`en`, `es`) picks the language. |
| `GET /api/v1/boards` | The organization's boards, a page at a time (`limit`, `page_token`): those part of no other first, in the team's order. Each: `id`, `name`, `status`, `repository`, `language`, `parent` (`{id, name}` or null), `columns` (`id`, `name`, `role`, in order), `details` (its own `{name, value}` items for the agent), `areas` (its own `{name, covers, people}`: who is in charge of what, `people` as ids), `url`, `agent_minutes` and `agent_max_minutes` (its own minutes for a turn of Trk's agent, and the most a turn can grow to; null inherits), `agent_time` (`{minutes, max_minutes}` in effect, inherited up the parent chain; 15 and 45 by default). |
| `POST /api/v1/boards` | Create a board. Body: `name` (required); `parent` (a board's id or name: makes it a subproject), `repo` (`owner/name`, one board per repository), `language` (`en` or `es`, the code and pull request language), `status` (`active`, `on_hold`, `completed`), `details` (`[{name, value}]`), `areas` (`[{name, covers, people}]`, each person `me`, an email or an id of a member), `agent_minutes` and `agent_max_minutes` (integers 5 to 120). It gets the usual columns (To do, In progress, Review, Done). `201` with the board as in the list. `422 validation_failed` with `fields`, `404` for an unknown parent, `409 ambiguous_board` for a parent name two boards share. |
| `PATCH /api/v1/boards/:board` | Change a board, by id or name. Only the fields sent change: `name`, `parent` (id or name; `""` takes it out of its parent), `repo`, `language`, `status`, `details` and `areas` (each the whole new list: read the board first to change one item), `agent_minutes` and `agent_max_minutes` (5 to 120; null inherits from the boards above). `200` with the board as in the list. `422` with `fields` (a pair where a turn would start with more than its most, counting what is inherited, names `agent_minutes` or `agent_max_minutes`), `404`, `409 ambiguous_board` as for creating. |
| `GET /api/v1/cards` | My open cards, with `board`, `state`, `type`, `priority`, `all`, `column` and `idle` filters. `column` is a role on any board (`todo`, `doing`, `review`, `done`) or, with `board`, a column's name (any case); `done` lists the final column's closed cards without `all`. `idle` is `<n>h`, `<n>d` or `<n>w` (1-9999): only cards with no edit, move or message since. A bad or unknown value is 400. |
| `POST /api/v1/cards` | Create a card. Body: `board` (id or name) and `title`, required; `description`, `type`, `priority`, `due_on` (`YYYY-MM-DD`), `area` (one of the board's areas, by name), `column` (a name or a role; default the board's To do). `201` with the card as `GET /cards/:id`. Creating never starts trk's agent. `422 validation_failed` with `fields` for a bad field, `400` for an unknown column, `404` an unknown board, `409 ambiguous_board` for a name two boards share. |
| `GET /api/v1/cards/:id` | One card, as JSON (below). |
| `GET /api/v1/cards/:id/markdown` | The card as Markdown (`text/markdown`), the same document as the web Download. `?files=linked` makes it link `attachments/<name>`. |
| `GET /api/v1/attachments/:id` | A file's bytes. |
| `POST /api/v1/cards/:id/take` | Owner, agent off, move to In progress: one transaction's worth of intent, reported step by step. |
| `POST /api/v1/cards/:id/move` | Move a card to another column of its board, at the end. Body: `column` (a name or a role). `200` with the card as `GET /cards/:id`. Into the final column (`done`) it closes the card and **merges its open pull request**, as dragging it does, so that needs `"close": true` in the body: without it the answer is `409 close_required`, whose message says what would happen (naming the pull request when one is open), and nothing moves. `close` is ignored for other columns. `400` for an unknown or missing column (the message names the board's columns). |
| `PATCH /api/v1/cards/:id` | Change a card. Only the fields sent change: `title`, `description`, `type`, `priority`, `due_on` (`YYYY-MM-DD`; `""` clears it), `area` (one of the board's areas, by name; `""` for none). Its column, owners and agent switch have their own endpoints (move, owners, take); other fields are ignored. `200` with the card as `GET /cards/:id`. `422 validation_failed` with `fields`, `404`. |
| `POST /api/v1/cards/:id/pull` | Tie a pull request of the board's repository to the card, for work done on a branch other than `trk/card-<id>` (that one attaches by itself). Body: `url`. Checked with GitHub. `200` with the card as `GET /cards/:id` (its `pull_request` set, `opened_by: "outside"`). `409 no_repository`, `422 not_this_repository`, `422 pull_not_found`, `409 agent_working`. |
| `POST /api/v1/cards/:id/rating` | The team's verdict on Trk's agent's latest answer on the card (`trk card rate`). Body: `verdict` (`good` or `bad`), optional `note` (what was wrong) and `sent` (what was sent in the end). One rating per person per turn; rating again changes it. A bad one reaches the agent on its next turn on the card. `200` with `{rating: {turn, verdict, note, sent}, tally: {good, bad}}`. `400` for another verdict, `409 no_answer` when the agent has not answered yet, `422 validation_failed` for a note or sent text too long. |
| `POST /api/v1/cards/:id/attachments` | Files for the card (`trk card attach`). `multipart/form-data` with one or more `files` parts, each up to 20 MB (the request up to 100 MB). Every file is checked before any is kept. `201` with `{items: [attachment]}`, each as in the card's `attachments` (with `path`). `413 too_large` (the message names the file and the limit), `422 empty_file`, `400` with no `files` part, `409 attachments_off` on an install that keeps no files. |
| `POST /api/v1/cards/:id/commits` | Links a commit to the card by hand (`trk card link <card> <commit>`), for one whose message didn't name the card. Body: `commit` — a sha (7+ hex) or `https://github.com/<repo>/commit/<sha>`, of the board's repository, on its default branch (checked with GitHub). Never closes the card. `201` with `{sha, subject, author {name, login}, url, committed_at, closes, checks, via}`. `409 no_repository`, `422 not_this_repository`, `422 commit_not_found`, `422 not_on_default_branch`, `502 github_unavailable`. |
| `GET /api/v1/cards/:id/commits` | The card's commits, newest first, a page at a time (`page_token`): `{items: [commit], next_page_token}`, each as `POST …/commits` answers. The full card carries the first page (`commits`, `commits_next_page_token`). |
| `POST /api/v1/cards/:id/owners` | Add an owner. Body: `person`: `"me"`, an email (any case) or a person's id. `200` with the card as `GET /cards/:id`; adding someone who already owns it changes nothing. `404` for someone who is not a member of the organization, `400` for no `person`. |
| `DELETE /api/v1/cards/:id/owners/:person` | Take an owner off (`me`, an email or an id); someone who does not own it changes nothing. `200` with the card. `404` for an email nobody has. |
| `POST /api/v1/cards/:id/messages` | (Also `multipart/form-data`: a `body` part plus `files` parts, sent with the message — `trk card say --attach`; the answer adds `attachments`, each with `message_id` set. A message of files alone gets the words "See the attached files.")  Post on the card's conversation as the person. Body: `body` (Markdown). `201` with `{"message": {...as in messages}, "agent_turn": bool}`; `agent_turn` true means trk's agent answers it with a new turn (a board with a repository and the card's agent on; take the card first to avoid that). Like a reply in the web app: when the agent will answer, it moves the card back to In progress; on a card the agent does not work (its agent off, or a board without a repository) it is a note and the card stays as and where it is. `mentions` (people: `me`, emails or ids of members) makes it a note to the team that calls them to the card (their inbox): no agent turn, `agent_turn` false; the message then carries `mentions` (their names). `400` for an empty body, `422 validation_failed` for someone in `mentions` who is not a member. |
| `GET /api/v1/inbox` | The person's inbox (`trk inbox`): the cards someone called them to, a page at a time (`limit`, `page_token`); `state` `waiting` (the default, in their own order), `snoozed` (by when they wake) or `done`. Each item: `card {id, title, priority, area, board {id, name}, url}`, `state`, `snoozed_until`, `tagged_at`, `seen`, `reason {why, area, by}` (`why` among `router`, `priority`, `area`, `customer`, `review`, `question`, `person`; `by` is `trk` or the teammate's name). `400` for another state. |
| `POST /api/v1/inbox/:card/done` | Done with it (`trk inbox done`), until someone calls the person to it again. `200` with the item. `404` for a card not in their inbox. |
| `POST /api/v1/inbox/:card/snooze` | Out of sight until `until` (`trk inbox snooze`): `later_today`, `tomorrow`, `next_week`, or a future ISO 8601 date or date-time; it comes back on top, unseen. `200` with the item. `400` for anything else, `404` as for done. |

`take` is one endpoint, not three calls from the CLI, so that the order
(agent off before the move) is the server's guarantee and cannot be
broken by a half-finished client. Its answer lists what changed:

```json
{
  "card": { "...": "as GET /cards/:id" },
  "steps": {
    "owner": "added",
    "agent": "turned_off",
    "moved": "to_doing"
  },
  "branch": "trk/card-BaHtsbhzVDa9"
}
```

Each step is one of a small fixed set (`added` / `already`; `turned_off`
/ `already_off`; `to_doing` / `already_there` / `no_doing_column`).
`branch` is null on a board without a repository.

### 7.3 A card, as JSON

Proposed shape. Field names are final once shipped.

```json
{
  "id": "BaHtsbhzVDa9",
  "url": "https://trk.hullop.com/boards/TyzgACHc57CG/cards/BaHtsbhzVDa9",
  "title": "CSV export loses accents",
  "description": "Rows come out as mojibake in Excel.",
  "type": "bug",
  "priority": "high",
  "state": "open",
  "due_on": "2026-11-27",
  "closed_at": null,
  "archived_at": null,
  "agent": true,
  "board": {
    "id": "TyzgACHc57CG",
    "name": "Soporte",
    "status": "active",
    "repository": "cirope/trk",
    "path": ["Producto", "Soporte"]
  },
  "column": { "id": "…", "name": "In progress", "role": "doing" },
  "owners": [{ "id": "…", "name": "Ana Ruiz" }],
  "tags": [{ "id": "…", "name": "Billing", "color": "blue" }],
  "customers": [{ "id": "…", "name": "Acme", "notes": "Has the new_export flag on." }],
  "branch": "trk/card-BaHtsbhzVDa9",
  "pull_request": {
    "url": "https://github.com/cirope/trk/pull/12",
    "number": 12,
    "state": "open",
    "checks": "passing",
    "opened_by": "outside"
  },
  "attachments": [
    {
      "id": "…",
      "filename": "trace.log",
      "content_type": "text/plain",
      "byte_size": 35,
      "message_id": null,
      "url": "https://trk.hullop.com/api/v1/attachments/…"
    }
  ],
  "messages": [
    { "id": "…", "author": "agent", "body": "…", "proposed_response": null, "detailed_response": null, "inserted_at": "2026-11-13T12:15:32Z" },
    { "id": "…", "author": "human", "author_name": "Ana Ruiz", "body": "…", "proposed_response": null, "detailed_response": null, "inserted_at": "2026-11-13T12:20:02Z" }
  ],
  "board_details": [
    { "name": "Docs", "value": "https://docs.example.com", "board": "Producto" },
    { "name": "Tests", "value": "mix precommit", "board": "Soporte" }
  ],
  "inserted_at": "2026-11-12T09:00:00Z",
  "updated_at": "2026-11-13T12:15:32Z",
  "active_at": "2026-11-13T12:15:32Z"
}
```

- `messages[].proposed_response`: on an agent message, the response the
  agent proposes for the customer (Markdown, ready to send). It can come on
  turns that changed code too. Null when it proposes nothing.
- `messages[].detailed_response`: the agent's full answer for the team
  (Markdown), when the turn changed no code and `proposed_response` is a
  short reply. Null otherwise, and on older messages, where
  `proposed_response` holds the whole answer.
- `body` is the agent's note. Without one it can repeat either answer: the
  CLI then shows the text once.
- `board_details`: the named items the team set down for the agent on the
  card's board and every board it is part of (docs, website, how the
  tests run), the outermost board's first; when two boards use a name,
  the nearest board's value wins. `board` says where each comes from. The
  Markdown has them too, under "Board details".
- `messages` and `attachments` are paged like any list when long: the
  card carries the latest page and a `next_page_token` for each.
- `pull_request` is null when the card has none. `checks` is `pending`,
  `passing`, `failing` or null.
- `customers[].notes` is included: it is why someone sees what they see.
  The CLI shows it and writes it to `card.md`, and never anywhere else.

### 7.4 What the server work includes

So the trk session can size it:

- Tables for device requests and for tokens (hashed, per person and
  organization, with name, last used, expiry). Not audited: like trk's
  session tokens, they are credentials, not records. Their effects are
  audited as the person's.
- An `:api` pipeline: no session, no CSRF, bearer token to scope. Rate
  limited (the device endpoints above all).
- The approval LiveView, behind the organization gate, and the "Sessions
  on other devices" list in account settings, both live (PubSub).
- API controllers that call the **existing** context functions with the
  token's scope. No new business rules in controllers.
- `Trk.Cards.take/2` (or wherever it belongs): the three steps, in order.
- Tests in trk for every endpoint, including: another organization's card
  is 404; a revoked or expired token is 401; a removed member's token
  stops working at once.

## 8. How it is built

The engineering rules. `AGENTS.md` in this repository repeats the ones an
implementing session must follow day to day.

### 8.1 Language and layout

- **Go**, the current stable release, set by the `go` line in `go.mod`
  and `tools/go.mod`, so every machine and CI build with at least that
  one.
- One module, one binary named `trk`.

```
cmd/trk/            main: wires things together and exits. No logic.
internal/cli/       the commands: flags, arguments, output. Thin.
internal/api/       the HTTP client: one typed method per endpoint.
internal/auth/      the device flow and token storage.
internal/render/    human and JSON output; tables, dates, colour.
internal/pull/      writing a card to disk, safely.
internal/gitx/      the few git questions asked (is this a repo? clean?).
```

- Everything under `internal/`: there is no public Go API to keep stable,
  only the command line and its JSON.
- Commands take their dependencies (the API client, stdout, stderr, the
  clock, the file system root) as values. No package-level state, no
  `init()` doing work, no `os.Exit` outside `main`.

### 8.2 Dependencies

**The standard library first.** A dependency is added only when it does
something the standard library does not, is widely used and maintained,
and is written down here with its reason. Starting list:

| Dependency | Why |
|---|---|
| `github.com/spf13/cobra` | Commands, help and shell completions, as `gh` and `kubectl` do. Hand-rolling these well is a project of its own. |
| `github.com/zalando/go-keyring` | The operating system's keychain on macOS, Windows and Linux behind one small API. |
| `golang.org/x/term` | Is this a terminal, and how wide. |
| `github.com/google/go-cmp` (tests) | Readable diffs of structs in failing tests. |
| `github.com/rogpeppe/go-internal` (tests) | `testscript`: end-to-end tests of the real binary as readable scripts. |

Explicitly **not** needed: an HTTP client library (`net/http`), a JSON
library (`encoding/json`), a logging library (`log/slog`), a
configuration framework, a colour library (a dozen lines), an assertion
library, a mocking framework (`net/http/httptest` and small interfaces).

- Development tools (linters, release tooling) are pinned in
  `tools/go.mod` with the `tool` directive and run with
  `go tool -modfile=tools/go.mod <tool>`, not installed by hand at
  whatever version someone has.
- `go mod tidy` leaves no diff. `go.sum` is committed. No `replace`
  directives. No vendoring.

### 8.3 Code

- `context.Context` is the first argument of anything that does I/O, and
  comes from `main` wired to Ctrl-C (`signal.NotifyContext`): every
  request and every poll stops promptly when the person gives up.
- Every HTTP request has a timeout. The client retries idempotent
  requests on connection errors and `502/503/504` with backoff and
  jitter, a small number of times, and never retries a write that is not
  idempotent. It honours `Retry-After`.
- Errors are wrapped with what was being done (`fmt.Errorf("pulling card
  %s: %w", id, err)`) and inspected with `errors.Is` / `errors.As`. The
  API client returns a typed error carrying the status and the server's
  code, which `internal/cli` turns into the exit code and one clear
  sentence. No stack traces for the user, no "error: error: ...".
- Logging is `log/slog` to stderr, off unless `--verbose`. Tokens are a
  type whose `String` and `LogValue` print `[redacted]`, so they cannot
  be logged by accident.
- The API's JSON is decoded into structs that tolerate unknown fields:
  the server adding a field must never break an old CLI.
- `gofmt` and `go vet` clean. Exported things inside `internal/` still
  get a comment that says what they are for.

### 8.4 Writing files safely

A card's file names come from other people.

- Everything `trk card pull` writes goes through a directory handle
  rooted at the card's directory (`os.Root`), so no name, however
  crafted (`../../.ssh/authorized_keys`, an absolute path, a symlink
  planted by an earlier pull), can write outside it.
- Names are also cleaned for the platform (path separators, reserved
  Windows names, control characters) and two files of one name are told
  apart the way the server's zip does (`2-trace.log`).
- Downloads are written to a temporary file in the same directory and
  renamed into place, so an interrupted pull never leaves half a file
  looking whole. Sizes are checked against what the API said.
- Nothing is ever executed, and no file gets an executable bit.

### 8.5 Tests

Tests are written first. The suite is fast, hermetic and runs with no
network.

- **Unit tests**, table-driven, beside the code. Standard `testing`
  only; `go-cmp` for diffs.
- **The API client** against `httptest.Server`, asserting the exact
  requests (method, path, headers, body) and every error path: each
  status in 7.1, a slow server (timeout), a dropped connection (retry),
  malformed JSON.
- **The device flow** with a fake clock, so `authorization_pending`,
  `slow_down`, expiry and cancellation are tested in milliseconds
  (`testing/synctest`). No real sleeping in tests.
- **End-to-end** with `testscript`: the built binary run against a fake
  trk server, asserting stdout, stderr, exit codes and the files left on
  disk, one script per scenario. These are the tests that keep the
  command line itself honest.
- **Golden files** for human output and for `--json`, updated
  deliberately with a flag, reviewed like code.
- **Hostile input** has tests of its own: file names that try to escape
  (8.4), a server that sends enormous or endless bodies, a token in an
  error message, a card id that is a path.
- `go test -race ./...` always. A fuzz test for the file-name cleaner and
  for parsing a card id or URL.
- Temporary directories and state come from `t.TempDir()` and
  `t.Setenv()`; config and keychain are behind interfaces with an
  in-memory implementation for tests. Tests never read the developer's
  real config or keychain.

### 8.6 The contract with the server

The CLI and the server live in two repositories and must not drift.

- The fake server used by the CLI's tests is built from **recorded
  fixtures** of the real API's answers, one file per endpoint and case,
  kept in this repository.
- trk has a test that renders the same fixtures from its real
  controllers and fails when they differ. Whichever side changes the
  contract has to change the fixtures, and the other side's tests then
  say so.
- An opt-in test (`go test -tags live`, never in the default run) drives
  the real binary against a trk running locally with seeded data.

### 8.7 Quality gates

One command, `make check` (or a `Makefile`-free equivalent documented in
the README), runs what CI runs, in this order, and all must pass:

1. `gofmt -l` reports nothing; `go mod tidy` leaves no diff.
2. `go vet ./...`
3. `staticcheck ./...`
4. `golangci-lint run` with a committed configuration.
5. `go test -race ./...`
6. `govulncheck ./...`
7. `go build ./...` for macOS, Linux and Windows, amd64 and arm64.

CI runs the same on every push and pull request, on Linux, macOS and
Windows.

### 8.8 Releases

- Versions are semantic. The version, commit and build date are stamped
  into the binary at build time and shown by `trk --version`.
- Built with GoReleaser from a tag: binaries for macOS, Linux and
  Windows (amd64 and arm64), archives, checksums, and a signed
  provenance attestation.
- Installed with Homebrew (`brew install hullop/tap/trk`), with
  `go install`, or by downloading a release. The README gives all three,
  Homebrew first.
- A changelog, written for the people who use the tool.
- `trk` tells the person, at most once a day and never under `--json` or
  in a pipe, when a newer version exists. It never updates itself.

### 8.9 Cross-platform

- macOS and Linux are first class. Windows must build and pass its
  tests; nothing may assume a POSIX shell, `/` as the separator, or
  `HOME`.
- Opening the browser: `open` on macOS, `xdg-open` on Linux,
  `rundll32 url.dll,FileProtocolHandler` on Windows; failure is not an
  error, the URL was printed.

## 9. Definition of done for v1

- [ ] `trk login`, `logout`, `whoami`, `cards`, `card show`,
      `card pull`, `card take` work against a real trk, on macOS and
      Linux.
- [ ] Every command has `--help` with at least one example, and `--json`
      output covered by a golden file.
- [ ] Exit codes as in 4.8, tested.
- [ ] No token appears in any output, log or error, tested.
- [ ] A hostile file name cannot write outside the card's directory,
      tested.
- [ ] `make check` passes, and CI runs it on three operating systems.
- [ ] A tagged release produces installable binaries, and
      `brew install` works.
- [ ] The README's "with an agent" walkthrough (section 5) was done for
      real, end to end, with a real card and a real pull request that
      attached to it.

## 10. Open decisions

Each has a recommendation; none blocks starting on the CLI's skeleton,
the API client or the tests. They are Franco's to make.

1. **Token lifetime.** Recommended: 90 days, extended on use, one year
   at most.
2. **Language.** Recommended: English only in v1. trk's web app is
   Spanish-first; say so if the CLI should be too.
3. **Where pulled cards go.** Recommended: `.trk/cards/<id>/` in the
   current directory. The alternative is a per-user cache directory,
   which keeps repositories cleaner but hides the files from the agent's
   working tree.
4. **`trk card take` when trk's agent is mid-turn on the card.**
   Recommended: refuse with exit code 5 and say to stop the agent in the
   web app first, since stopping it loses its work in progress. The
   alternative is a `--stop-agent` flag.
5. **Who may use the API.** Recommended: every member, with exactly
   their web permissions. The alternative is an organization setting an
   admin turns on.
6. **Repository and distribution.** Where this repository lives
   (`cirope/trk-cli`?), whether it is public, and whether a Homebrew tap
   is wanted for v1 or `go install` is enough to begin.
