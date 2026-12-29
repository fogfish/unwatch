# F0009 cdk-construct-and-consolidator — questions and answers

What an agent asked the maintainer while it delivered the issue, and the answers.

# Round 1 — 2026-12-29

## Q1. May the root package export one more method, to split `Rows` by page?

The issue asks for two things that do not fit together:

- "Split the rows by page of that archive" (Consolidator, step 4), with the test "a source page that spans two target pages is written to both, and the Reader counts each sample once".
- "Export these and nothing more" (Scope, item 3): the serialised archives and schema, and a `Database` from its stored name.

`unwatch/consolidator` is a package of its own, so it sees only the exported API of the root package. There `Rows` has `NewRows`, `Add`, `Merge`, `Coarsen` and `Cells`, and nothing that takes a part of the rows. `Cells` yields copies that cannot be put back into `Rows`, and `Add` takes samples, from which the minimum, maximum, last value and buckets of a cell cannot be rebuilt. `Schema.Encode` writes all rows and refuses a row before the page; its GoDoc says "split the rows by page first", but no exported function does that.

The default archives never need the split, because a page of 1 h lies in one page of 4 h, and that one in a day. [config.retention] allows archives that do, for example a page of 4 h followed by one of 1 h.

- **A (recommended)**: Export one method, `func (r *Rows) Between(from, to time.Time) *Rows`. It returns new `Rows` of the same step with the cells whose row starts at `from` or later and before `to`, and changes nothing. It is an addition, so it breaks nobody, and it is the step that the GoDoc of `Encode` already asks for. FR-023 and [arch.glossary] then name it as well.
- B: Export the iterator `func (r *Rows) Pages(span time.Duration) iter.Seq2[time.Time, *Rows]` instead, which yields the start and the rows of each page. It is shorter to use in the consolidator, but it needs a rule for a span that is not a multiple of the step.
- C: Export nothing. The consolidator finds where a row ends in the encoded segment by calling `Schema.Decode` on ever longer prefixes, and decodes the rest from the last row on. This works, because a segment that is cut between two rows is a valid segment, but the time grows with the square of the length, and the package then depends on the layout of a segment.
- D: Export nothing and refuse, in `iac.New` and in the consolidator, archives whose page spans several pages of the next one. This drops a "Done when" item of the issue and narrows [config.retention].

**Answer** (tars answer, 2026-12-29):

> A

# Round 2 — 2026-12-29

## Q1. Add `[minor]` to the title of the pull request?

The only failing check is `apidiff` in `check-code`. `check-test` passed, and `tars verify run F0009` passes locally.

`apidiff` compares with `v0.1.0` and reports one kind of change: `Fleet`, `Gateway`, `Latency`, `Requests` and `Tenant` are removed from `./lambda/example`. They moved to `lambda/example/telemetry`, as the plan says (T054). `lambda/example` is a program, so no client can import these names.

The job fails only because the title of the pull request, "F0009 cdk-construct-and-consolidator: CDK construct and consolidator", has no `[minor]`. The issue and spec.md (Assumptions) require that marker anyway, because the key names `db`, `page` → `prefix`, `suffix` break the stored format. The README already says so. The title belongs to the pull request, which this step may not change.

The release job reads the marker from the message of the commit pushed to `main` (`git log -1 --format=%B`). Without it, the merge releases `v0.1.1`, not `v0.2.0`.

- **A (recommended)**: Add `[minor]` to the title, for example "F0009 [minor] cdk-construct-and-consolidator: CDK construct and consolidator". No code changes. `check-code` runs again on its own when the title is edited. At the merge, check that the message of the merge commit still has `[minor]`.
- B: Keep the five names in `lambda/example/main.go` as aliases of the types of `telemetry`. I have not checked that `apidiff` accepts this. If it does, the check turns green without the marker, and nothing then stops a patch release that cannot read an existing table. The title still needs `[minor]`, so the aliases add nothing.
- C: Leave programs out of `apidiff` in `.github/workflows/check-code.yml`. This weakens the check, and the title still needs `[minor]`.

Recommendation: A. If tars writes the title again when it publishes, the marker has to go wherever tars takes the title from.

**Answer** (tars answer, 2026-12-29):

> A. it is OK to change api at this stage, especially for examples. Examples should not be part of apidiff
