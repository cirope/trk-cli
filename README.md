# Trk CLI

Take a [Trk](https://trk.hullop.com) card to your terminal, work it with
your own coding agent, and let the pull request find its way back to the
card.

```sh
trk login
trk card take BaHtsbhzVDa9 --branch
claude "Read .trk/cards/BaHtsbhzVDa9/card.md and its attachments, then do what the card asks."
git push -u origin HEAD && gh pr create --fill
```

The pull request, opened from `trk/card-BaHtsbhzVDa9`, attaches to its card
by itself: the card moves to review and shows the pull request, and moving
the card to done merges it.

## Install

On Linux or macOS, the quickest way:

```sh
curl -fsSL https://packages.hullop.com/trk/install.sh | sh
```

On Debian, Ubuntu, Fedora, RHEL, CentOS Stream and openSUSE it adds
Hullop's package repository, so your usual system upgrade brings each new
release. On macOS it uses Homebrew when you have it. Elsewhere it installs
the release binary, checked against the release's checksums.

Every release has binaries for macOS, Linux and Windows on amd64 and
arm64. The commands below are for amd64 (Intel/AMD); on ARM, write
`arm64` instead.

### macOS

```sh
brew install cirope/tap/trk
```

### Linux, by hand

On Debian, Ubuntu and derivatives, add Hullop's apt repository once, and
`sudo apt upgrade` brings each new release:

```sh
curl -fsSL https://packages.hullop.com/hullop.gpg | sudo tee /usr/share/keyrings/hullop.gpg >/dev/null
echo "deb [signed-by=/usr/share/keyrings/hullop.gpg] https://packages.hullop.com/apt stable main" | sudo tee /etc/apt/sources.list.d/hullop.list
sudo apt update && sudo apt install trk
```

On Fedora, RHEL and CentOS Stream, add the dnf repository, and
`sudo dnf upgrade` brings each new release:

```sh
sudo curl -fsSLo /etc/yum.repos.d/hullop.repo https://packages.hullop.com/rpm/hullop.repo
sudo dnf install trk
```

On openSUSE: `sudo zypper addrepo https://packages.hullop.com/rpm/hullop.repo`
and `sudo zypper install trk`. Packages and repositories are signed; see
[cirope/packages](https://github.com/cirope/packages).

Elsewhere, with Homebrew as on macOS (`brew install cirope/tap/trk`), or
by hand:

```sh
# Alpine
curl -fLO https://github.com/cirope/trk-cli/releases/latest/download/trk_linux_amd64.apk
sudo apk add --allow-untrusted trk_linux_amd64.apk

# Any distribution (Arch, NixOS, a container...): the plain binary
curl -fL https://github.com/cirope/trk-cli/releases/latest/download/trk_linux_amd64.tar.gz | tar -xz trk
sudo install trk /usr/local/bin/
```

Packages install `trk` to `/usr/bin`.

### Windows

Download `trk_windows_amd64.zip` from the
[latest release](https://github.com/cirope/trk-cli/releases/latest), unzip
it, and put `trk.exe` somewhere on your `PATH`.

### With Go

```sh
go install github.com/cirope/trk-cli/cmd/trk@latest
```

### Checking a download

Each release has a `checksums.txt` and a signed provenance attestation:

```sh
sha256sum --ignore-missing -c checksums.txt
gh attestation verify trk_linux_amd64.tar.gz --repo cirope/trk-cli
```

### Afterwards

Shell completions: `trk completion bash|zsh|fish|powershell --help`.

`trk` tells you, at most once a day, when a newer version exists, and how
to update for the way you installed it. It says so on stderr, only when
stderr is a terminal, never under `--json` or `--quiet`;
When a command fails in a way a newer version may fix (an unknown flag,
command or value, or a request the server calls bad), it says so too, in
pipes and `--json` as well. `trk version --check` asks right away, for
scripts and agents. `TRK_NO_UPDATE_NOTIFIER=1` turns the notice and the
hint off. It never updates itself.

## Sign in

```sh
trk login
```

`trk` shows a link and opens it in your browser. Check the code matches,
pick the organization, and approve. No password or token is ever typed or
pasted, so it works the same over SSH and inside containers
(`--no-browser` skips opening the browser).

The session is kept in your system's keychain (macOS Keychain, Windows
Credential Manager, Secret Service on Linux), or in a private file in your
config directory when there is no keychain. `trk whoami` shows who you
are; `trk logout` revokes the session.

```sh
trk login --read-only
```

A read-only session can see everything you can and never change anything,
which makes it safer to hand to an agent: Trk refuses every change, with
exit code 5. You can also choose "Read only" in the browser after a plain
`trk login`. `trk whoami` says when the session only reads; to change that,
sign in again.

## Commands

| Command | What it does |
|---|---|
| `trk cards` | Your open cards across every board: overdue, this week, later, no date. |
| `trk card show <card>` | A card as you'd read it in Trk. `--markdown` prints the same document as the web app's Download. `--web` opens it in the browser. |
| `trk card new --board <board> <title>` | Creates a card (never starts Trk's agent) and prints its id and URL. `--description-file -` reads stdin; `--take` takes it right away. |
| `trk card move <card> <column>` | Moves a card, by column name or role. Into done it closes the card and **merges its pull request**: trk asks first, or needs `--yes`. `trk card done <card>` is the same as moving to done. |
| `trk card say <card> "text"` | Posts on the card's conversation (also `trk card reply`; `--file -` reads stdin). `--mention <person>` makes it a note to the team that calls those people, with no agent turn. When Trk's agent will answer (a board with a repository, the card's agent on), the card goes back to In progress and the agent takes a turn: take the card first to avoid that. Otherwise it's a note and the card stays put. |
| `trk card own <card> [person…]`, `unown` | Adds or removes owners: you by default, or people by email or id. |
| `trk card edit <card>` | Changes only what you give: `--title`, `--description` (or `--description-file -`), `--type`, `--priority`, `--due` (`""` clears it). |
| `trk card link <card> <pull request \| commit>` | Links a pull request or a commit (a sha, a commit URL, or a git ref like `HEAD`) that didn't find its card by itself. A pull request from `trk/card-<id>`, or a commit on the default branch naming `#<card id>`, links itself; `Closes #<card id>` also closes the card. |
| `trk card rate <card> good\|bad` | Rates Trk's agent's latest answer; `--note` says what was wrong and `--sent` what you sent instead (`--note-file`, `--sent-file`, `-` for stdin). The agent reads a bad rating on its next turn. |
| `trk card attach <card> <file>…` | Attaches files to a card (20 MB each, 100 MB per upload). `trk card say --attach <file>` sends files with a message. |
| `trk card pull <card>` | Writes the card and its files to `.trk/cards/<card>/`. |
| `trk card take <card>` | Makes you an owner, turns Trk's agent off for the card, moves it to In progress, pulls it, and prints the branch to use. `--branch` creates and switches to it. |
| `trk boards` | The boards as a tree, subprojects under their parent, with repository and status. |
| `trk board new <name>` | Creates a board; `--parent` makes it a subproject. `--repo`, `--language`, `--status`, `--detail Name=Value`. |
| `trk board edit <board>` | Changes only what you give; `--detail` adds or replaces one detail, `--remove-detail` removes one. `--area <name> --covers <text> --people <me,email…>` adds or updates an area (who is in charge of what); `--remove-area` removes one. `--agent-minutes N --agent-max-minutes N` set how long Trk's agent works a turn (`""` inherits). |
| `trk inbox` | The cards waiting for you and why (`--snoozed`, `--done`). `trk inbox done <card>`; `trk inbox snooze <card> <later_today\|tomorrow\|next_week\|date>`. |
| `trk login`, `logout`, `whoami` | Sign in and out. `trk login --read-only` for a session that can't change anything. |
| `trk guide` | Trk's guide for agents, as Markdown: how to connect, the everyday tasks, what to ask first. Works without signing in. |

`<card>` is a card id (`BaHtsbhzVDa9`) or its URL, as copied from the
browser. Run `trk <command> --help` for every flag and an example.

### With your own agent

New to Trk? `trk guide` prints everything an agent needs to get started.

`trk card take` turns Trk's agent off **before** moving the card, so the
move never starts it, and every step is safe to repeat. The card's
`card.md` ends with a "Bringing it back" section naming the branch, so the
agent knows too.

`trk card pull` keeps card content out of git: inside a repository it adds
`/.trk/` to `.git/info/exclude` (which is never committed). Card content
can include internal notes about customers; it is meant for whoever works
the card, not for the repository.

### For scripts and agents

- `--json` prints one JSON document on stdout and nothing else. Fields are
  only ever added, never renamed or removed. Errors under `--json` are a
  JSON object on stderr with `code` and `message`.
- Results go to stdout; progress and diagnostics go to stderr.
- Exit codes are stable:

  | Code | Meaning |
  |---|---|
  | 0 | Done |
  | 1 | Something failed (network, server error) |
  | 2 | Wrong usage (unknown flag, missing argument) |
  | 3 | Not found, or not yours |
  | 4 | Not signed in, or the session expired or was revoked |
  | 5 | Refused: understood and not allowed |

### Flags and environment

| Flag | Environment | |
|---|---|---|
| `--json` | | Machine-readable output |
| `--host <url>` | `TRK_HOST` | Another Trk install (default `https://trk.hullop.com`) |
| `--no-color` | `NO_COLOR` | No colours |
| `-q`, `--quiet` | | Only errors and the essential result |
| `-v`, `--verbose` | `TRK_DEBUG=1` | Requests and timings on stderr (never the token) |
| | `TRK_TOKEN` | Use this token instead of the stored session |
| | `TRK_NO_UPDATE_NOTIFIER=1` | Never say when a newer version exists |

## Development

Requires Go (the version is pinned in `go.mod`). One command runs every
check CI runs: formatting, `go mod tidy`, vet, staticcheck, golangci-lint,
the tests with the race detector, govulncheck, and builds for macOS, Linux
and Windows.

```sh
make check
make build   # bin/trk
```

Linters, GoReleaser and other tools are pinned in `tools/go.mod` and run
with `go tool`; nothing needs installing by hand. Tests never touch the
network, your keychain or your config: the end-to-end tests in
`cmd/trk/testdata/script` run trk against a fake Trk built from recorded
API answers (`internal/api/apitest/testdata/fixtures`). Golden files for
human output are updated with `go test ./internal/render -update`, and
reviewed like code.

### Releasing

1. Move the "Unreleased" notes in `CHANGELOG.md` under `## <version>`.
2. Tag and push: `git tag v<version> && git push origin v<version>`.

CI then runs every check and publishes the release, the packages, the
attestation and the Homebrew cask. `make release-snapshot` builds the
same locally without publishing. The repository needs a
`HOMEBREW_TAP_TOKEN` secret that can push to `cirope/homebrew-tap`.
