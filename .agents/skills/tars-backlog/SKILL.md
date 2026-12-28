---
name: tars-backlog
description: File, rank and change the tickets of the tars backlog. Use when the user asks to add a feature, bug, chore or story to the backlog, or to rank, postpone, delete, block or unblock a ticket.
metadata:
  tars:
    version: dev
    module: base
---

# File and rank tickets

The backlog is a directory that tars keeps on `main`: `inbox/`, `ready/`, `done/`, `stories/` and `sprints/`. File, rank and change tickets only through the commands below. Each one commits its change to `main`.

Never create, rename, move or delete a file of the backlog directory yourself, and never edit the front matter of a ticket or `.counter`.

## File a ticket

```sh
tars backlog new feature --title 'Login form' --sprint S003 --rank 130
tars backlog new bug --title 'A fact is lost' --inbox
tars backlog new story --title 'Query over the wire' --sprint S003
```

- The type is `feature`, `bug`, `chore` or `story`; a feature may name its story with `--story <ID>`.
- `--sprint` with `--rank` (1-999) plans the ticket into `ready/`; `--inbox`, or neither, leaves it in `inbox/`.
- A sprint exists only once it is planned: `--sprint` names a sprint that `tars sprint plan` has made, as `tars backlog new` makes none and a run takes no ticket of a sprint without its file. Without a sprint, file with `--inbox`, then plan with `tars sprint plan --goal TEXT ID…`. Its tickets are taken once the person runs `tars sprint start` on it, and after its UAT the person ends it with `tars sprint complete`.
- A finding of an agent takes `--signature <text>`: an open ticket that holds the signature is printed and nothing is written.

The new ticket holds the headings of its template. The text under them is the person's: write it on `main`, never on a ticket branch, and commit it with `git commit` before the next command that changes the ticket.

## Rank and change a ticket

```sh
tars issue rank B0046 --after F0041   # the first unused rank after F0041
tars issue rank B0047 --band p0       # a bug: p0 is 1-49, p1 is 50-99
tars issue descope F0042              # back to the inbox; a run of it is reset
tars issue drop B0050                 # delete a ticket of inbox/ or ready/
tars issue block F0042 --reason 'waiting for review'
tars issue unblock F0042
```

`tars issue drop` asks for no confirmation: run it only when the person asked to delete that ticket. A blocked issue stops the backlog until it is unblocked.

## Check

```sh
tars backlog status   # every ticket with its folder and state
tars backlog plan     # what a run would take next
tars backlog doctor   # the invariants of the backlog
tars spec lint        # every citation has its bookmark
```

`tars backlog new --help` and `tars issue --help` list the current flags.
