# Observable card and Engine production

The repository extension
[`council4-production`](../.github/extensions/council4-production/extension.mjs)
registers two Copilot Dynamic Workflows:

- **`council4-production`**: select, implement, validate, review when required,
  repair/re-review, open a PR, repair actual CI failures, and merge into `main`
  only after CI succeeds.
- **`council4-production-report`**: refresh a run's native telemetry and local
  task/stage breakdown without spawning agents or modifying Git.

This is an extension, not a GitHub Actions workflow or a scheduled automation.
By user choice, production runs stay in Copilot, **not GitHub Actions**.
Production mode refuses to start when `GITHUB_ACTIONS=true`; CI only runs
ordinary regression tests and does not launch agents or production work.
Copilot discovers `.github/extensions/*/extension.mjs` in a trusted repository.
The SDK import is supplied by Copilot; no npm install is required. A new session
or extension reload loads the repository definitions. Session-scoped registrations
used while authoring are temporary entry points to the same repository code.
Keep only one production definition active in a session. A disabled project
provider can remain disabled in a new session; an empty workflow list is not
a reason to add a duplicate session wrapper. Inspect readiness and restore
the intended project provider between runs instead.

## Main is the delivery destination

**Successfully implemented production cards and Engine fixes land on `main`,
not indefinitely on local work branches.** This is the user-directed update to
the original #3311 plan. A production run authorizes this publication within its
explicit scope; preflight, reporting and telemetry-smoke do not.

**User-directed landing policy:** use PRs and merge after CI, not direct main
pushes. The remaining GitHub `Race Tests` protection stays enabled. CI now has a
PR job named exactly `Race Tests`, running every test under the race detector
through [`race-tests.sh`](../.github/scripts/race-tests.sh); production
agents themselves still run locally in Copilot, not in Actions.

The workflow creates an isolated worktree per unit from fetched `origin/main`.
Only the orchestrator commits and publishes. After local validation and the
applicable independent review it commits the reviewed tree, fetches the latest
main, and merges any new main changes into the unit branch. Changed integration
receives independent review and the merged head runs affected local tests.
Merge conflicts preserve the work and stop rather than being auto-resolved.

The orchestrator pushes **only the task branch**, creates or reuses its PR, and
watches CI. `Tests`, `Race Tests`, every other reported check and any additional
repository-required checks must finish successfully for that exact PR head.
The two named test checks must be actual GitHub Actions check runs, not manual
status assertions. Required approvals are honored. Failed, missing, pending,
skipped-required, stale-head, draft or unmergeable PRs do not merge.

Actual CI failures can trigger bounded `ci_fix` work, local validation and an
independent `ci_review`. Only then does the workflow commit/push the repair and
wait for fresh CI on its new head. The workflow allows 24 15-second waits (six
minutes) for required checks to register, even if unrelated checks already
exist. Once they register, it polls the PR and the reviewed commit's checks every 30 seconds.
Queued and running checks do not need a manual resume, including checks that
appear at the final merge gate. If checks are still pending after 240 active
waits (two hours plus API request time), the workflow pauses with the head and
PR to inspect. When CI is green but GitHub still reports `BLOCKED`, `UNKNOWN` or
`UNSTABLE`, the workflow rechecks the PR, protections and exact-head checks
every 15 seconds for up to five minutes, including at the final merge gate. It still
requires `CLEAN` to merge and reports the last merge state if polling runs out.
Missing registrations and external approvals also pause. A paused run does not
wake automatically when GitHub's status later changes; inspect its current PR
and resume the same run. If main advances, the workflow integrates it and repeats
the affected checks/review before merging.

A final fresh PR/check/protection read precedes ordinary
`gh pr merge --squash --match-head-commit`. There is no `--admin`, direct
`refs/heads/main` push, false check status, protection mutation or force push.
The PR's returned squash commit must appear in fetched remote main before the
unit becomes `landed`; the original branch commit is not incorrectly required
to be an ancestor after squash.

There is one shared-repository integration lock, and landing stays serial. A
claim is not a writer lock. Unexpected commits, changed reviewed content,
unsupported protections or conflicts stop safely. Local/unmerged PR work is
preserved and never counted as delivered. The user's main checkout is never
read or changed.

Since policy 1.39.0, the next card batch is selected, claimed and authored
while a fully admitted card PR waits for CI. The draft uses the next unit's own
worktree, on the exact commit CI is checking. It is never validated, committed
or published there. Checks and merging do not wait for it. This skips the last
unit, explicit resumes, Engine work and follow-ups.

After the PR lands, the next unit adopts the draft only if the squash has the
same tree as that commit; it then moves the branch to the squash and continues
with validation. Otherwise (for example after a CI repair) the draft is kept in
`.cardwork/workflows/<run-id>/early/` and the unit starts again from
`origin/main`. `early-` selection stages and the author's cost belong to the
next unit even when its draft is not used. An early start that fails or is
interrupted costs only that draft: a unit without an adopted draft always starts
from a clean commit on `main`, and moves anything else in its place to `early/`.

A landing repeats the affected tests only if something changed since they
passed. With the same base and tree, `integration_validation` records
`already validated`.

Start from a clean coordinator checkout whose HEAD is on the ancestry of
`origin/main`, or whose tree matches a commit on `origin/main` after a squash
merge or clean sync merge. Unlanded setup content must be deliberately
integrated first.
Fully landed unit worktrees (with no retained blocked cards) and their local
branches are removed after verified landing on `origin/main`; unresolved,
failed, and partially blocked unit drafts remain in
`.cardwork/workflows/<run-id>/work/`. Do not archive/delete unresolved work.
After an abnormal process kill, inspect the lock's `owner.json` and the native
run state before manually clearing a stale lock. The workflow never steals it.

Production uses the coordinator's `.cardwork/go-build` for Go builds. The
coordinator sets `GOCACHE` and passes `-trimpath` to Go runs and tests, and
instructs agents to do the same. Identical worktrees can reuse compiled
packages and the linked `cardqueue` executable. Registry changes still
invalidate the build: even routine queue operations check actual registrations.

Before each unit production removes only Go action and data entries unused
for 90 minutes. This includes Go 1.26's single-executable data directories:
Go refreshes the directory's timestamp, not the binary's, at most hourly.
Production never prunes the user's default cache. If the cache, shared
ledger or Go temporary filesystem has less than 12 GiB available, the workflow
saves `lowSpace` in its run state and pauses before starting the unit. Early
drafts are skipped under the same pressure. Free space and resume the same
run; the coordinator checks again before doing more work.

## Run a bounded production scope

Ask Copilot:

> Run `council4-production` in produce mode for up to three work units, with scope
> “remaining cards and their required Engine prerequisites.”

Equivalent arguments:

```json
{
  "mode": "produce",
  "maxTasks": 3,
  "scope": "remaining cards and their required Engine prerequisites"
}
```

The pinned Oracle corpus is found in the same place as `cmd/commanderlist`:
`COUNCIL4_ORACLE_CARDS` if set, otherwise the user cache directory's
`council4/pinned/<sha256>.json` (on macOS
`~/Library/Caches/council4/pinned/`), where `<sha256>` is the queue's
`corpus_sha256`. Pass `corpusPath` only to override it; the file's hash must
still match the queue pin.

The registry, not the queue file, determines support. `cardqueue -operation
view` joins the pinned corpus to the checked Go registrations and overlays
pending work. The workflow compares that view before and after a unit to
distinguish new cards from legacy replacements. Settled cards are not written
back as a second inventory. The [Commander roster](../testdata/commander.json)
is a format input, never a production output. Keep older interrupted runs and
their worktrees on the workflow revision they started with.

`maxTasks` is an explicit work scope, **not** an AIC or time ceiling. Set resource
limits in the invocation/app when desired. No guessed limits are embedded.
Runtime limits count resumed attempts and are soft/post-paid for AIC. No new
schedule or background recurrence is enabled by registering this extension.

Two non-delivery checks are available:

```json
{"mode":"preflight"}
```

This checks registration/policy/repository and the supported protection policy
without agents or Git publication. It does not certify write permissions,
production tests or all production inputs. A protection failure is a real
preflight blocker, not a passing production result.

```json
{"mode":"telemetry-smoke"}
```

This runs one short Luna response with no tools, code edits or publication to
exercise real usage attribution. It spends the response's actual AIC.

## Separate work types and stages

Since policy 1.31.0, selection is card-driven. Card and Engine units keep separate models, costs, worktrees, validation and PRs.

1. A card worker attempts one to twenty cards. If blocked, it leaves its draft, source record and probe in its retained worktree and reports `blockedCards`: the claimed Oracle ID, canonical issue, expected versus actual play, and probe/command or declaration/runtime boundary (`evidence`). Ready siblings can land. The coordinator keeps the claim identities and handoffs for fully blocked and partially successful units across runs.
2. Only a demonstrated need schedules automatic Engine work. Multiple waiting cards for one issue share a fix. A promoted `Existing Card Defect` issue can also qualify: remove `Needs Gameplay Evidence` after reproducing it, and include separate `Reproduced card: <exact registered name>` and `Reproduction: <probe and observed result>` lines in its body. Queue triage, a label alone, an Engine remainder, a suggested issue or lack of a ready family cannot fund an Engine unit. Parked issues remain parked; `cardsOnly` never runs an Engine agent.
3. The Engine worker confirms the issue on main. If an operation already works it returns `already_supported` with the exact path and executed evidence, not an empty PR. Otherwise it delivers the shared rule through the usual review and CI gates. Its unit records which card attempts it addressed.
4. The next available card unit resumes those exact cards without spending a selection call, even when only one is waiting. Since policy 1.32.0 it returns up to four siblings together when each matches the Oracle ID, printing, retained worktree and demonstrated play the Engine worker inspected, none belongs to a saved batch, and the queue does not block it on a different issue. A saved batch member still resumes alone. Each member gets its original retained worktree and the checked Engine evidence, and lands or blocks individually through `settle`. The unit records `task.followups` (with `task.followup` kept as the first member for older readers) and `followupOutcomes` (`landed`, `blocked` with its gap, `stale` or `not_attempted`). A member attempted at one Engine revision is not paid for again there. It takes a fresh claim, checks the complete card on current main, and must meet normal admission requirements. Active ownership still wins. A second demonstrated blocker is a new handoff, not permission to work neighboring issues. Do not remove retained drafts until resolved.

Policy 1.32.1 optimizes for **distinct newly verified Commander cards landed per active hour and per credit**. After ownership, proven prerequisites, returns and saved batches, `cardqueue -operation candidates` ranks families by the full number of eligible Commander cards sharing a paragraph. Since policy 1.39.0, cards whose every rules paragraph is already on a supported card (`familiar`) come first, grouped by their least common paragraph: they are the likely siblings of a card or Engine change that just landed. The selector favors three or four compatible cards that can reuse existing Engine operations. It sees short member keys, not Decklists, and can investigate a singleton when needed. There are no reserved slots or tie-breaks for sample decks. Earlier attempts move behind untried candidates. Other formats are fallback work.

The coordinator rebuilds the reviewed plan from the current queue, checking the selected keys, operations, exceptions and rationale. Unknown, duplicate, stale, already-waiting and oversized choices (`selectionBatchLimit`, 4) are rejected. Family size is a search hint, not permission for Engine work or evidence that any card is complete.

Since policy 1.40.0 one selection plans up to `plannedBatches` (3) batches on
different operations. Later units use the planned batches without another
selection call, as long as their cards are all still free and untried. Ready
Engine work and returning cards still go first.

Since policy 1.36.1, the selector returns member keys when the primary or
secondary list offers candidates. If it also echoes names, they must match
the keys exactly and in order; they never add cards or consume extra batch
slots. CI previews and normal selections use the same checks.

A selector declining a batch is not a stop signal. Since policy 1.39.0 the
coordinator then asks for one read-only comparison of the offered cards: what is
each missing in the Engine? The cheapest is tried first, with larger families
breaking ties:

- **none**: existing operations appear to cover it. The family is authored together.
- **extension**: one mechanism needs a small addition. One card is tried alone, so
  finding the blocker costs one card's work, even for a small family.
- **new**: it needs a new mechanism. The whole family is set aside for the run,
  until an Engine change lands, and the next candidates are compared
  (`triageRounds`, 3).

If nothing cheaper turns up, the change that would open the most cards is
funded. The normal card worker must still demonstrate the blocker first. A
failed comparison is recorded and the run continues.

Since policy 1.43.0, a demonstrated Engine blocker takes the next available
unit before unrelated card work, even for a single card or a complex change.
After existing claims, linked returns, reproduced defects and Engine groups,
current-run blockers take priority over older handoffs. Family size still
helps choose untried cards, but never delays a proven fix. `deferText` holds
back sticker cards, not demonstrated Engine work. Explicit `resumeUnits`,
`cardBatches`, `cardsOnly` and the run's unit limit still apply.

To work through saved blockers and their linked cards without starting fresh
card batches, use `{"mode":"produce","maxTasks":30,"blockersOnly":true}`.
Each Engine fix and each returning card batch uses a unit. The run stops when
no eligible handoff or linked return remains, or when it reaches `maxTasks`.
An unrelated active claim stops recovery rather than being displaced. Do not
combine this scope with `cardsOnly`, `cardBatches` or historical probes.

Card workers select blocker IDs from the exact Oracle IDs in their claim.
For an older fully blocked singleton return with a malformed Oracle ID, recovery
requires one report naming the card and agreement between the claim, linked
return and current queue on identity, printing and name. It never rewrites
saved reports, substitutes a different valid ID or guesses between siblings.

`probeBlocked: N` lets up to N historical probes take priority over new unreviewed cards, starting with closed blockers associated with the most eligible Commander identities. By default, the workflow looks for these probes only when it has no new candidates or runnable saved work, within the same unit budget; set `probeBlocked: 0` to disable them. A worker writes an unregistered draft and one new named scenario for the original requirement. Only an executed pass becomes `reassess` evidence, after which the card takes the ordinary claim, review and admission path. A failed probe leaves the record blocked, keeps its worktree as `probe_failed` for review and never funds Engine work. A closure never unblocks anything. Failed Engine work is retained rather than retried automatically; `retryGaps` explicitly retries a failed demonstrated need in a later run.

The selector cannot file issues. That restriction does not carry over to the card author: if no existing issue covers a demonstrated blocker, the author may file one and return its number. On a first handoff, no earlier prerequisite evidence is needed.

Card units start from a local evidence packet (`cardauthor -packet`) with exact faces, printing, rulings location and the nearest authored declarations and their tests; it records no source as read. Each admission must cite a distinct package-qualified scenario, e.g. `mtg/rules/example_test.go: TestFamily/CardName`. The coordinator streams pass/skip events from package validation and integrated-head validation, not a third test run. A shared table parent alone cannot verify multiple cards. Historical probes must add a new scenario without editing existing files. The coordinator captures `commander` legality from the exact pinned packets before authoring, avoiding another corpus and fixture load. Queue and packet commands are timed as their own `queue`/`packet` stages, and a claim prints its verified state instead of reloading the queue.

The dashboard reports Commander admissions per active hour and AIC per admission including failed and paused spend, plus new identities per delivering batch and the share delivering multiple cards. It separates legacy verification, repairs and 30-day Engine conversions from new support. Missing historical legality is unknown, not zero.

The run report shows observed Engine AIC per distinct linked card admitted or repaired **in the same run**. It reports `n/a` when there is no such card or accounting is incomplete. Cross-run follow-ups retain the originating Engine worktree and revision, but do not claim its spend in the later run.

To continue an Engine unit after a rejected/incomplete review, failed validation
or exhausted budget instead of
starting over, start a new production run with `resumeUnits`:

```json
{
  "mode": "produce",
  "maxTasks": 1,
  "resumeUnits": [{"runId": "<earlier run ID>", "index": 0}]
}
```

Review-rejected recovery was added in policy 1.11.0; validation-failed recovery
is supported since 1.22.0 and budget-exhausted recovery since 1.37.0. All require a complete implementation result with
evidence; review-rejected units also require their final findings. The earlier
run may be in any top-level worktree of the repository, so a new session can
resume another session's units (policy 1.13.0).

The first units of the new run, in list order, apply the retained worktree's
uncommitted work onto a fresh worktree from current main, without changing the
retained worktree. They rerun validation under the current policy before
independent review, without repeating implementation. Still-failing checks get
the current bounded validation-fix budget; a failure never counts as a pass.
Earlier review findings are retained as context, not approval. Review fixes use
the current review-fix budget, and normal PR/CI landing gates still apply.
Validation-failed units without a final review retain a JSON `null` verdict in
the durable resume checkpoint; this means no review has approved the work.
Conflicts with current main are handled by the integration repair described
below. If the resulting patch is empty, the independent reviewer maps the
task's acceptance behavior and every retained finding to named behavioral
tests on that main revision. The coordinator reruns those tests uncached.
Only a complete set of observed passes on unchanged main earns `already_supported`;
missing, skipped or failing scenarios leave the unit `blocked`. Neither outcome
opens a PR or closes an issue. An empty fresh submission is reported without
landing, and the run can continue.
Card drafts cannot be resumed. To retry an exact family or test held-out cards,
pass `cardBatches` in produce mode, for example:

```json
{"mode":"produce","maxTasks":1,"cardBatches":[{"family":"morph","names":["Segmented Krotiq"],"operations":["Megamorph cast and turn face up"]}]}
```

Each batch uses one unit after `resumeUnits`, before normal selection. Use
distinct exact names (up to `selectionBatchLimit` per batch). The coordinator
looks up the printing in the current queue and obtains a fresh claim. It
reports stale, blocked or ambiguous selections instead of substituting cards.
`maxTasks` must cover both lists; any remaining units select work normally.
This explicit recovery does not modify old runs or bypass their revision guard.

Authors and reviewers use the [current official rules](card-authoring.md#required-comprehensive-rules-read),
not the historical edition in the preservation corpus. A resumed review uses
the current issue criteria. If an approval marks a criterion out of scope
without a corresponding author remainder, the coordinator asks once for a
corrected review within the Engine budget. Separately filed edge cases belong
in `followUps`. Missing coverage or an unresolved contradiction still prevents landing.

### Gap checks

Card authors sometimes report a missing rule when a shared declaration already
covers it. Since policy 1.40.0 the card review model tries to disprove every
gap a card author reports, before the gap can hold a card back or fund Engine
work. A gap is disproved only by a probe it ran successfully. The author then
gets one more try with that route, in the same unit, and the coordinator records
the route on the issue once the card no longer needs it. Stages are named
`gap_check` and `gap_retry`; a unit lists `disprovedGaps` in its result.

A card waiting on an issue that has since closed returns to ordinary selection,
at most once per run.

### Engine groups

A group fixes one shared cause behind several gaps in one Engine unit, instead
of adding a special case per card. To make one, open an issue labeled
`Engine Group` with:

- the shared cause, and the general operation to build;
- a line `Covers: #1, #2` listing the issues it replaces (an issue belongs to
  the lowest-numbered group naming it);
- a `## Done when` list, with a real card for each behavior. The reviewer checks
  each item. Behavior no card needs doesn't belong in the group.

Open groups run in issue order, after defects and before single gaps.
Cards waiting on any covered issue count as
waiting on the group and return together after it lands. Landing closes the
covered issues, except any the unit reports as unfinished; those become ordinary
gaps again. If a group's unit fails, its gaps can be worked one at a time until
the group is resumed (`resumeUnits`) and lands. Keep groups small enough to
review in one PR, and split a larger area into several.

To check that a group is general, hold back a few cards that need it, leave them
out of the issue, and see whether they can be authored afterwards with no more
Engine work.

### Backlog triage

The separate `council4-engine-triage` workflow ranks the open
`Card Support TODO` backlog with cheap read-only agents (`policy.models.triage`,
8 issues per agent). For each issue it decides stale (main already supports it),
duplicate, or valid; whether registered cards hit it; and which queued cards
need it. It searches card indexes it writes to `.cardwork/triage/<run>/`, and
writes `report.md`, `triage.json` and `blockers-plan.json` there.

The cheap pass over-claims: in the first run Terra rejected 61 of Luna's 67
"stale" verdicts and 4 of 24 existing-card defects. So every stale and
existing-card-defect claim is independently re-checked (`policy.models.triage_verify`)
before it counts; unconfirmed stale issues stay open and unconfirmed defects are
ordinary gaps. Apply refuses unverified output. Issues labeled `Parked` or
`Legacy Compiler` never block queued cards.

1. Run it: `{}` (or `{"issues":[...]}` for a subset). No GitHub or queue changes.
2. Review `report.md`.
3. Apply GitHub changes: `{"apply":true,"fromRunId":"<run>"}` labels
   existing-card defects and closes stale/duplicate issues with an evidence
   comment (reopen any that are wrong). No new agents.
4. Record queue blockers in a PR:
   `go run ./cmd/cardqueue -operation record-blockers -owner <you> -plan .cardwork/triage/<run>/blockers-plan.json`.
   These associations inform backlog planning; they are not demonstrated Engine work orders.
5. When an issue is finished or turns out to be wrong, return its guessed cards to
   ordinary selection with
   `go run ./cmd/cardqueue -operation release-blockers -issues 2261,2185 -corpus <pinned corpus>`.
   It releases only triage guesses, never a blocker someone demonstrated by play.
   Landing an Engine unit does this for its own issue and the issues it covers.

Reviews land changes that are strictly better than their base. A finding blocks
only if it is a regression (works on the base, breaks now), an acceptance
failure (the issue's acceptance scenarios or ordinary play with the target cards
don't work), or common-play harm the change introduces (crash, hidden-information
leak, illegal or missing action in ordinary lines). Other gaps in the new
behavior are follow-ups: the reviewer files them as issues (sub-issues of the
unit's gap) labeled `Needs Gameplay Evidence`, lists them under `followUps`,
and approves. A defect already on the
base in behavior the unit doesn't deliver is pre-existing: filed the same way
under `preexisting`, and also labeled `Existing Card Defect` if registered cards hit
it. Both wait for gameplay evidence before they are scheduled. Re-reviews re-evaluate earlier findings under this bar and only report new
blockers the repairs caused. Fixers implement the general approach a finding
names rather than patching its example, and don't widen a change into routes it
doesn't touch. The dashboard shows filed follow-ups and pre-existing defects per
review round. Resumed units are re-reviewed under the current bar before any
fix, with the full fix budget. If current main changed the same code as retained work, the
conflicted files are left with conflict markers and the unit's fixer
(`integration_fix`, retaining the implementation tier) integrates them first, keeping
main's landed behavior. Remaining markers or a blocked integration mark that
unit `integration_failed`; the run continues.

Issues labeled `Needs Split` (triage applies it to large issues) are not
implemented directly: the unit is a split unit (`policy.models.engine.split`)
that proposes ordered sub-issues, which the coordinator files and attaches,
then removes the label. Later units work the sub-issues in order.

A large gap is delivered in slices. An Engine unit lands the first shared piece
that is correct on its own and reports each remaining piece as a gap naming the
same issue or a new linked sub-issue. Such a gap stays scheduled, so the next
unit continues it; a landed unit with no remainder fills the gap. Failing probes
or a design writeup alone are not an Engine result. Each production unit has a
stable ID and one task type:

| Task type | Scope |
| --- | --- |
| `card` | A ready exact-identity family or concrete card implementation, with real card behavior and admission |
| `engine` | A demonstrated shared rules gap, acceptance scenarios and capability evidence; dependent new-card admissions belong to a later card unit |

A card agent may not silently include shared Engine production changes. When it
finds a gap, it returns blocked with the canonical issue number as the gap ID,
and its attempt (including the claimed cards) is retained. If a card unit
changes shared Engine production files anyway, the coordinator records that unit
as blocked with the offending files and continues the run (since policy 1.10.0;
earlier versions stopped the whole run); Go tests, `testdata/`
fixtures and Markdown are not Engine production files. Card source records
belong in a `// Source review:` comment in the card's behavioral test file; raw
retrieved responses stay untracked under the unit's `.cardwork/`.
The next unit then
selects that Engine gap. After the Engine unit lands, batch preparation can
include the previously blocked cards; the coordinator reassesses queue-blocked
members with the landed commit as evidence before saving the new batch.
If `cardqueue` rejects a selector's batch plan, or the selector returns an
invalid task (for example an Engine task without a `gap-<issue>` id, since
policy 1.26.1), that unit is recorded as `claim_failed` with the reason and the
run continues; a second rejection in a row stops the run.
Since policy 1.29.2 the coordinator rebuilds a selector's batch plan from the
live queue view: every record's Oracle ID and printing come from the queue card with
that exact name (an exact Oracle ID match wins; ambiguous or unknown names fail
the unit), and text after the plan's JSON object is ignored. Selector agents
corrupted hand-copied IDs often enough to fail a third of card units.
Since policy 1.29.0 a card batch is not all-or-nothing. A worker whose cards
partly hit genuine Engine gaps registers the finished cards, leaves each
affected card unregistered with a failing probe, and returns `complete` with
`blockedCards` (Oracle ID, canonical gap issue, observed missing behavior).
Validation previews settlement without clearing claims. Once each named scenario
passes, `cardqueue -operation settle` admits the registered
members and moves the others out of the batch as ordinary blocked cards on
their gap, ready for reassessment once it lands. Workers return `blocked` only
when no card in the batch can be completed.
Agents start in the coordinator checkout, which must never change; workers
are told to run every command from their unit worktree and edit only by
absolute paths there. Any coordinator edit still stops the run.
An exhausted saved batch is a reason to prepare the next bounded batch, not a
reason to restart strategy research.
For a card unit the coordinator uses the exact saved batch ID, or the selector's
bounded reviewed plan in the existing `add-reviewed-batch` format. The deterministic
coordinator saves that plan if needed and claims the whole batch **before**
launching the card worker. The worker receives confirmed owner/identity evidence
and never waits for a separate claim message or edits the saved queue itself.
After complete implementation, the coordinator runs checked registry/source
admission through `cardqueue verify` before validation/review. Failed or partial
admission cannot become a successful unit.
Landing also rejects unfinished queue claims and separates newly verified
uninstalled identities from verification/migration of existing installed support.
Engine units cannot quietly include new card admissions in their cost account.

Each model call has a unique durable label:

```text
card/08-scry-interaction/unit-0/implementation/0
card/08-scry-interaction/unit-0/review/0
card/08-scry-interaction/unit-0/review_fix/1
card/08-scry-interaction/unit-0/re_review/1
card/08-scry-interaction/unit-0/ci_fix/1
card/08-scry-interaction/unit-0/ci_review/1
card/08-scry-interaction/unit-0/integration_review/1
engine/3313/unit-1/implementation/0
engine/3313/unit-1/review/0
```

The unit index distinguishes retrying the same family after an Engine change
from its earlier failed attempt. Policy versions before 1.2.0 did not record
this dimension and can combine repeated task/stage rows; their native totals
remain valid, but the missing unit attribution is not retroactively invented.

`validation_fix` is distinct from `review_fix` and `ci_fix`. CI and local-test elapsed time are deterministic
stages, not falsely attributed as model active time or AIC. A new
independent reviewer is used for re-review; repeated identical workflow calls
are memoized by the runtime rather than spawning accidental duplicates.

Engine units always get independent review. Card units cannot change shared
Engine code, so since policy 1.26.0 `cardReview` is `never`: each card needs
one named scenario playing its own text, and shared-operation edge cases are
tested once with the operation. `risk` reviews units the selection or
implementation flags, and `always` reviews every card unit.
The workflow does not treat model approval, strings in Verification, or passing
constructor assertions as sufficient proof of correctness.

### Agents and their tools

Since policy 1.39.0 every production agent is one of three repository agents in
[`.github/agents`](../.github/agents) with an explicit tool list:

| Agent | Stages | Edit tools | Can file issues |
| --- | --- | --- | --- |
| `council4-selector` | selection, comparison, issue splits | no | no |
| `council4-author` | implementation, probes and repairs | yes | yes |
| `council4-reviewer` | every review | no | yes |

All three have a shell, so a missing edit tool is not a sandbox; the coordinator
still rejects changes made by selectors and reviewers. In a trial, a restricted
agent started with about 9,000 input tokens instead of 47,000. These agents do
**not** receive the repository instructions automatically, so the author and
reviewer are told to read them first. Do not set `disable-model-invocation`: it
also stops workflows from starting an agent. Each run reloads the agents and
stops before spending credits if one is missing. Their definitions are part of
the workflow revision.

### Adaptive model routing

Policy 1.36.0 uses the existing card worker's `blockedCards[].facts`, not
another classifier call. The coordinator still requires a demonstrated blocker
and exact claim before scheduling any Engine work. It combines **all** current
handoffs for an issue; the worker never chooses the model.

| Evidence | Initial implementation |
| --- | --- |
| Routine card authoring | Luna |
| Simple: admission only, with a named passing runtime test cited in every handoff | Luna |
| Moderate: extend one established mechanism without changing shared semantics | Terra |
| Complex: new or interacting mechanisms, or changes to timing, identity, payment, replacement, hidden information or persistent state | Sol |
| Unknown: missing or ambiguous facts, old handoffs or a registered defect | Sol |

`scope` is `admission`, `extension`, `new` or `unknown`. `mechanisms` names
what needs changing; `changes` lists affected semantics, not mechanics merely
exercised by the card. `passingRuntimeTest` names the executed probe in
`evidence`, or is empty without proof. This is routing evidence, never admission.
The Engine worker must still reproduce the problem on current main.

For Engine work, the first repair and repairs of new findings use the original
complexity-based tier. A behavioral finding that survives an attempted review
repair can move up one tier, never above Sol. A failing test by itself does not
raise the Engine tier. An independent Terra agent reviews and re-reviews.
Only conflicting, cited interpretations of the same rules finding can route
one re-review to Astra; still-unresolved findings alone do not. This replaces
the ordinary re-review, rather than adding a second call. Resumed work uses the
normal complexity tier, not the most expensive tier from its prior run.

Card behavioral repairs still move Luna → Terra within their existing budget.
Mechanical CI repairs use Luna, returning to the original implementer if
another mechanical CI round is configured. Infrastructure reruns do not call
a fixer.

Failed tests trigger bounded `validation_fix` work. Since policy 1.28.1 a fixer
that reports `blocked` does not end the unit by itself: validation reruns, and
if it passes the unit continues as complete (a fixer can repair the failure yet
misattribute what remains). A lost `gh pr merge` response counts as merged only
when GitHub shows that exact head merged. Since policy 1.29.1 an integration or
CI review that does not approve fails only its unit (`landing_rejected`); the PR
stays open with the findings and the run continues. Since policy 1.39.0 a review
that returns nothing (for example, stopped by a provider's content filter) is
asked once more of `models.engine.review_fallback`, a different provider's model.
If that also returns nothing, the unit is retained for `resumeUnits`. Other
null/invalid agent responses and reviewer edits to the submission fail closed.

The Engine author and independent reviewer share a pinned checklist built from
the selected issue's acceptance text, demonstrated card behavior and affected
rules risks. Review completes the whole checklist before returning findings.
It gives concrete evidence per behavior, and accounts for earlier findings
using stable IDs, including reopened regressions. Unverified acceptance and
silently dropped findings cannot approve. Gaps carry forward unless a repair
lists them in `resolvedGaps`.

Engine units have two normal repair rounds. They can earn up to two more
when the latest review verifies a fix and every remaining blocker is distinct
and new, not a regression. The coordinator stops sooner if the same finding
survives two attempts or a repair changes nothing without providing conflicting
rules evidence. A 400 observed-AIC ceiling stops the Engine validation/review
cycle before another paid call; it is checked between calls and cannot prevent
an in-flight call from taking the unit over the ceiling. Card units still get
one review repair. Stopped drafts and evidence are retained; nothing is
admitted without satisfying the delivery gates. The existing remainder rule
for Engine units without a card handoff or registered defect still applies
only when all remaining findings are new and the acceptance checklist passes.

## See time, AIC and model

The app's **Workflows** view shows named phases, live agents, active time,
requested/resolved model and aggregate AIC. The extension also writes:

Each run also mirrors `state.json` and `report.json` to
`<git common dir>/council4-production/runs/<run-id>/`, so selection history and
the dashboard survive when the session worktree that ran it is removed. When an
Engine unit lands, the workflow closes its issue (unless it reported a remainder
on the same issue, which it comments on the issue instead) and closes a split parent once all its sub-issues are closed
and the landing reported no remainder on the parent.

| File under `.cardwork/workflows/<run-id>/` | Purpose |
| --- | --- |
| `state.json` | Pinned code/policy revision, stage identities, every review round's verdict and findings, task outcomes, PRs and verified merge commits |
| `usage.jsonl` | Sanitized authoritative usage receipts keyed by source-session/sequence and agent ID; no prompts or model reasoning |
| `report.json` | Per-task-type/task/stage/model AIC and agent time, outcomes, native totals and reconciliation |
| `report.md` | Readable task/stage/model table, landed/blocked outcomes and each unit's review findings, suitable for the app's editor panel |

Unexpected undelivered units are logged as they stop and summarized at the end
of the run. The report and dashboard put **Needs attention** above the detailed
results, sorted by attributable AIC, with the stop reason, remaining findings
and recovery information. Demonstrated card-to-Engine handoffs are counted
separately. The report tracks unsuccessful spend, first-review approvals and
findings, verified repair results by model and attempt, Astra spend and
delivery, and resume outcomes. The dashboard removes verified recoveries from
the active attention list; an unrecovered draft is not assumed abandoned.
| `costs.csv` | Copyable task/stage/model credit and active-time rows |
| `validation-*.json` | Actual deterministic check results |

**Run AIC** is the native workflow-wide bill, including its subagent subtree.
For stage-level accounting the extension joins actual usage receipts to workflow
agent IDs and durable task labels. It counts each accounting receipt once,
even after replay, and attributes unexpected descendants to their direct stage.
Agents are instructed not to spawn descendants.

Requested and resolved models are both retained; receipt model identifies
actual billed calls. `nanoAiu / 1e9` is AIC, **not USD**. Missing/delayed receipts
remain explicitly incomplete/unallocated rather than becoming guessed costs
or zero-cost successes. `runtimeNanoAiu` is the authoritative total even when
the local itemization is incomplete. A local process crash can lose live receipt
delivery; report refresh cannot invent those missing receipts.

Agent `activeMs` comes from the runtime. Stage timestamps represent elapsed
stage time, which may include a pause/retry interval; run active time excludes
time paused by the runtime. These are not interchangeable and concurrent agent
time would not equal wall time. AIC excludes this outer setup/coordinator chat,
CI compute, and non-model shell cost. Do not omit those from a full business-cost
estimate or pretend they belong to a particular model.

For a live overview of every run in every council4 worktree, run the local
dashboard and open <http://localhost:8765>:

```sh
go run ./cmd/productiondash
```

It reads each run's `state.json` and `report.json`, refreshes every 5 seconds,
and shows totals by task type, stage and model plus each run's units, PRs,
cards, gaps, review findings, costs and stage timeline. The Units table shows
the predicted complexity, reason, initial model and escalation history.
Unit AIC sums all charges indexed to that unit, including selection, repairs
and reviews. AIC / landed unit divides total run spend (including failures)
by landed units, not cards. Unreconciled or unassignable costs show a dash.
Earlier runs have no inferred model routes. Runs before policy 1.10.0
saved only a rejected unit's final review verdict. Runs record a final outcome since
these changes; older runs, or runs whose workflow process died, show
`unknown` once their ledger stops updating.

Its **All workflow runs** table lists every run of every repository workflow,
with status, phase, wall time and AIC by model. Workflows other than production
are wrapped by [`record.mjs`](../.github/extensions/council4-production/record.mjs),
which writes `.cardwork/runs/<run>/run.json` (mirrored to
`<git common dir>/council4-production/workflow-runs/`) at each phase and on
finish. Triage runs from before those records are reconstructed from their
`.cardwork/triage/<run>/` files. A running run's AIC is marked `obs` when it is
the sum of usage receipts so far rather than the native total.

Its collapsible **Start a workflow** section lists the workflows the extension
registers, their arguments and example prompts with copy buttons; paste one into
a new Interactive session after replacing any `<placeholder>`. The list and
examples come from
[`catalog.mjs`](../.github/extensions/council4-production/catalog.mjs), which
`extension.mjs` also registers from, so add new workflows and examples there.

The workflow writes snapshots after stages. Once it settles, ask:

> Run `council4-production-report` with runId `<the-production-run-id>`.

This reads the owning session's native run detail, includes any settled native
totals, and refreshes the report. Reports are session-scoped observations; another
session can read saved JSON but cannot query this session's native run history.

Compare persisted runs without another model:

```sh
node .github/extensions/council4-production/report.mjs
```

The output includes workflow/policy revisions, all stages and failed attempts,
not just accepted cards. No reports are committed automatically.

## Tune without rewriting history

Edit [`policy.json`](../.github/extensions/council4-production/policy.json):

- Every agent has explicit `model`, `reasoningEffort` and `contextTier`
  settings; nothing inherits the starting session's choices, and the policy is
  rejected if any is missing.
- Selection uses `gpt-6-luna`. Tune the implementation, card escalation,
  review, dispute adjudication and mechanical CI slots under `models`. Engine `simple`
  and `moderate` are the lower tiers; `implementation` is the complex and
  unknown fallback. See [adaptive model routing](#adaptive-model-routing).
- Risk-based versus always-on card review, bounded local/review/CI repair rounds, and affected
  package validation.

Keep task/phase labels stable. Bump the policy version when changing policy;
every run also records a hash of executable workflow code and policy. Tune between
runs, validate with `node --test .github/extensions/council4-production/workflow.test.mjs`,
review/commit the change, then reload the extension. No corpus rebuild or lint
is required.

Reviewed file fingerprints use framed paths, executable state and actual file
bytes (or deletion), independent of staging and rename detection. Staging a
new source/test file must not masquerade as a post-review content change.
Only pending edits to reviewed paths are staged; already-staged deletions
(including the old path of a rename) stay in the reviewed tree without being
staged again. The final Git tree is checked separately before commit. Policy 1.2.0 includes
regressions for this failure and deterministic claim/admission handoffs after
the first production run exposed both.

Policy 1.3.0 adds the bounded check-registration wait so a newly opened PR
does not immediately pause merely because GitHub has not registered its CI yet.
This does not repair Copilot extension-provider disconnects. Avoid editing,
reloading or enabling/disabling the owning extension during a live run.

Policy 1.24.0 reads failed-check evidence per job, with annotations. A
missing log or a still-running sibling job no longer crashes the run.
GitHub-hosted failures cannot be repaired by changing code, so they never go to
the CI fixer. These are a lost runner, a runner shutdown or a full disk. The
workflow waits for sibling jobs to finish. If a sibling reports a real failure,
the normal CI fix runs. Otherwise it reruns only the failed jobs, up to
`ciInfrastructureReruns` times per head, and then reports `ci_failed`. A
billing failure pauses the run as `ci_blocked`. After fixing billing, resume the
run to rerun the blocked jobs.
An interrupted provider is a stopped run, not background progress; preserve
its journal, work, billing and lock ownership before choosing recovery.
The Oracle compiler and source renderer are retired. Engine units validate the
configured behavioral packages; there is no renderer drift check or generated
type table to refresh. Existing card definitions and frozen legacy gameplay
fixtures remain ordinary Go code.

Resuming reuses completed durable steps and agent calls. **Changing code/policy
does not retroactively change a paused run**: the workflow rejects a mismatched
revision instead of silently replaying old results under new meanings. Restore
the old revision to resume that run, or start a new one and reconcile preserved
work first. Git publication is idempotent across a crash after commit/push:
only the previously prepared reviewed tree may be recovered. Integration merge
and reviewed CI-commit intents are recorded before Git mutation; interruption
recovery verifies their exact parents/tree before continuing. An existing PR is
reused, never duplicated, and an already merged PR is checked against remote main.

The definition is versioned in the repository and can improve alongside
production. It is not another Oracle compiler or an autonomous guarantee of
correctness. A run still honors its requested unit limit and safety stops. If
the permitted queue has no actionable work but cards remain, the run records
why it stopped as `partial`, not as corpus completion.

References: [Dynamic Workflows](https://docs.github.com/en/copilot/concepts/agent-capabilities/agent-powered-workflows-and-operations/dynamic-workflows),
[using and monitoring workflows](https://docs.github.com/en/copilot/how-tos/use-copilot-agents/use-dynamic-workflows).
