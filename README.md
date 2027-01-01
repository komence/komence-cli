# komence CLI

The `komence` command line, in Go, over the [Komence public API v2](https://doc.komence.io).
The downloads are in the releases of this repository.

```sh
komence login                                   # or --device on a computer without a browser
komence bases list --workspace wks_…
komence records create --table tbl_… --file records.json
KOMENCE_TOKEN=… komence records list --table tbl_… --json    # in CI
komence help
```

## Work on it

Go 1.27, and nothing else: the standard library only. No module is added without a decision.

```sh
git config core.hooksPath .githooks     # once
go test ./...                           # no network, no real Komence
scripts/build.sh 1.0.0                  # every system, with checksums, in dist/
```

| Folder | Holds |
| --- | --- |
| `contract/` | the pinned contract of the API: never edited by hand |
| `internal/openapi`, `internal/generate`, `tools/` | read the contract, write the client, move the pin |
| `internal/api` | the generated client (`*.gen.go`) and its transport: retries, waits, no redirect |
| `internal/signin`, `internal/keychain`, `internal/session` | sign in, keep the access, renew it one command at a time |
| `internal/standin` | the Komence of the tests: requests and answers are checked against the contract |
| `internal/cli` | the commands, their output, their exit codes |

Files stay under 200 lines and functions under 20 (`size_test.go`).

**Move to another contract:** `go run ./tools/pin <tag> <folder of the contract repository>`. It checks the published
checksum, writes the copy, its pin and the client. A test fails when they differ.

**When the site moves to `app.komence.io`:** change `DefaultAddress` in `internal/settings/address.go`.
Both hosts are already one place, so the sign-ins stay good.

## Checks against a real Komence

Never with the everyday tests. The base must have « CLI test » in its name.

```sh
KOMENCE_TEST_API_URL=… KOMENCE_TEST_TOKEN=… KOMENCE_TEST_BASE=bas_… \
  go test -count=1 -tags real -run TestReal ./internal/cli
go test -tags keychain -run TestTheKeychainOfThisComputer ./internal/keychain
```

## This repository is public

Files, commit messages and logs are read by anybody. They never hold:

- anything private about the organisation or the people who work on it: names, addresses, internal
  tools, ticket numbers, folders, customers;
- anything that helps to attack the API: what it does not check, the detail of its protections, a
  defect that is not fixed yet. Such a defect is reported in private.

`public_test.go` refuses what a pattern can see; the rest is read before each push.

## Rules that protect the access

- It is sent only to the API address, and to the sign-in of that same place. No redirect is followed.
- It is kept in the keychain of the system. A file is used only when the person asks for it.
- It is never printed, and a token typed as an argument is refused.
- One command at a time renews it: a refresh used twice ends the sign-in on the side of Komence.

## Release

By hand, from `main`: the workflow « Release » with a version. It runs the tests on Linux, macOS and
Windows, then the check against a real Komence, then publishes the files and `SHA256SUMS`. What it needs
is at the top of `.github/workflows/release.yml`. The files are not signed: checksums catch a bad
download, not a stolen account.
