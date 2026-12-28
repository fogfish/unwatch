---
name: tars-config
description: Make this repository ready for development with tars. Use after `tars config`, or when the user asks to set up, finish or repair the setup of tars here.
metadata:
  tars:
    version: dev
    module: base
---

# Set up this repository for tars

Work through the checklist below until the repository is ready for development. You do two kinds of work:

- **external** work, done directly with the tools themselves: git, tool installs, sign-ins, Spec Kit;
- **tars** work, done only through `tars config` and the other `tars` commands. tars never installs a tool and never asks git or `gh` for a fact, so you find the facts and pass them as flags.

For each item, check first, act only when the check fails, and check again afterwards. A repository that is already set up costs only the checks.

## Start

1. Read the state of the tars modules:

   ```sh
   tars config list --json
   ```

2. Ask the person, in one round, which optional features to set up. Ask only about the modules whose `kind` is `optional` and whose `state` is `undecided`, each with the `question` and the `description` of its entry. A module that is `done` or `declined` was answered already.
3. For a "no", run `tars config <module> --decline`. A "yes" is applied in step 6.
4. With nobody to answer, apply no optional feature. Leave those modules `undecided` and list them in the report as choices still to make.

## Checklist

### 1. git (external)

```sh
git rev-parse --is-inside-work-tree   # no repository: git init -b main
git remote                            # no output: no remote
```

The setup can finish without a remote: the backlog commands then read and write local `main`. But `tars backlog serve`, a run that publishes a branch and opens a pull request, the board and the intake all need a GitHub remote, and `serve` refuses to start without one. So a missing remote is never a detail: it decides whether the repository can be served. Check the three facts `serve` needs, in order:

```sh
git remote                                  # a remote is listed
git ls-remote --heads <remote>              # the repository exists on GitHub and is reachable
git rev-parse --abbrev-ref main@{upstream}  # main tracks it: <remote>/main
```

- **No remote.** It needs a URL that only the person has. Add it with `git remote add origin <url>` when they give one; otherwise list it as left for a person and go on.
- **`ls-remote` fails.** `Repository not found` or a permission error means the repository is missing on GitHub or this machine cannot reach it. Creating it is the person's decision: list `gh repo create <owner>/<name> --private --source . --remote <remote>` as left for a person. A network error: check the connection and retry.
- **`main` tracks nothing.** The remote is reachable, but `main` has not been pushed with `-u`. Step 5 pushes it.

### 2. Tools (external)

The toolchain is the one of the profile: `go` for a `go.mod` or an empty repository, `flutter` for a `pubspec.yaml`, `node` with its package manager (`npm`, `pnpm` or `yarn`, the one the lockfile names) for a `package.json` that names `react`.

```sh
command -v task
command -v gh
command -v specify
command -v claude
command -v go        # the go profile
command -v flutter   # the flutter profile
command -v node      # the react profile
command -v npm       # the react profile with package-lock.json or no lockfile
command -v pnpm      # the react profile with pnpm-lock.yaml
command -v yarn      # the react profile with yarn.lock
gh auth status       # signed in, and the scopes of the token
```

Of `npm`, `pnpm` and `yarn`, check only the one the lockfile names.

Install a missing tool with the package manager of the platform, for example `brew install go-task`, `apt install gh` or `go install github.com/go-task/task/v3/cmd/task@latest`. `specify` is the Spec Kit CLI, installed as its own documentation says. A failed `gh auth status` needs `gh auth login`, which is the person's to do: ask for it.

### 3. The base (tars)

The remote of `main` is what `git config branch.main.remote` prints; when it prints nothing, take the remote that `git remote` lists. Ask when it lists several.

```sh
tars config --remote <remote> --json
```

Without a remote, run `tars config --json`. When the result is `missing` because markers of several profiles match, ask which profile and run `tars config --profile <name>`. With nobody to answer, stop and report the choice.

The state of tars lives outside the repository, in a root named after the remote, such as `github.com/owner/repo`. A second clone of the same repository on this machine would share that root, so tars refuses it and says to name the clone. Ask the person for a name, such as `owner/repo-two`, and never pick one for them:

```sh
tars config --name <name> --json
```

It sets `tars.name` in the `.git/config` of this clone, prints `tars.name = <name>; state root <path>`, and runs the base as before.

**The skills link.** Claude Code reads the skills through `.claude/skills`, a link to `.agents/skills` that tars makes and you commit. When `tars config skills --json` is `partial` and its `next` says to move `.claude/skills/*` into `.agents/skills`, `.claude/skills` is a directory or a link elsewhere, and tars moves no committed file. Do what `next` says, in this order:

```sh
ls -A .claude/skills                        # the skills that are there
git mv .claude/skills/<name> .agents/skills/<name>   # for each one that .agents/skills lacks
git rm -r .claude/skills                    # what is left of the directory, or: git rm .claude/skills for a link
ln -s ../.agents/skills .claude/skills
git add .claude/skills
tars config skills --json
```

A skill that both directories have, and that differs, is the person's to choose: keep the one of `.agents/skills`, list the other as left for a person. Commit the move with the other files in step 5.

### 4. Spec Kit (external)

Check first:

```sh
specify extension list   # lists git and bugfix, and not bug
ls -d .specify
```

Then run what the check shows to be missing:

```sh
specify init --here --integration claude
specify extension remove bug
specify extension add git
specify extension add --from https://github.com/Quratulain-bilal/spec-kit-bugfix/archive/refs/tags/v1.1.0.zip bugfix
```

When a command waits for a confirmation you cannot give, read its `--help` for the flag that gives it.

Do not stop at the first error. Diagnose it, repair its cause and retry the step:

- a network error: check the connection and the URL, and run it again;
- a version mismatch: upgrade `specify`;
- an extension that is already installed, or `bug` that is already gone: nothing to do;
- a Python environment problem: repair or reinstall the environment of `specify`.

### 5. Workflows (tars), then commit

```sh
tars config workflow --json
```

While the result is `partial` or `missing`, run every command its `next` holds, then run `tars config workflow` again.

The board and the backlog commands read the backlog from `main`, so commit the files that tars and Spec Kit wrote. Check:

```sh
git status --porcelain
git branch --show-current   # main
```

Add only those paths, never other work of the person, and commit:

```sh
git add <paths>
git commit -m 'Set up tars and Spec Kit'
```

On another branch, do not switch: report the commit as left for a person.

When step 1 found a reachable remote, push `main` so that `serve` can fetch it, and set the upstream:

```sh
git push -u <remote> main
```

A rejected push means the remote `main` holds other history. Do not force it: list the push as left for a person.

### 6. Optional features (tars)

Apply only what the person chose. Commit the files each one wrote, as in step 5.

- **board**: `gh auth status` must list the `project` scope. Without it, ask the person to grant the `project` scope with `gh auth refresh -s project`. Then run `tars config board`. When the result holds a `board:checklist` action, the card `Blocked: board setup` that it names holds items that the GitHub API cannot set: list that card as left for a person.
- **review**: read the login with `gh api user --jq .login`, then run `tars config review --authors <login>`. Several logins are separated by commas.
- **swarm**: run `tars config swarm`.

### 7. The first specification and backlog (tars)

Nothing to write or file when `tars backlog status` already shows tickets. Otherwise write the specification from what the repository says about itself (its README and code), in `.tars/spec/ARCHITECTURE.md`, keeping a bookmark before every section, and commit it. File its first tickets in the inbox, as the `tars-backlog` skill says:

```sh
tars backlog new feature --title '<title>' --inbox
```

Write the text under the headings of each ticket and commit it. Then plan the first sprint, naming every ID that `tars backlog new` printed:

```sh
tars sprint plan --goal '<what the sprint delivers>' <ID> <ID>
```

A run takes the tickets only once the sprint is started, and starting it is the person's decision. Never start it yourself: `tars sprint start S001` is left for a person, so list it in the report, with the sprint that `tars sprint plan` named. A later run whose `tars sprint show` still says `Plan review` lists it again. Completing the sprint after its UAT, `tars sprint complete S001`, is the person's decision too.

When the repository does not say what to build, keep the stub and list the first specification and backlog as left for a person.

### 8. Verify

```sh
tars spec lint
tars backlog doctor
task check
tars backlog plan
```

Diagnose a failure, repair it and retry. `task check` has nothing to check in a repository with no code yet: list it as left for a person. `tars backlog plan` lists no ticket of a sprint that waits for its start, which is no failure.

## Rules

- Read `tars config list --json` again after every tars step, and run your own check again after every external step.
- A failed external step of any item (git, a tool install, a sign-in check, Spec Kit) is not a reason to stop at the first error: diagnose it, repair its cause and retry the step.
- A module result is `done` with exit 0, and not done with exit 1: its `reason` says why, `lacks` names the missing tools, and `next` holds the command or the action that clears it. Exit 2 is a wrong command line.
- Stop and ask only for what needs a person: a sign-in, a token scope, a remote URL, a repository to create on GitHub, a choice between several matching profiles, or a choice of optional features.
- Never edit `.tars/tars.yml` by hand. Every change of it goes through a `tars config` module.
- The setup is finished only when your external checks pass and `tars config list` exits 0.
- With nobody to answer, stop looping once only `undecided` optional modules keep `tars config list` at exit 1, report them, and do not call the setup finished.

## Report

End with a short report in three lists:

- **done**: what you did;
- **already in place**: what needed nothing;
- **left for a person**: each sign-in, choice and repair that is still open, with the command that does it.

Then say in one line whether `tars backlog serve` can start. It can when a remote is listed, `git ls-remote` reaches it and `main` is pushed to it. Otherwise, say that the backlog works locally and that `serve` refuses until the remote items above are done.
