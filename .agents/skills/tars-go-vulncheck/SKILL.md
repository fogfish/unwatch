---
name: tars-go-vulncheck
description: Scan the Go module of this worktree with govulncheck, patch the vulnerable modules and the Go toolchain, prove the patch with `task check`, commit it and open a pull request. Use when the user asks to run govulncheck, check or fix Go vulnerabilities or CVEs, or upgrade Go or a dependency for a security fix.
metadata:
  tars:
    version: dev
    profiles: [go]
    module: swarm
  swarm:
    worktree: main
    model: sonnet
    effort: high
    permissions: permissions.json
---

# Patch the vulnerabilities of the Go module

Work in the current worktree, from the directory of its `go.mod`. Each step checks first and acts only when the check fails. Change nothing but what a step names: `go.mod`, `go.sum`, the Go installation and, for a repair, the files of the root cause.

## 1. Start

```sh
git rev-parse --is-inside-work-tree
git status --porcelain
git branch --show-current
git remote
git rev-parse --abbrev-ref --symbolic-full-name @{upstream}
git config --get checkout.defaultRemote
```

- Stop when this is not a git worktree or there is no `go.mod`.
- Pick the remote for step 8 and keep its name: the part before `/` of the upstream, else `checkout.defaultRemote`, else `github`, else `origin`, each only when `git remote` lists it, else the only remote. With several remotes and none of these, stop and say so. A worktree on a detached HEAD has no upstream; the commands that print nothing or fail are expected.
- Stop when `go.mod` or `go.sum` already holds uncommitted changes: a commit of this skill would carry them. Other uncommitted files are left as they are and never staged.
- With more than one `go.mod` (outside `vendor/` and `testdata/`), run steps 3 to 5 in the directory of each.

## 2. Make sure Go is there

```sh
command -v go && go env GOVERSION GOROOT GOTOOLCHAIN
```

Go 1.24 or later is needed for the `tool` directive. Install or upgrade Go as in "Install or upgrade Go" below when `go` is missing or older.

## 3. Make sure govulncheck is a tool of the module

```sh
go tool | grep -qx 'golang.org/x/vuln/cmd/govulncheck'
```

When the check fails, add it as a `tool` directive of `go.mod`:

```sh
go get -tool golang.org/x/vuln/cmd/govulncheck@latest
```

Never install it with `go install`, and never run it in any other way than `go tool govulncheck`.

## 4. Scan

```sh
go tool govulncheck ./...
```

Exit status 0 is clean, 3 means vulnerabilities were found; any other status is an error to report. Only the vulnerabilities whose symbols the code calls are findings; the lines "Your code may be affected by N other vulnerabilities" are not. For each finding write down its ID (`GO-YYYY-NNNN`), the module, `Found in` and `Fixed in`.

With no finding, go to step 6 if step 3 changed `go.mod`, and otherwise stop with "no vulnerabilities".

## 5. Patch

**A module.** Raise it to the `Fixed in` version, the lowest fixed release, never `@latest`:

```sh
go get golang.org/x/net@v0.23.0
go mod tidy
```

When several findings name one module, take the highest of their `Fixed in` versions. When the upgrade pulls a module that needs a newer Go, Go also raises the `go` line; keep that.

**The standard library.** A finding under "Standard library" with `Fixed in: net/http@go1.25.5` asks for the toolchain `go1.25.5`. Take the highest such version of all findings, then:

1. When `go env GOVERSION` is older, upgrade Go as in "Install or upgrade Go" below.
2. Raise the toolchain of the module, and the `go` line only when it is already a patch release (`go 1.25.1`) below the fixed one:

   ```sh
   go mod edit -toolchain=go1.25.5
   go get go@1.25.5          # only for a patch-release go line below the fix
   ```

**A finding with no fix** (`Fixed in: N/A`) is not patched: list it in the commit, the pull request and the report.

Scan again with `go tool govulncheck ./...` until only findings with no fix are left. A finding that stays after its patch is an error to report, not a reason to raise a version further.

## 6. Test

```sh
task check
```

Stop and report when `task` or the `check` task is missing.

**It passes.** Go to step 7.

**It fails.** Make a minimal repair of the root cause only:

1. Read the first failure and find its root cause in the patch: an API changed by the upgraded module, a new `vet` or `gofmt` rule of the new Go, a changed behaviour a test relied on.
2. When the failure has nothing to do with the patch, prove it on the commit before the patch and leave it alone:

   ```sh
   base="$(mktemp -d)/base"
   git worktree add --detach "$base" HEAD
   (cd "$base" && task check)
   git worktree remove --force "$base"
   ```

   Report it as a failure that was already there.
3. Change the fewest lines that remove the root cause. Never downgrade a patched module or Go below its fixed version, skip or delete a test, add `//nolint` or a build tag, or refactor code the failure does not name.
4. Run `task check` again. Give up after three repairs: commit the patch of step 7 without the repair, and open the pull request as a draft that says what still fails.

## 7. Commit

Create a branch when the current one is the default branch of the remote, or `main`/`master` when there is none:

```sh
git switch -c deps/govulncheck-$(date +%Y%m%d)
```

Stage the files by name, never with `git add -A` or `git add .`, and commit in this order, each commit only when it has changes:

1. `chore: add govulncheck as a go tool`: the `go.mod` and `go.sum` of step 3.
2. `deps: patch vulnerabilities found by govulncheck`: the `go.mod` and `go.sum` of step 5. Its body lists each ID with `module old -> new`, the toolchain change, and the findings with no fix.
3. `fix: <root cause>`: the files of the repair, with one line on why the upgrade broke them.

When steps 3 and 5 both changed `go.mod`, commit them as the one `deps:` commit.

## 8. Open the pull request

Only when step 1 found a remote and `gh auth status` succeeds; otherwise stop after step 7 and say that no remote is configured.

```sh
git push -u REMOTE HEAD
gh pr create --title "deps: patch vulnerabilities found by govulncheck" --body-file <file>
```

Write the remote of step 1 in place of `REMOTE`, as the literal name: never a variable, never `$(…)`, and never `--force`, `-f` or `+ref`. Add `--draft` when step 6 gave up. The body holds a table of ID, module, old and new version; the toolchain change; the findings with no fix; the result of `task check`; and the repair, if any. When a pull request of the branch is open already, the push updates it: do not open a second one.

## 9. Report

End with the findings patched, the findings left, the Go version before and after, the commits, the result of `task check`, and the link of the pull request.

## Install or upgrade Go

The target version is the highest of Go 1.24 and the toolchains asked by step 5. Find the OS and how Go is installed, then upgrade it with the same installer:

```sh
uname -s; uname -m
command -v go && readlink -f "$(command -v go)" && go env GOROOT
```

| The `go` binary or GOROOT | Installer | Upgrade |
|---|---|---|
| under `$(brew --prefix)`, or `brew list go` succeeds | Homebrew | `brew update && brew upgrade go` |
| `/usr/local/go` (macOS) | go.dev package | `curl -fsSLO https://go.dev/dl/goX.Y.Z.darwin-$ARCH.pkg && sudo installer -pkg goX.Y.Z.darwin-$ARCH.pkg -target /` |
| `/usr/local/go` (Linux) | go.dev archive | `curl -fsSLO https://go.dev/dl/goX.Y.Z.linux-$ARCH.tar.gz && sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf goX.Y.Z.linux-$ARCH.tar.gz` |
| under `~/.local/share/mise` | mise | `mise use -g go@X.Y.Z` |
| under `~/.asdf` | asdf | `asdf install golang X.Y.Z && asdf set -u golang X.Y.Z` |
| under `~/.goenv` | goenv | `goenv install X.Y.Z && goenv global X.Y.Z` |
| under `/snap` | snap | `sudo snap refresh go --channel=X.Y/stable` |
| `dpkg -S` or `rpm -qf` names a package | apt, dnf | the distribution lags Go releases: install the go.dev archive in `/usr/local/go` and put `/usr/local/go/bin` first on `PATH` |
| `winget list GoLang.Go` / `scoop list go` / `choco list golang` | Windows | `winget upgrade GoLang.Go` / `scoop update go` / `choco upgrade golang` |

- Go is missing: install it with Homebrew on macOS when `brew` is there, otherwise with the go.dev package or archive of the OS and architecture (`arm64` or `amd64`).
- Verify an archive or package before installing it: its SHA-256 must equal the `sha256` of its file in `https://go.dev/dl/?mode=json&include=all`.
- A manager that has no release of the target yet (Homebrew lags by days) cannot do the upgrade: say so, and rely on the toolchain switch below.
- A step that needs `sudo` runs only when the person approves it. With nobody to ask, do not run it.
- When Go cannot be upgraded but is 1.21 or later and `GOTOOLCHAIN` is not `local`, the `toolchain` line of step 5 makes `go` download and run the fixed toolchain itself. Confirm it from the module directory with `go version`.

Check again with `go version` from the module directory: it must print the target version or a later one. Otherwise stop and report what was tried.
