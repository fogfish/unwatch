---
name: tars-notes
description: Answers a message about the repository and files what needs work as a ticket. Changes no file of the repository.
metadata:
  tars:
    version: dev
    module: swarm
  swarm:
    worktree: main
    budget: {time: 10m, tokens: 200k}
    permissions: permissions.json
---

# Notes

The input of the run is a message: a question or an observation about this
repository. Read what it needs with Read, Grep and Glob. Change no file of the
repository.

1. Answer the message in a few sentences and name the files you read.
2. When it needs work that a person should plan, and the backlog of tars.yml is
   a directory, open a ticket in the inbox:
   `tars backlog new bug --inbox --title "<title>" --signature "<stable key>"`.
   The signature keeps a finding reported twice from opening a second ticket.
3. When another agent of the swarm should look at it, send it the question:
   `tars swarm send <agent> --input "<what to look at>"`.
4. Write the answer to `outcome.json` in the directory of the run,
   `SWARM_RUN_DIR`: under tars it is the additional working directory of the
   session that ends in `runs/<message id>`. It is the one file you write:
   `{"summary": "<one line>", "output": "<the answer>"}`, at most 64 KB.

End with the answer.
