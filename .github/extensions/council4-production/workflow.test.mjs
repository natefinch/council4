import test from "node:test";
import assert from "node:assert/strict";
import { readFile, mkdtemp, writeFile, mkdir, rm, chmod, rename, utimes, symlink } from "node:fs/promises";
import { productionCache, pruneCache, guardStorage } from "./storage.mjs";
import os from "node:os";
import path from "node:path";
import { closeLandedIssue, deferredRemainder, sharedRunsDirectory, reviewBar, splitPrompt, preexistingRule, tryClaim, claimFailure, defaultCorpusPath, executeUnit, proveResume, carryGaps, canRemoveLandedWorktree, retainedUnit, prepareResume, checkArgs, checkPolicy, checkSelection, selectionProblem, assertCardBoundary, cardBoundaryOutcome, admissions, runProduction, productionResult } from "./workflow.mjs";
import { git, changes, stageReviewedTree, unresolvedConflicts, land, checkProtection, checkCoordinator, removeLandedWorktree, seedFromRetained } from "./git.mjs";
import { assessChecks, classifyInfrastructure, pullRequestAPI } from "./pull-request.mjs";
import { prepareCardBatch, verifyCardBatch, normalizeBatchPlan } from "./queue.mjs";
import { checkAgents, predictRoute, productionAgents, stageAgent, stageRoute } from "./routing.mjs";
import { engineAcceptance } from "./review.mjs";
import { rankTriage, chunk } from "./triage.mjs";
import { chooseWork, knownGaps, gapTask, batchTask, followupTask, followupOutcomes, issueNumber, engineIssue, planFromSelection, selectorPacket, openBlockers, triageOffers, rankOffers, triagePlan, nextPlanned, engineGroups, probeChoice, probeTask } from "./selection.mjs";
import { workSchemaFor, askReviewer, recheckGaps, finishedIssues, requestedCardTask, canPrepareNext, earlyWorkspace, adoptEarly, clearLeftover, retiredDrafts, settleFamilies, alreadyValidated,
  scenarioReferences, namedScenarioCheck, packetLegality, runProbe } from "./workflow.mjs";
import { earlierUnits, issueStates, reproducedDefects } from "./workflow.mjs";
import { engineYield } from "./telemetry.mjs";
import { attentionUnits, observeUsage, readReceipts, summarize, writeReport, reviewHistory } from "./telemetry.mjs";

const policy = JSON.parse(await readFile(new URL("./policy.json", import.meta.url)));
const complete = { status: "complete", reviewRequired: false, evidence: ["actual test"], gaps: [] };

function fixture(overrides = {}) {
  const calls = [];
  const setup = {
    task: { taskType: "engine", id: "3312", reviewRequired: false },
    policy, calls,
    stage: async phase => { calls.push(phase); return complete; },
    validate: async () => { calls.push("validate"); return { ok: true }; },
    snapshot: async () => ({ digest: "fixed", files: ["mtg/rules/scry.go"] }),
    review: async round => { calls.push(`review-${round}`); return { verdict: "approve", findings: [] }; },
    publish: async () => { calls.push("prepare"); return { tree: "reviewed" }; },
    ...overrides,
  };
  return setup;
}

test("Engine review is mandatory; cards follow tunable risk policy", async () => {
  const engine = fixture();
  assert.equal((await executeUnit(engine)).status, "accepted");
  assert.deepEqual(engine.calls, ["implementation", "validate", "review-0", "prepare"]);
  const card = fixture({ task: { taskType: "card", reviewRequired: false } });
  assert.equal((await executeUnit(card)).status, "accepted");
  assert.deepEqual(card.calls, ["implementation", "validate", "prepare"]);
  // Card units cannot change Engine code; under "never" a flagged card is still unreviewed.
  const flagged = (cardReview, reviewRequired) => fixture({ policy: { ...policy, cardReview },
    task: { taskType: "card", reviewRequired }, stage: async () => ({ ...complete, reviewRequired }) });
  const never = flagged("never", true);
  await executeUnit(never);
  assert.ok(!never.calls.includes("review-0"));
  const risk = flagged("risk", true);
  await executeUnit(risk);
  assert.ok(risk.calls.includes("review-0"));
  const always = flagged("always", false);
  await executeUnit(always);
  assert.ok(always.calls.includes("review-0"));
});

test("Review fixes are separate work and require validation and re-review", async () => {
  const f = fixture();
  f.review = async round => {
    f.calls.push(`review-${round}`);
    return { verdict: round ? "approve" : "changes_needed", findings: round ? [] : ["wrong controller"] };
  };
  assert.equal((await executeUnit(f)).status, "accepted");
  assert.deepEqual(f.calls, ["implementation", "validate", "review-0", "review_fix", "validate", "review-1", "prepare"]);
});

test("A final re-review with only [new] findings lands them as a remainder on the Engine issue", async () => {
  const verdicts = { 0: ["missing route"], 1: ["[unresolved] route"], 2: ["[new] bound IDs", "[NEW] text"] };
  const engine = { taskType: "engine", id: "gap-3347", issue: 3347 };
  const run = (task, last) => {
    const f = fixture({ task });
    f.stage = async phase => { f.calls.push(phase); return { ...complete, gaps: [{ id: "#9", description: "other" }] }; };
    f.review = async round => {
      f.calls.push(`review-${round}`);
      return { verdict: "changes_needed", findings: round === 2 ? last : verdicts[round] };
    };
    return f;
  };
  const landed = await executeUnit(run(engine, verdicts[2]));
  assert.equal(landed.status, "accepted");
  assert.deepEqual(landed.deferredFindings, verdicts[2]);
  assert.deepEqual(landed.result.gaps, [{ id: "#9", description: "other" },
    { id: "#3347", description: "Final re-review findings deferred to this issue: [new] bound IDs | [NEW] text" }]);
  // Unresolved or regression findings, card units and issue-less units still reject.
  for (const [task, last] of [[engine, ["[new] a", "[regression] b"]], [engine, ["[unresolved] a"]],
    [{ ...engine, issue: undefined }, verdicts[2]]]) {
    const outcome = await executeUnit(run(task, last));
    assert.equal(outcome.status, "review_rejected");
    assert.equal(outcome.deferredFindings, undefined);
  }
  const card = run({ taskType: "card", id: "c", issue: 5, reviewRequired: true }, verdicts[2]);
  card.policy = { ...policy, cardReview: "always" };
  card.review = async round => ({ verdict: "changes_needed", findings: round ? ["[new] x"] : ["y"] });
  assert.equal((await executeUnit(card)).status, "review_rejected");
  // A first review is never final, even with no repair budget.
  const first = run(engine, verdicts[2]);
  first.policy = { ...policy, reviewFixRounds: { ...policy.reviewFixRounds, engine: 0 } };
  first.review = async () => ({ verdict: "changes_needed", findings: ["[new] x"] });
  assert.equal((await executeUnit(first)).status, "review_rejected");
  assert.equal(deferredRemainder(engine, { verdict: "blocked", findings: ["[new] x"] }), null);
});

test("Resumed units are re-reviewed under the current bar first, with the full fix budget", async () => {
  const calls = [], fixes = [], reviews = [];
  const earlier = [{ round: 0, verdict: "changes_needed", findings: ["first"] }];
  const resumeFixture = verdicts => {
    const f = fixture({
      stage: async (phase, round, feedback) => {
        calls.push(`${phase}-${round}`);
        fixes.push(feedback);
        return { ...complete, summary: `fix ${round}`, gaps: [] };
      },
      review: async (round, _result, _snapshot, history) => {
        calls.push(`review-${round}`);
        reviews.push(history);
        return verdicts(round);
      },
      resume: { history: earlier, verdict: { verdict: "changes_needed", findings: ["final"] },
        result: { ...complete, gaps: [{ id: "#3333", description: "cascade trigger" }] } },
    });
    f.calls = calls;
    f.validate = async () => { calls.push("validate"); return { ok: true }; };
    return f;
  };
  const rejected = await executeUnit(resumeFixture(round => ({ verdict: "changes_needed", findings: [`still ${round}`] })));
  assert.equal(rejected.status, "review_rejected");
  assert.deepEqual(calls, ["validate", "review-0", "review_fix-1", "validate", "review-1", "review_fix-2", "validate", "review-2"]);
  assert.deepEqual(reviews[0], [...earlier, { round: 1, verdict: "changes_needed", findings: ["final"] }]);
  assert.deepEqual(fixes[0].findings, ["still 0"]);
  assert.deepEqual(rejected.result.gaps, [{ id: "#3333", description: "cascade trigger" }]);
  calls.length = 0;
  // Earlier findings that are now follow-ups no longer block: no fix is paid for.
  const approved = await executeUnit(resumeFixture(() => ({ verdict: "approve", findings: [], followUps: [{ issue: 9, description: "edge" }] })));
  assert.equal(approved.status, "accepted");
  assert.deepEqual(calls, ["validate", "review-0"]);
});

test("A fixer's blocked claim is rechecked: passing validation continues, failing validation blocks", async () => {
  const outcomes = [{ ok: false, error: "absent identity" }, { ok: true }];
  const blocked = { ...complete, status: "blocked", summary: "queue typo", gaps: [{ id: "queue-typo", description: "not mine" }] };
  const f = fixture({ task: { taskType: "card", id: "batch", reviewRequired: false } });
  f.validate = async key => { f.calls.push(`validate:${key}`); return outcomes.shift(); };
  f.stage = async phase => { f.calls.push(phase); return phase === "validation_fix" ? blocked : complete; };
  const accepted = await executeUnit(f);
  assert.equal(accepted.status, "accepted");
  assert.equal(accepted.result.status, "complete");
  assert.deepEqual(f.calls, ["implementation", "validate:initial-0", "validation_fix", "validate:blocked-check-1", "prepare"]);
  const g = fixture({ task: { taskType: "card", id: "batch", reviewRequired: false } });
  g.validate = async () => ({ ok: false, error: "still failing" });
  g.stage = async phase => phase === "validation_fix" ? blocked : complete;
  const still = await executeUnit(g);
  assert.equal(still.status, "blocked");
  assert.equal(still.validation.error, "still failing");
});

test("Validation-failed drafts retry validation before review without reimplementation", async () => {
  const result = { ...complete, gaps: [{ id: "#3333", description: "remaining route" }] };
  const f = fixture({ resume: { result, history: [] } });
  f.stage = async () => assert.fail("Passing retained work should not be reimplemented or repaired");
  f.review = async (round, submission, _snapshot, history) => {
    f.calls.push(`review-${round}`);
    assert.deepEqual(submission, result);
    assert.deepEqual(history, []);
    return { verdict: "approve", findings: [] };
  };
  assert.equal((await executeUnit(f)).status, "accepted");
  assert.deepEqual(f.calls, ["validate", "review-0", "prepare"]);
});

test("Resumed validation failures use current failures and bounded repairs, preserving review history", async () => {
  const history = [{ round: 0, verdict: "changes_needed", findings: ["earlier finding"] }];
  const gap = { id: "#3333", description: "remaining route" };
  for (const repaired of [true, false]) {
    const f = fixture({ resume: { result: { ...complete, gaps: [gap] }, history } });
    const failure = { ok: false, error: "current validation failure" };
    let attempts = 0;
    f.validate = async () => {
      f.calls.push("validate");
      return attempts++ && repaired ? { ok: true } : failure;
    };
    f.stage = async (phase, round, feedback) => {
      f.calls.push(phase);
      assert.equal(phase, "validation_fix");
      assert.equal(round, 1);
      assert.deepEqual(feedback, failure);
      return { ...complete, summary: "repaired retained draft" };
    };
    f.review = async (round, submission, _snapshot, earlier) => {
      f.calls.push(`review-${round}`);
      assert.equal(submission.summary, "repaired retained draft");
      assert.deepEqual(submission.gaps, [gap]);
      assert.deepEqual(earlier, history);
      return { verdict: "approve", findings: [] };
    };
    const outcome = await executeUnit(f);
    assert.equal(outcome.status, repaired ? "accepted" : "validation_failed");
    assert.deepEqual(f.calls, repaired
      ? ["validate", "validation_fix", "validate", "review-0", "prepare"]
      : ["validate", "validation_fix", "validate"]);
    assert.deepEqual(history, [{ round: 0, verdict: "changes_needed", findings: ["earlier finding"] }]);
  }
});

test("Resumed drafts cannot skip independent review or use incomplete implementation results", async () => {
  const f = fixture({
    resume: { result: complete, history: [] },
    policy: { ...policy, reviewFixRounds: { ...policy.reviewFixRounds, engine: 0 } },
  });
  f.review = async () => {
    f.calls.push("review");
    return { verdict: "changes_needed", findings: ["retained defect"] };
  };
  assert.equal((await executeUnit(f)).status, "review_rejected");
  assert.deepEqual(f.calls, ["validate", "review"]);
  for (const result of [null, { ...complete, status: "blocked" }, { ...complete, evidence: [] }]) {
    const incomplete = fixture({ resume: { result, history: [] } });
    assert.notEqual((await executeUnit(incomplete)).status, "accepted");
    assert.deepEqual(incomplete.calls, []);
  }
});

test("An empty resumed Engine patch requires current evidence for the task and every retained finding; it never lands", async () => {
  const resume = { result: complete, history: [{ findings: ["hidden source text"] }],
    verdict: { verdict: "changes_needed", findings: ["lost binding"] } };
  for (const status of ["already_supported", "blocked"]) {
    const f = fixture({ resume, snapshot: async () => ({ digest: "clean", files: [] }),
      verifyResume: async (result, history) => {
        assert.deepEqual(result, complete);
        assert.deepEqual(history.flatMap(r => r.findings), ["hidden source text", "lost binding"]);
        return { status, result: { status, evidence: ["fresh probe on main"] } };
      } });
    const outcome = await executeUnit(f);
    assert.equal(outcome.status, status);
    assert.deepEqual(f.calls, ["validate"]);
  }
  const fresh = fixture({ snapshot: async () => ({ digest: "clean", files: [] }) });
  assert.equal((await executeUnit(fresh)).status, "evidence_missing");
});

test("Resumed proof requires executed named scenarios, not a green package or a partial mapping", async () => {
  const requirements = ["public bindings", "lost dash binding"], pkg = "./mtg/rules", name = "TestObservationDashReturnBindsDashedPermanent";
  const probes = requirements.map((behavior, requirement) => ({ requirement, pkg, test: name, behavior }));
  const verify = (claims, run) => proveResume(requirements, { probes: claims }, [pkg], "main-sha", run);
  const pass = JSON.stringify({ Action: "pass", Test: name });
  let executions = 0;
  const result = await verify(probes, async args => {
    executions++;
    assert.deepEqual(args, ["test", "-json", "-count=1", "-run", `^${name}$`, pkg]);
    return pass;
  });
  assert.equal(executions, 1);
  assert.equal(result.evidence.length, 2);
  for (const claims of [probes.slice(1), [probes[0], { ...probes[1], test: ".*" }]]) {
    assert.ok((await verify(claims, async () => pass)).reason);
  }
  for (const log of [JSON.stringify({ Action: "pass" }), JSON.stringify({ Action: "skip", Test: name }),
    `${JSON.stringify({ Action: "skip", Test: `${name}/source-left` })}\n${pass}`]) {
    assert.ok((await verify(probes, async () => log)).reason);
  }
  const failed = await verify(probes, async () => { throw new Error("bound ID absent", { cause: { code: 1 } }); });
  assert.equal(failed.reason, "bound ID absent");
});

test("Re-reviews and fixes see earlier rounds, and repairs keep earlier gaps", async () => {
  const reviews = [], fixes = [];
  const gap = (id, description = id) => ({ id, description });
  const f = fixture({
    stage: async (phase, round, feedback) => {
      if (phase === "implementation") return { ...complete, gaps: [gap("#1"), gap("#2")] };
      fixes.push(feedback);
      return round === 1
        ? { ...complete, summary: "fixed controller", gaps: [] }
        : { ...complete, summary: "fixed zone", gaps: [gap("#2", "narrower"), gap("#3")], resolvedGaps: ["#1"] };
    },
    review: async (round, _result, _snapshot, history) => {
      reviews.push(history);
      return round < 2 ? { verdict: "changes_needed", findings: [`finding ${round}`] } : { verdict: "approve", findings: [] };
    },
  });
  const outcome = await executeUnit(f);
  assert.equal(outcome.status, "accepted");
  assert.deepEqual(reviews, [
    [],
    [{ round: 0, verdict: "changes_needed", findings: ["finding 0"], preexisting: [], followUps: [], response: "fixed controller" }],
    [{ round: 0, verdict: "changes_needed", findings: ["finding 0"], preexisting: [], followUps: [], response: "fixed controller" },
      { round: 1, verdict: "changes_needed", findings: ["finding 1"], preexisting: [], followUps: [], response: "fixed zone" }],
  ]);
  assert.deepEqual(fixes, [
    { findings: ["finding 0"], earlierRounds: [] },
    { findings: ["finding 1"], earlierRounds: [{ round: 0, verdict: "changes_needed", findings: ["finding 0"], preexisting: [], followUps: [], response: "fixed controller" }] },
  ]);
  assert.deepEqual(outcome.result.gaps, [gap("#2", "narrower"), gap("#3")]);
  assert.deepEqual(carryGaps({ gaps: [gap("#1")] }, { status: "blocked", gaps: [] }).gaps, [gap("#1")]);
  assert.equal(carryGaps({ gaps: [gap("#1")] }, null), null);
});

test("Production trims only stale Go entries in its own cache, without following links", async t => {
  const root = await mkdtemp(path.join(os.tmpdir(), "c4-cache-"));
  t.after(() => rm(root, { recursive: true, force: true }));
  const cache = await productionCache(root);
  const shard = path.join(cache, "ab");
  await mkdir(shard);
  const stem = path.join(shard, "ab".repeat(32));
  const old = `${stem}-d`, recent = `${stem}-a`, unrelated = `${stem}-note`;
  const external = path.join(root, "cd".repeat(32) + "-d");
  const now = Date.now(), stale = new Date(now - 91 * 60_000);
  for (const file of [old, recent, unrelated, external]) {
    await writeFile(file, "data");
    if (file !== recent) await utimes(file, stale, stale);
  }
  await symlink(root, path.join(cache, "cd"), "junction");
  assert.equal(await pruneCache(cache, now), 4);
  await assert.rejects(readFile(old), { code: "ENOENT" });
  for (const file of [recent, unrelated, external]) assert.equal(await readFile(file, "utf8"), "data");
  assert.equal(await pruneCache(cache, now), 0);
});

test("Go run cache entries age by directory and pruning never descends into unexpected contents", async t => {
  const root = await mkdtemp(path.join(os.tmpdir(), "c4-executables-"));
  t.after(() => rm(root, { recursive: true, force: true }));
  const cache = await productionCache(root);
  const now = Date.now(), stale = new Date(now - 91 * 60_000);
  const entry = async (digit, suffix = "d") => {
    const dir = path.join(cache, "ab", `ab${digit.repeat(62)}-${suffix}`);
    await mkdir(dir, { recursive: true });
    return dir;
  };
  const old = await entry("1"), used = await entry("2"), extra = await entry("3");
  const action = await entry("4", "a"), linked = await entry("5"), nested = await entry("6");
  const name = process.platform === "win32" ? "cardqueue.exe" : "cardqueue";
  for (const dir of [old, used, extra, action]) {
    await writeFile(path.join(dir, name), "binary", { mode: 0o755 });
  }
  await utimes(path.join(used, name), stale, stale);
  await writeFile(path.join(extra, "note"), "unrelated");
  await symlink(used, path.join(linked, "link"), "junction");
  await mkdir(path.join(nested, "subdir"));
  for (const dir of [old, extra, action, linked, nested]) await utimes(dir, stale, stale);
  assert.equal(await pruneCache(cache, now), 6);
  await assert.rejects(readFile(path.join(old, name)), { code: "ENOENT" });
  await mkdir(old); // The empty wrapper must not remain as an invalid cache hit.
  for (const dir of [used, extra, action, path.join(linked, "link")]) {
    assert.equal(await readFile(path.join(dir, name), "utf8"), "binary");
  }
  assert.equal(await readFile(path.join(extra, "note"), "utf8"), "unrelated");
  await assert.rejects(mkdir(path.join(nested, "subdir")), { code: "EEXIST" });
});

test("Disk pressure checkpoints before a pause, rechecks on resume and never consumes a unit", async () => {
  const state = { units: [{ index: 0, status: "landed" }] }, saved = [], pauses = [];
  const low = { dir: "/cache", free: 1, reserve: 12 };
  const ctx = { log() {}, pause: async key => {
    assert.deepEqual(saved.at(-1).lowSpace, { ...low, index: 1 });
    pauses.push(key);
  } };
  await guardStorage(ctx, state, async () => saved.push(structuredClone(state)), 1,
    async () => pauses.length < 2 ? low : null);
  assert.deepEqual(pauses, ["low-space-v1-1-0", "low-space-v1-1-1"]);
  assert.deepEqual(state, { units: [{ index: 0, status: "landed" }] });
});

test("The corpus defaults to the shared pinned cache location", () => {
  const sha = "6da9ced0";
  assert.equal(defaultCorpusPath(sha, {}, "darwin", "/Users/me"), "/Users/me/Library/Caches/council4/pinned/6da9ced0.json");
  assert.equal(defaultCorpusPath(sha, {}, "linux", "/home/me"), "/home/me/.cache/council4/pinned/6da9ced0.json");
  assert.equal(defaultCorpusPath(sha, { XDG_CACHE_HOME: "/xdg" }, "linux", "/home/me"), "/xdg/council4/pinned/6da9ced0.json");
  assert.equal(defaultCorpusPath(sha, { COUNCIL4_ORACLE_CARDS: "/mine.json" }, "darwin", "/Users/me"), "/mine.json");
  assert.throws(() => defaultCorpusPath(sha, {}, "win32", "C:/Users/me"), /user cache directory/);
});

test("Every agent's model settings must be explicit", () => {
  assert.doesNotThrow(() => checkPolicy(policy));
  assert.equal(policy.models.engine.implementation.model, "gpt-6.2-sol");
  const broken = mutate => { const copy = structuredClone(policy); mutate(copy.models); return copy; };
  for (const copy of [
    broken(models => { models.selection = null; }),
    broken(models => { models.engine.review = null; }),
    broken(models => { delete models.card.ci_fix.reasoningEffort; }),
    broken(models => { delete models.engine.moderate; }),
    broken(models => { delete models.engine.dispute_review.model; }),
    broken(models => { delete models.card.escalation; }),
    broken(models => { models.engine.implementation.contextTier = "huge"; }),
    broken(models => { models.card.implementation = "gpt-6-luna"; }),
  ]) {
    assert.throws(() => checkPolicy(copy), /model settings/);
  }
});

test("Engine work gets two review-fix rounds; card work gets one", async () => {
  const twice = round => ({ verdict: round < 2 ? "changes_needed" : "approve", findings: round < 2 ? [`finding ${round}`] : [] });
  const engine = fixture();
  engine.review = async round => { engine.calls.push(`review-${round}`); return twice(round); };
  assert.equal((await executeUnit(engine)).status, "accepted");
  assert.deepEqual(engine.calls.filter(call => call === "review_fix").length, 2);
  const card = fixture({ task: { taskType: "card", id: "batch", reviewRequired: true }, policy: { ...policy, cardReview: "always" } });
  card.review = async round => { card.calls.push(`review-${round}`); return twice(round); };
  card.publish = async () => assert.fail("card exceeded its review-fix rounds");
  assert.notEqual((await executeUnit(card)).status, "accepted");
  assert.deepEqual(card.calls.filter(call => call.startsWith("review-")), ["review-0", "review-1"]);
  for (const reviewFixRounds of [1, { card: 1 }, { card: 1, engine: -1 }]) {
    assert.throws(() => checkPolicy({ ...policy, reviewFixRounds }), /reviewFixRounds/);
  }
});

test("Validation failures, missing agent output and unresolved reviews never land", async () => {
  for (const f of [
    fixture({ stage: async () => null }),
    fixture({ stage: async () => ({ status: "blocked", gaps: [{ id: "x", description: "missing Engine operation" }] }) }),
    fixture({ validate: async () => ({ ok: false, error: "actual test failed" }) }),
    fixture({ review: async () => null }),
    fixture({ review: async () => ({ verdict: "changes_needed", findings: ["still wrong"] }) }),
    fixture({ review: async () => ({ verdict: "approve", findings: ["unresolved material defect"] }) }),
  ]) {
    f.publish = async () => assert.fail("unaccepted work reached publication");
    assert.notEqual((await executeUnit(f)).status, "accepted");
  }
});

test("Reviewer cannot approve a changed submission", async () => {
  let snapshots = 0;
  const f = fixture({ snapshot: async () => ({ digest: String(snapshots++), files: ["x"] }) });
  await assert.rejects(executeUnit(f), /Reviewer modified/);
});

test("Inputs fail closed and card tasks cannot hide Engine work", () => {
  checkPolicy(policy);
  checkArgs({ mode: "produce", maxTasks: 2, corpusPath: "/verified/corpus.json" });
  checkArgs({ mode: "produce", maxTasks: 2 });
  for (const args of [{}, { mode: "produce" }, { mode: "produce", maxTasks: 0, corpusPath: "x" }, { mode: "produce", maxTasks: 1, corpusPath: "" }]) {
    assert.throws(() => checkArgs(args));
  }
  assert.throws(() => checkSelection({ taskType: "card", title: "bad" }));
  assert.throws(() => checkArgs({ mode: "produce", maxTasks: 1, probeBlocked: -1 }));
  assert.throws(() => checkPolicy({ ...policy, selectionBatchLimit: 0 }));
  assert.throws(() => checkPolicy({ ...policy, validationPackages: ["--help"] }));
  assert.throws(() => assertCardBoundary({ taskType: "card" }, ["mtg/rules/effects.go"]));
  assert.doesNotThrow(() => assertCardBoundary({ taskType: "card" }, ["mtg/rules/my_card_test.go", "mtg/cards/authored/my_card.go"]));
  assert.doesNotThrow(() => assertCardBoundary({ taskType: "card" },
    ["mtg/rules/testdata/my-card/rulings.json", "mtg/rules/testdata/source.txt"]));
  assert.throws(() => assertCardBoundary({ taskType: "card" }, ["mtg/rules/testdata.go"]));
});

test("A card unit's Engine changes block that unit without aborting the run", async () => {
  const task = { taskType: "card", id: "batch" };
  const answer = { ...complete, gaps: [{ id: "#3285", description: "missing operation" }] };
  assert.equal(cardBoundaryOutcome(task, ["mtg/cards/authored/my_card.go", "mtg/rules/testdata/x.json"], answer), answer);
  const blocked = cardBoundaryOutcome(task, ["mtg/rules/effects.go", "mtg/rules/my_card_test.go"], answer);
  assert.equal(blocked.status, "blocked");
  assert.deepEqual(blocked.boundaryViolation, ["mtg/rules/effects.go"]);
  assert.deepEqual(blocked.gaps, answer.gaps);
  assert.equal(cardBoundaryOutcome({ taskType: "engine" }, ["mtg/rules/effects.go"], answer), answer);
  const f = fixture({ task, stage: async () => cardBoundaryOutcome(task, ["mtg/game/state.go"], complete) });
  f.publish = async () => assert.fail("boundary violation reached publication");
  const outcome = await executeUnit(f);
  assert.equal(outcome.status, "blocked");
  assert.deepEqual(outcome.result.boundaryViolation, ["mtg/game/state.go"]);
});

test("A rejected batch plan fails its unit, and a second rejection in a row stops the run", async () => {
  const rejected = await tryClaim(async () => { throw new Error("invalid batch x: missing family"); });
  assert.deepEqual(rejected, { error: "invalid batch x: missing family" });
  assert.deepEqual(await tryClaim(async () => ({ batchId: "b" })), { claim: { batchId: "b" } });
  const controller = new AbortController();
  controller.abort();
  await assert.rejects(tryClaim(async () => { throw new Error("cancelled"); }, controller.signal), /cancelled/);
  const first = claimFailure({ index: 1 }, rejected.error, [{ status: "landed" }]);
  assert.equal(first.status, "claim_failed");
  assert.equal(first.stop, undefined);
  assert.equal(claimFailure({ index: 2 }, "again", [first]).stop, true);
});

test("An invalid selector answer is a unit problem, not a thrown run error", () => {
  assert.equal(selectionProblem({ taskType: "engine", id: "", title: "Correct controller-aware matching", instructions: "x" }),
    "No valid card selection returned");
  assert.equal(selectionProblem(null), "No valid card selection returned");
  assert.equal(selectionProblem({ taskType: "none" }), null);
  assert.equal(selectionProblem({ taskType: "engine", id: "gap-3742", title: "t", instructions: "i" }), "No valid card selection returned");
  assert.throws(() => checkSelection({ taskType: "card", title: "t" }), /Incomplete selection/);
  assert.equal(selectionProblem({ taskType: "card", batches: [{ title: "t", keys: ["m1"] }] }), null);
  assert.equal(selectionProblem({ taskType: "card", batches: [] }), "Incomplete selection");
});

test("Actual usage receipts deduplicate, survive reload, exclude unrelated agents and preserve model attribution", async t => {
  const directory = await mkdtemp(path.join(os.tmpdir(), "council4-telemetry-"));
  t.after(() => rm(directory, { recursive: true }));
  const file = path.join(directory, "usage.jsonl");
  let handler;
  const session = { on(fn) { handler = fn; return () => {}; } };
  const errors = [];
  observeUsage(session, "run", file, e => errors.push(e));
  handler({ type: "subagent.started", agentId: "a", data: { workflowRunId: "run" } });
  handler({ type: "subagent.started", agentId: "child", data: { parentId: "a" } });
  const usage = {
    type: "assistant.usage", id: "e1", agentId: "a", timestamp: "now",
    data: { accounting: { sourceSessionId: "s", sequence: 1 }, model: "actual-luna",
      inputTokens: 100, outputTokens: 10, copilotUsage: { totalNanoAiu: 500_000_000 } },
  };
  handler(usage);
  handler(usage);
  handler({ ...usage, agentId: "unrelated", id: "other", data: { ...usage.data, accounting: { sourceSessionId: "o", sequence: 1 } } });
  observeUsage(session, "run", file, e => errors.push(e));
  handler(usage);
  handler({ ...usage, agentId: "child", data: { ...usage.data, accounting: { sourceSessionId: "child", sequence: 1 }, copilotUsage: { totalNanoAiu: 250_000_000 } } });
  const stages = [{ label: "engine/gap/review_fix/1", taskType: "engine", taskId: "gap", phase: "review_fix" }];
  const detail = { runId: "run", consumed: { nanoAiu: 750_000_000, activeMs: 123 },
    agents: [{ agentId: "a", label: stages[0].label, model: { requested: "requested-luna", resolved: "actual-luna" }, activeMs: 120 }] };
  const report = summarize(detail, stages, readReceipts(file));
  assert.equal(errors.length, 0);
  assert.equal(report.groups.length, 1);
  assert.equal(report.agents[0].requestedModel, "requested-luna");
  assert.equal(report.agents[0].resolvedModel, "actual-luna");
  assert.equal(report.groups[0].observedAic, 0.75);
  assert.equal(report.groups[0].activeMs, 120);
  assert.equal(report.groups[0].phase, "review_fix");
  assert.equal(report.reconciliation, "matched");
  const late = summarize({ ...detail, consumed: { nanoAiu: 1e9, activeMs: 150 } }, stages, readReceipts(file));
  assert.equal(late.unallocatedNanoAiu, 250_000_000);
  assert.equal(late.reconciliation, "incomplete");
  assert.equal(late.groups[0].complete, false);
});

test("Unavailable billing stays incomplete rather than becoming zero-cost success", () => {
  const detail = { runId: "r", consumed: { nanoAiu: 0, activeMs: 20 }, agents: [] };
  const result = summarize(detail, [], [{ kind: "usage", key: "a", agentId: "unknown", nanoAiu: null }]);
  assert.equal(result.missingBillingReceipts, 1);
  assert.equal(result.reconciliation, "incomplete");
});

test("Repeating the same card family in different units retains separate cost/time rows", () => {
  const stages = [0, 2].map(unitIndex => ({
    label: `card/batch/unit-${unitIndex}/implementation/0`, taskType: "card",
    taskId: "batch", phase: "implementation", unitIndex,
  }));
  const agents = stages.map((stage, index) => ({
    agentId: `agent-${index}`, label: stage.label, resolvedModel: "luna", activeMs: index + 10,
  }));
  const receipts = agents.map((agent, index) => ({
    kind: "usage", key: String(index), agentId: agent.agentId, model: "luna", nanoAiu: 1e9,
  }));
  const report = summarize({ runId: "r", consumed: { nanoAiu: 2e9, activeMs: 30 }, agents }, stages, receipts);
  assert.deepEqual(report.groups.map(group => group.unitIndex), [0, 2]);
  assert.deepEqual(report.groups.map(group => group.observedAic), [1, 1]);
  assert.deepEqual(report.groups.map(group => group.activeMs), [10, 11]);
  assert.equal(report.reconciliation, "matched");
});

test("Admission accounting separates new cards from migration and refuses unfinished claims", () => {
  const before = { records: [
    { oracle_id: "new", name: "New", status: "unclaimed" },
    { oracle_id: "old", name: "Old", status: "registered" },
  ] };
  const after = { records: before.records.map(r => ({ ...r, status: "implemented-verified" })) };
  const result = admissions(before, after, "card");
  assert.deepEqual(result.newlySupported, [{ oracleId: "new", name: "New" }]);
  assert.deepEqual(result.existingSupportVerified, [{ oracleId: "old", name: "Old" }]);
  assert.throws(() => admissions(before, after, "engine"), /mixed in card admissions/);
  assert.throws(() => admissions(before, after, "card", {cards:[{oracleId:"new"}]}), /outside its claim/);
  assert.throws(() => admissions(before, {records:[{oracle_id:"new",status:"registered"}]}, "card"), /name-only/);
  assert.throws(() => admissions(before, { records: [{ status: "claimed", owner: "writer" }] }, "card"), /active queue claim/);
});

async function queueFixture(t) {
  const workPath = await mkdtemp(path.join(os.tmpdir(), "council4-claim-"));
  t.after(() => rm(workPath, { recursive: true }));
  const manifest = path.join(workPath, "testdata/card-authoring/production.json");
  await mkdir(path.dirname(manifest), { recursive: true });
  const queue = {
    corpus_sha256: "pin",
    batches: [{ id: "batch", oracle_ids: ["a", "b", "c"] }],
    records: ["a", "b", "c"].map(id => ({
      oracle_id: id, revision: `printing-${id}`, name: id, batch: "batch", status: "unclaimed",
    })),
  };
  await writeFile(manifest, JSON.stringify(queue));
  const calls = [];
  let registryView;
  const command = async (_cwd, _executable, args) => {
    const operation = args[args.indexOf("-operation") + 1];
    calls.push(operation);
    const current = JSON.parse(await readFile(manifest, "utf8"));
    if (operation === "view") {
      if (registryView) assert.ok(args.includes("-oracle-ids"), "settled replays must recheck the pinned text");
      return JSON.stringify(registryView ?? current);
    }
    if (operation === "next") {
      if (current.records.some(card => card.owner && card.owner !== "run")) throw new Error("Another owner holds the claim");
      return JSON.stringify({ batch: current.batches[0], cards: current.records });
    }
    if (operation === "claim") {
      // Like cardqueue: refuses another writer or an unsaved batch, then prints the claimed state.
      if (current.records.some(card => card.owner && card.owner !== "run")) throw new Error("active writer other");
      if (current.batches[0]?.id !== args[args.indexOf("-batch") + 1]) throw new Error("claim must select the next saved executable batch");
      current.records.forEach(card => { card.status = "claimed"; card.owner = "run"; });
      await writeFile(manifest, JSON.stringify(current));
      return JSON.stringify({ batch: current.batches[0], cards: current.records });
    } else if (operation === "verify") {
      current.records.forEach(card => { card.status = "implemented-verified"; card.owner = ""; card.evidence = "actual named scenario"; });
    } else if (operation === "settle") {
      const plan = JSON.parse(await readFile(args[args.indexOf("-plan") + 1], "utf8"));
      const blocked = new Map(plan.records.map(record => [record.oracle_id, record]));
      current.records.forEach(card => {
        card.owner = "";
        if (blocked.has(card.oracle_id)) Object.assign(card, { status: "blocked", blocker: blocked.get(card.oracle_id).blocker, batch: "" });
        else Object.assign(card, { status: "implemented-verified", evidence: "actual named scenario" });
      });
      current.batches[0].oracle_ids = current.batches[0].oracle_ids.filter(id => !blocked.has(id));
    } else if (operation !== "check") throw new Error("Unexpected queue operation");
    if (operation === "verify" || operation === "settle") {
      if (args.includes("-preview")) return JSON.stringify(current);
      registryView = current;
      await writeFile(manifest, JSON.stringify({ corpus_sha256: "pin", batches: [], records: [] }));
      return JSON.stringify(current);
    }
    await writeFile(manifest, JSON.stringify(current));
    return "";
  };
  const options = { workPath, task: { id: "batch", batchPlan: "" }, corpus: "/corpus", validate: admitted => admitted,
    owner: "run", planPath: path.join(workPath, ".cardwork/plan.json"), command };
  return { options, manifest, calls, registry: () => registryView };
}

test("Batch plans get exact identities from the queue, not the selector's copied IDs", () => {
  const queue = { corpus_sha256: "pin", records: [
    { oracle_id: "aaaa-1", revision: "rev-a", name: "Alpha", status: "unclaimed" },
    { oracle_id: "bbbb-2", revision: "rev-b", name: "Beta", status: "blocked", blocker: 7 },
    { oracle_id: "cccc-3", revision: "rev-c", name: "Gamma", status: "unclaimed" },
    { oracle_id: "dddd-4", revision: "rev-d", name: "Twin", status: "unclaimed" },
    { oracle_id: "eeee-5", revision: "rev-e", name: "Twin", status: "unclaimed" },
    { oracle_id: "ffff-6", revision: "rev-f", name: "Taken", status: "unclaimed", batch: "other" },
  ] };
  const plan = (...records) => JSON.stringify({ corpus_sha256: "stale", batches: [{ id: "b", oracle_ids: ["junk"] }], records });
  const fixed = normalizeBatchPlan(plan({ oracle_id: "aaa-1", revision: "x", name: "Alpha" },
    { oracle_id: "bbbb-2", revision: "rev-b", name: "Beta" }, { oracle_id: "eeee-5", revision: "typo", name: "Twin" }) + "\nNotes: {done}", queue);
  assert.equal(fixed.corpus_sha256, "pin");
  assert.deepEqual(fixed.batches[0].oracle_ids, ["aaaa-1", "bbbb-2", "eeee-5"]);
  assert.deepEqual(fixed.records.map(r => r.revision), ["rev-a", "rev-b", "rev-e"]);
  assert.throws(() => normalizeBatchPlan(plan({ oracle_id: "x", name: "Twin" }), queue), /ambiguous/);
  assert.throws(() => normalizeBatchPlan(plan({ oracle_id: "x", name: "Taken" }), queue), /not an unbatched/);
  assert.throws(() => normalizeBatchPlan(plan({ oracle_id: "x", name: "Alpha" }, { oracle_id: "y", name: "Alpha" }), queue), /twice/);
});

test("Coordinator claims the saved batch before card work and owns verified admission", async t => {
  const f = await queueFixture(t);
  const claim = await prepareCardBatch(f.options);
  assert.deepEqual(f.calls, ["view", "claim"]);
  assert.equal(claim.owner, "run");
  assert.equal(claim.cards.length, 3);
  assert.ok(JSON.parse(await readFile(f.manifest)).records.every(card => card.status === "claimed" && card.owner === "run"));
  await verifyCardBatch({ ...f.options, batchId: claim.batchId, claim });
  assert.equal(f.calls.at(-1), "verify");
  assert.deepEqual(JSON.parse(await readFile(f.manifest)).records, []);
  await verifyCardBatch({ ...f.options, batchId: claim.batchId, claim });
  assert.equal(f.calls.at(-1), "view");
  f.registry().records[0].status = "unclaimed";
  await assert.rejects(verifyCardBatch({ ...f.options, batchId: claim.batchId, claim }), /partially promoted/);
});

test("A batch's unregistered cards are blocked on their gap while the rest are admitted", async t => {
  const f = await queueFixture(t);
  const claim = await prepareCardBatch(f.options);
  await assert.rejects(verifyCardBatch({ ...f.options, batchId: claim.batchId, claim,
    validate: () => { throw new Error("failed scenario"); } }), /failed scenario/);
  assert.ok(JSON.parse(await readFile(f.manifest)).records.every(r => r.owner === "run" && r.status === "claimed"));
  const blocked = [{ oracleId: "c", gap: 3762, reason: "needs creature-or-player damage" }];
  const verified = await verifyCardBatch({ ...f.options, batchId: claim.batchId, claim, blocked });
  assert.equal(f.calls.at(-1), "settle");
  assert.deepEqual(verified.map(r => [r.oracle_id, r.evidence]), [["a", "actual named scenario"], ["b", "actual named scenario"]]);
  await verifyCardBatch({ ...f.options, batchId: claim.batchId, claim, blocked });
  assert.equal(f.calls.at(-1), "view");
  // A blocked card cannot later be claimed as admitted, nor blocked on a different gap.
  await assert.rejects(verifyCardBatch({ ...f.options, batchId: claim.batchId, claim, blocked: [{ oracleId: "c", gap: 1, reason: "r" }] }), /partially promoted/);
  const g = await queueFixture(t);
  const second = await prepareCardBatch(g.options);
  await assert.rejects(verifyCardBatch({ ...g.options, batchId: "batch", claim: second, blocked: [{ oracleId: "zz", gap: 1, reason: "r" }] }), /members/);
  await assert.rejects(verifyCardBatch({ ...f.options, batchId: claim.batchId, claim, blocked: [{ oracleId: "zz", gap: 1, reason: "r" }] }), /members/);
});

test("Coordinator refuses foreign claims, invented batches, rewrites and partial worker promotion", async t => {
  for (const failure of ["foreign owner", "unknown batch", "saved rewrite", "wrong plan", "partial"]) {
    const f = await queueFixture(t);
    const queue = JSON.parse(await readFile(f.manifest, "utf8"));
    if (failure === "foreign owner") queue.records.forEach(card => { card.owner = "other"; card.status = "claimed"; });
    if (failure === "unknown batch") f.options.task.id = "unknown";
    if (failure === "saved rewrite") f.options.task.batchPlan = "{}";
    if (failure === "wrong plan") {
      f.options.task.id = "unknown";
      f.options.task.batchPlan = JSON.stringify({ corpus_sha256: "stale", batches: [{ id: "unknown" }] });
    }
    if (failure === "partial") {
      queue.records[0].status = "implemented-verified";
      queue.records[1].status = "claimed";
      queue.records[1].owner = "run";
    }
    await writeFile(f.manifest, JSON.stringify(queue));
    const before = await readFile(f.manifest, "utf8");
    if (failure === "partial") await assert.rejects(verifyCardBatch({ ...f.options, batchId: "batch",
      claim: { batchId: "batch", owner: "run", cards: queue.records.map(r => ({oracleId: r.oracle_id, revision: r.revision, name: r.name})) } }), /partially promoted/);
    else await assert.rejects(prepareCardBatch(f.options));
    assert.equal(await readFile(f.manifest, "utf8"), before);
    assert.ok((failure === "foreign owner" || !f.calls.includes("claim")) && !f.calls.includes("verify"));
  }
});

const open = number => ({ number, state: "OPEN", title: `Gap ${number}`, url: `https://github.com/natefinch/council4/issues/${number}` });
const readyBatch = { id: "11-ready", family: "draw", operations: ["draw"], prerequisites: [12] };
const waitingRecords = () => ["x", "y", "z"].map(id => ({ oracle_id: id, name: id, revision: "rev", status: "unclaimed" }));
const blockedCard = (issue, ids = ["x"]) => ({
  status: "blocked", task: { taskType: "card", id: "family" }, worktree: "/retained/card", base: "base",
  claim: { cards: waitingRecords().map(r => ({ oracleId: r.oracle_id, revision: r.revision, name: r.name })) },
  result: { status: "blocked", blockedCards: ids.map(oracleId => ({ oracleId, gap: issue, reason: "wrong target", evidence: "probe: TestTarget" })) },
});
const landedGap = (issue, id = `gap-${issue}`) => ({
  status: "landed", task: { taskType: "engine", id },
  landing: { commit: `commit-${issue}`, pr: { url: `https://github.com/natefinch/council4/pull/${issue}0` } },
});

test("Only proven, low-risk handoffs lower the Engine tier; siblings share the highest risk", () => {
  const simple = { scope: "admission", mechanisms: ["mana grant"], changes: [], passingRuntimeTest: "TestGrant" };
  const extension = { ...simple, scope: "extension", passingRuntimeTest: "" };
  const route = (...facts) => {
    const blocked = blockedCard(41, ["x", "y"].slice(0, facts.length));
    blocked.result.blockedCards.forEach((card, i) => Object.assign(card, { facts: facts[i], evidence: "TestGrant passed at runtime" }));
    const [gap] = knownGaps({ priorUnits: [blocked], records: waitingRecords() });
    const task = gapTask({ gap, issue: open(41) });
    const { complexity, initialModel } = predictRoute(policy, task);
    return [complexity, initialModel];
  };
  assert.deepEqual(route(simple, simple), ["simple", "gpt-6-luna"]);
  assert.deepEqual(route(simple, extension), ["moderate", "gpt-6.1-terra"]);
  assert.deepEqual(route(extension, { ...extension, mechanisms: ["triggers"] }), ["complex", "gpt-6.2-sol"]);
  assert.deepEqual(route({ ...simple, changes: ["payment"] }, simple), ["complex", "gpt-6.2-sol"]);
  for (const unproven of [undefined, {}, { ...simple, passingRuntimeTest: "TestUncited" }, { ...simple, passingRuntimeTest: "TestGr" },
    { ...simple, changes: ["unspecified"] }, { ...simple, mechanisms: [] }, { ...extension, scope: "unknown" }]) {
    assert.deepEqual(route(simple, unproven), ["unknown", "gpt-6.2-sol"]);
  }
  assert.equal(predictRoute(policy, { taskType: "engine", defect: { issue: 31 } }).initialModel, "gpt-6.2-sol");
});

function trackedReviewFixture(review, overrides = {}) {
  const task = { taskType: "engine", id: "gap-3740", issue: 3740, unitIndex: 10, title: "Surveil together",
    waitingCards: [{ name: "Starbreach Whale", reason: "order retained cards", facts: {
      scope: "extension", mechanisms: ["surveil"], changes: ["hidden_information"], passingRuntimeTest: "",
    } }], ...overrides.task };
  task.acceptance = engineAcceptance(task, "## Done when\nKeep the chosen order, including replacement shuffles.\n\n## Evidence\nNot a requirement.");
  task.routing = predictRoute(policy, task);
  const stages = [], calls = [];
  let digest = 0;
  const dispatch = (phase, round, feedback) => {
    const route = stageRoute(policy, task, phase, round, feedback, stages);
    stages.push({ taskId: task.id, unitIndex: task.unitIndex, phase, ...route });
    calls.push([phase, route.settings.model]);
  };
  const f = fixture({ task,
    snapshot: async () => ({ digest, files: ["mtg/rules/library_choices.go"] }),
    stage: async (phase, round, feedback) => {
      dispatch(phase, round, feedback);
      if (!overrides.noEdits) digest++;
      return { ...complete, ...overrides.repair?.(phase, round) };
    },
    review: async (round, _implementation, _snapshot, _history, findingState) => {
      dispatch(round ? "re_review" : "review", round, findingState);
      const { findings = [], findingRefs = findings.map(() => ""), fixed = [], ...extra } = review(round, findingState);
      return {
        verdict: findings.length ? "changes_needed" : "approve", repairKind: findings.length ? "rules" : "none",
        findings, findingRefs, findingKinds: findings.map(() => "rules"),
        resolvedFindings: fixed.map(id => ({ id, status: "fixed", evidence: "Independent probe now passes" })),
        coverage: task.acceptance.map(requirement => ({
          requirement: requirement.id, status: "verified", behavior: requirement.behavior, evidence: "Executed TestSurveil",
        })), ...extra,
      };
    },
    observedAic: overrides.observedAic,
  });
  return { f, calls };
}

test("Unit 10: fixing distinct findings earns another round without escalating to Astra", async () => {
  const findings = ["private choice log", "[new] event ordering", "[new] replacement shuffle"];
  const { f, calls } = trackedReviewFixture((round, state) => ({
    findings: findings[round] ? [findings[round]] : [], fixed: state.active,
  }));
  assert.ok(f.task.acceptance.some(r => r.behavior.includes("replacement shuffles")));
  const result = await executeUnit(f);
  assert.equal(result.status, "accepted");
  assert.deepEqual(result.reviewProgress.map(r => [r.newFindings, r.fixedFindings]), [
    [["F1.1"], []], [["F2.1"], ["F1.1"]], [["F3.1"], ["F2.1"]], [[], ["F3.1"]],
  ]);
  assert.deepEqual(calls, [
    ["implementation", "gpt-6.2-sol"], ["review", "gpt-6.1-terra"],
    ...Array.from({ length: 3 }, () => [["review_fix", "gpt-6.2-sol"], ["re_review", "gpt-6.1-terra"]]).flat(),
  ]);
});

test("Same finding gets one higher-tier retry, but no Astra or third attempt", async () => {
  const { f, calls } = trackedReviewFixture(round => ({
    findings: [round ? "[unresolved] color in a different fixture" : "wrong color"],
    findingRefs: [round ? "F1.1" : ""],
  }), { task: { waitingCards: [{ name: "Card", reason: "color",
    facts: { scope: "extension", mechanisms: ["color"], changes: [], passingRuntimeTest: "" } }] } });
  const result = await executeUnit(f);
  assert.equal(result.status, "review_rejected");
  assert.match(result.reason, /still blocks after two repair attempts/);
  assert.deepEqual(calls.filter(([phase]) => phase !== "review" && phase !== "re_review"), [
    ["implementation", "gpt-6.1-terra"], ["review_fix", "gpt-6.1-terra"], ["review_fix", "gpt-6.2-sol"],
  ]);
});

test("Only a matching cited rules dispute routes adjudication to Astra", async () => {
  const { f, calls } = trackedReviewFixture((round, state) => round ? { fixed: state.active } : {
    findings: ["shuffle ordering"], rulesPosition: { findingIndex: 0, source: "CR 701.24g", interpretation: "Simultaneous" },
  }, { repair: (phase) => phase === "review_fix" ? {
    rulesDispute: { id: "F1.1", source: "CR 608.2c", interpretation: "Sequential" },
  } : {} });
  assert.equal((await executeUnit(f)).status, "accepted");
  assert.deepEqual(calls.at(-1), ["re_review", "gpt-6.3-astra"]);
});

test("Tracked review fails closed on insufficient coverage or a silently dropped finding", async () => {
  const outcomes = [
    trackedReviewFixture(() => ({ coverage: [] })),
    trackedReviewFixture(round => round ? {} : { findings: ["wrong controller"] }),
    trackedReviewFixture(() => ({ findings: ["wrong controller"] }), { noEdits: true }),
  ];
  for (const [index, { f }] of outcomes.entries()) {
    f.publish = async () => assert.fail("unaccepted work reached publication");
    const result = await executeUnit(f);
    assert.equal(result.status, index === 2 ? "review_rejected" : "review_incomplete");
    assert.match(result.reason, /coverage|account for every prior finding|made no changes/);
  }
});

test("An ambiguous approval gets one clarification, never an automatic waiver", async () => {
  for (const outcome of ["clarified", "repair", "unresolved", "budget", "remainder"]) {
    const { f } = trackedReviewFixture((round, state) => {
      if (outcome !== "repair") return {};
      if (round) return { fixed: state.active };
      return state.clarify ? { findings: ["missed the second upkeep"] } : {};
    }, {
      observedAic: key => outcome === "budget" && key === "clarify-0" ? policy.engineReviewAicCeiling : 0,
      repair: () => ({ gaps: outcome === "remainder" ? [{ id: "#3740", description: "other route" }] : [] }),
    });
    const original = f.review;
    let calls = 0;
    f.review = async (...args) => {
      const verdict = await original(...args);
      calls++;
      if (outcome === "repair" && calls > 1) return verdict;
      if (calls === 2) {
        assert.equal(args[4].clarify.coverage.at(-1).status, "out_of_scope");
        if (outcome === "clarified") return { ...verdict, followUps: [{ issue: 44, description: "other route" }] };
      }
      verdict.coverage.push({ requirement: 3, behavior: "other route", status: "out_of_scope", evidence: "separate issue" });
      return verdict;
    };
    const result = await executeUnit(f);
    assert.equal(calls, outcome === "repair" ? 3 : ["budget", "remainder"].includes(outcome) ? 1 : 2);
    assert.equal(result.status, outcome === "budget" ? "budget_exhausted" :
      outcome === "unresolved" ? "review_incomplete" : "accepted");
  }
});

test("Engine work stops before another paid call at the credit or progress cap", async () => {
  const budget = trackedReviewFixture(() => ({ findings: ["wrong controller"] }),
    { observedAic: () => budget.calls.length === 2 ? policy.engineReviewAicCeiling : 0 });
  assert.equal((await executeUnit(budget.f)).status, "budget_exhausted");
  assert.deepEqual(budget.calls.map(([phase]) => phase), ["implementation", "review"]);
  const progress = trackedReviewFixture((round, state) => ({
    findings: [`[new] distinct defect ${round}`], fixed: state.active,
  }));
  const stopped = await executeUnit(progress.f);
  assert.equal(stopped.status, "review_rejected");
  assert.match(stopped.reason, /repair limit/);
  assert.equal(progress.calls.filter(([phase]) => phase === "review_fix").length, 4);
});

test("Mechanical and unclear diagnostics do not buy an escalation; CI and card repairs have distinct caps", () => {
  const engine = { taskType: "engine", id: "gap", unitIndex: 0 };
  const route = (phase, feedback, round = 1) => stageRoute(policy, engine, phase, round, feedback, []);
  const compile = "mtg/game/ability.go:3:4: undefined: trigger\nFAIL mtg/game [build failed]";
  assert.equal(route("validation_fix", { error: compile }).settings.model, "gpt-6.2-sol");
  assert.equal(route("review_fix", { repairKind: "mechanical", findings: ["missing evidence"] }).escalatedFrom, undefined);
  assert.equal(route("ci_fix", { logs: [compile] }).settings.model, "gpt-6-luna");
  assert.equal(route("ci_fix", { logs: [compile] }, 2).settings.model, "gpt-6.2-sol");
  assert.equal(route("ci_fix", { logs: ["Job log unavailable"] }).settings.model, "gpt-6.2-sol");
  assert.equal(route("ci_fix", { logs: [compile, "--- FAIL: TestTrigger"] }).settings.model, "gpt-6.2-sol");
  assert.equal(route("re_review", { history: [{ repairKind: "rules", findings: ["timing"] }],
    implementation: { rulesDispute: "CR 603.6 contradicts this finding" } }).settings.model, "gpt-6.1-terra");
  const card = { taskType: "card", id: "one", unitIndex: 2 };
  const failure = { error: "--- FAIL: TestOwnText" };
  const first = stageRoute(policy, card, "validation_fix", 1, failure, []);
  assert.equal(first.settings.model, "gpt-6.1-terra");
  const second = stageRoute(policy, card, "ci_fix", 1, { logs: [failure.error] },
    [{ taskType: "card", taskId: "one", unitIndex: 2, workerSlot: first.workerSlot }]);
  assert.equal(second.settings.model, first.settings.model);
  assert.equal(second.escalatedFrom, undefined);
});

test("Gap references parse canonical issue forms only", () => {
  for (const [value, issue] of [["#3285", 3285], ["3285", 3285], ["gap-3285", 3285], ["issue-12", 12],
    ["https://github.com/natefinch/council4/issues/77", 77], ["08-scry-interaction-claim", null], ["#12-x", null], ["", null]]) {
    assert.equal(issueNumber(value), issue, value);
  }
  assert.equal(engineIssue({ task: { taskType: "engine", id: "1906-simultaneous-choice" } }), 1906);
  assert.equal(engineIssue({ task: { taskType: "card", id: "1906-cards" } }), null);
  // Blocked results naming batch/claim problems are not schedulable Engine gaps.
  assert.deepEqual(knownGaps({ units: [{ ...blockedCard(1), result: { gaps: [{ id: "08-scry-interaction-claim" }] } }] }), []);
});

test("Only a claimed card's demonstrated play funds a shared Engine unit", () => {
  const records = waitingRecords(), blocked = blockedCard(41, ["x", "y"]);
  const phantom = { oracleId: "not-in-claim", gap: 42, evidence: "probe", reason: "wrong" };
  blocked.result.blockedCards.push(phantom, { ...phantom, oracleId: "z", evidence: " " });
  const legacy = { ...blocked, result: { gaps: [{ id: "#43", description: "maybe needed" }] } };
  const next = { batch: readyBatch, cards: [], pending_prerequisites: [{ issues: [99], blocked_oracle_ids: ["z"] }] };
  const issues = { 41: open(41), 99: open(99) };
  for (const status of ["blocked", "landed"]) {
    const gaps = knownGaps({ records, units: [{ ...blocked, status }, legacy] });
    assert.deepEqual(gaps.map(g => [g.issue, g.cards.map(c => c.oracleId)]), [[41, ["x", "y"]]]);
    const choice = chooseWork({ next, gaps, issues });
    const task = gapTask(choice);
    assert.equal(task.waitingCards[0].worktree, blocked.worktree);
    // Durable workflow steps reject nested undefined rather than silently dropping it.
    assert.deepEqual(task, JSON.parse(JSON.stringify(task)));
    assert.equal(chooseWork({ next, gaps, issues, cardsOnly: true }).kind, "card");
    assert.equal(chooseWork({ next, gaps, issues: { 41: { ...open(41), labels: ["Parked"] } } }).kind, "card");
  }
  assert.equal(chooseWork({ next, issues }).kind, "card");
  assert.equal(chooseWork({ next: {}, issues }).kind, "prepare");
});

test("Landed fixes and existing operations return the original card to Luna before unrelated work", () => {
  const records = waitingRecords(), blocked = blockedCard(41);
  const gaps = knownGaps({ records, priorUnits: [blocked] }), task = gapTask({ gap: gaps[0], issue: open(41) });
  const next = { batch: readyBatch, cards: [] };
  for (const status of ["landed", "already_supported"]) {
    const fixed = { task, status, base: "main", worktree: "/fix", result: { summary: "operation X", evidence: ["PASS TestX"] },
      ...(status === "landed" && { landing: { commit: "merged" } }) };
    const history = [blocked, fixed], choice = chooseWork({ next, priorUnits: history, gaps });
    assert.equal(choice.kind, "followup");
    const resume = followupTask(choice, { records, corpus_sha256: "pin" }, "resume-1");
    assert.deepEqual(resume, JSON.parse(JSON.stringify(resume)));
    assert.deepEqual(JSON.parse(resume.batchPlan).batches[0].oracle_ids, ["x"]);
    assert.ok(resume.instructions.includes(blocked.worktree));
    assert.equal(resume.prerequisiteEvidence[41].runtime_revision, status === "landed" ? "merged" : "main");
    // Drop a shipped identity and park a failed follow-up instead of spending again.
    assert.equal(knownGaps({ records: records.map(r => ({ ...r, status: "implemented-verified" })), priorUnits: history }).length, 0);
    assert.equal(chooseWork({ next, priorUnits: [...history, { task: resume, status: "validation_failed" }], gaps, issues: { 41: open(41) } }).kind, "card");
    assert.equal(chooseWork({ next: { ...next, cards: [{ status: "claimed" }] }, priorUnits: history, gaps }).kind, "card");
  }
});

test("Existing capability evidence returns without validation or an empty publication", async () => {
  const f = fixture({ stage: async () => ({ status: "already_supported", summary: "Use the existing target declaration",
    evidence: ["TestLegalTarget passed against main"] }), validate: () => assert.fail("not a code change") });
  assert.equal((await executeUnit({ ...f, task: { taskType: "engine" } })).status, "already_supported");
  assert.equal((await executeUnit({ ...f, task: { taskType: "card" } })).status, "blocked");
});

test("A promoted defect needs an installed card and reproduction; charge only linked deliveries", () => {
  const manifest = { records: [...waitingRecords(), { name: "Old card", oracle_id: "old", status: "registered" }] };
  const issue = { number: 31, body: "Reproduced card: Old card\nReproduction: TestOldCard got zero targets" };
  const defects = reproducedDefects([issue, { ...issue, body: "Old card might be affected" },
    { ...issue, body: issue.body.replace("Old card", "x") }], manifest);
  assert.equal(defects.length, 1);
  const [gap] = knownGaps({ records: manifest.records, defects });
  const fix = { status: "landed", task: gapTask({ issue: open(31), gap }), worktree: "/fix" };
  const followup = { status: "landed", task: { followup: { oracleId: "x", engineWorktree: "/fix" } },
    prepared: { delivered: { newlySupported: [{ oracleId: "x" }, { oracleId: "unrelated" }] } } };
  const costs = [{ taskType: "engine", observedAic: 70 }, { taskType: "card", observedAic: 10 }];
  assert.deepEqual(engineYield([fix, followup], costs, "matched"), { observedEngineAic: 70, cards: 2, aicPerCard: 35 });
  assert.equal(engineYield([fix, { ...followup, status: "blocked" }], costs, "incomplete").aicPerCard, null);
});

test("Pre-existing defects are filed, carried forward and never block approval", async () => {
  const filed = [{ issue: 4100, description: "face-down graveyard casts ignore granted abilities", evidence: "path unchanged by diff" }];
  const seen = [];
  const f = fixture({
    review: async (round, _result, _snapshot, history) => {
      seen.push(history);
      return round === 0
        ? { verdict: "changes_needed", findings: ["introduced regression"], preexisting: filed }
        : { verdict: "approve", findings: [], preexisting: [] };
    },
  });
  assert.equal((await executeUnit(f)).status, "accepted");
  assert.deepEqual(seen[1][0].preexisting, filed);
  const onlyPreexisting = fixture({ review: async () => ({ verdict: "approve", findings: [], preexisting: filed }) });
  assert.equal((await executeUnit(onlyPreexisting)).status, "accepted");
  assert.match(preexistingRule("abc123"), /base commit abc123[\s\S]*never block approval/);
});

test("Triage ranks defects first, assigns each queued card to one issue and drops unknown cards", () => {
  assert.deepEqual(chunk([1, 2, 3, 4, 5], 2), [[1, 2], [3, 4], [5]]);
  const issues = [1, 2, 3, 4, 5, 6, 7].map(number => ({ number, title: `Issue ${number}`, labels: number === 7 ? ["Parked"] : [] }));
  const queued = new Map(["a", "b", "c", "d"].map(id => [id, { oracle_id: id, revision: `r-${id}`, name: id.toUpperCase(), status: "unclaimed" }]));
  queued.set("x", { oracle_id: "x", status: "blocked" });
  const v = (issue, extra) => ({ issue, verdict: "valid", evidence: "e", existingCardDefect: false, registeredExamples: [],
    blockedOracleIds: [], blockedEstimate: 0, size: "small", ...extra });
  const ranked = rankTriage([
    v(1, { blockedOracleIds: ["a", "b", "zzz", "x"], blockedEstimate: 30 }),
    v(2, { blockedOracleIds: ["b", "c"], blockedEstimate: 50 }),
    v(3, { existingCardDefect: true, registeredExamples: ["Lim-Dûl"], blockedOracleIds: ["d"], blockedEstimate: 1 }),
    v(4, { verdict: "stale" }),
    v(5, { verdict: "stale" }),
    v(6, { existingCardDefect: true, registeredExamples: ["Wrong"] }),
    v(7, { blockedOracleIds: ["c"], blockedEstimate: 99 }),
    v(99, {}),
  ], issues, queued, {
    stale: { 4: { issue: 4, confirmed: true, reason: "test" }, 5: { issue: 5, confirmed: false, reason: "partial" } },
    defects: { 3: { issue: 3, confirmed: true, examples: ["Lim-Dûl"] }, 6: { issue: 6, confirmed: false, examples: [] } },
  });
  // Only verified defects lead; an unconfirmed defect is an ordinary gap; a
  // parked issue never blocks cards; an unconfirmed stale issue stays open.
  assert.deepEqual(ranked.valid.map(row => row.issue), [3, 7, 2, 1, 5, 6]);
  assert.deepEqual(ranked.valid.map(row => row.assignedOracleIds), [["d"], [], ["b", "c"], ["a"], [], []]);
  assert.equal(ranked.valid.find(row => row.issue === 6).existingCardDefect, false);
  assert.deepEqual(ranked.stale.map(row => row.issue), [4]);
  assert.deepEqual(ranked.missing, []);
  const unverified = rankTriage([v(3, { existingCardDefect: true }), v(4, { verdict: "stale" })], issues, queued);
  assert.deepEqual([unverified.stale.length, unverified.valid.filter(row => row.existingCardDefect).length], [0, 0]);
  assert.deepEqual(ranked.blockers.map(b => [b.oracle_id, b.blocker, b.revision]), [["d", 3, "r-d"], ["b", 2, "r-b"], ["c", 2, "r-c"], ["a", 1, "r-a"]]);
  assert.match(ranked.blockers[0].reason, /#3/);
});

test("Landed Engine issues and fully finished split parents are closed", async () => {
  const calls = [];
  const states = { 3404: "OPEN", 3355: "OPEN" };
  const fake = { 3405: "closed" };
  const gh = async args => {
    calls.push(args.join(" "));
    if (args[0] === "issue" && args[1] === "view") return JSON.stringify({ state: states[args[2]] });
    if (args[0] === "issue" && args[1] === "close") { states[args[2]] = "CLOSED"; return ""; }
    if (args[1].endsWith("/parent")) { if (args[1].includes("/3404/")) return JSON.stringify({ number: 3355 }); throw new Error("404"); }
    if (args[1].endsWith("/sub_issues")) return JSON.stringify([[{ number: 3404, state: states[3404].toLowerCase() }, { number: 3405, state: fake[3405] }]]);
    return "";
  };
  assert.deepEqual(await closeLandedIssue("/repo", 3404, [{ id: "#3404", description: "bound IDs" }], { url: "u" }, undefined, gh), { closed: [], remainder: true });
  assert.match(calls.find(c => c.startsWith("issue comment 3404")), /Landed part of this issue in u\. Remaining here:\n- bound IDs/);
  assert.equal(calls.filter(c => c.startsWith("issue close")).length, 0);
  assert.deepEqual((await closeLandedIssue("/repo", 3404, [{ id: "#3417" }], { url: "pr/1" }, undefined, gh)).closed, [3404, 3355]);
  assert.match(calls.find(c => c.startsWith("issue close 3404")), /Remaining work is tracked in #3417/);
});

test("Landing a group closes the issues it covers, except one it left unfinished", async () => {
  const states = { 50: "OPEN", 41: "OPEN", 42: "CLOSED", 43: "OPEN" };
  const gh = async args => {
    if (args[1] === "view" && states[args[2]]) return JSON.stringify({ state: states[args[2]] });
    if (args[1] === "close") { states[args[2]] = "CLOSED"; return ""; }
    throw new Error("404");
  };
  // #99 does not exist; a typo in the group must not stop the run or the rest.
  const { closed } = await closeLandedIssue("/repo", 50, [{ id: "#43", description: "other mechanism" }], { url: "u" }, undefined, gh, [99, 41, 42, 43]);
  assert.deepEqual(closed, [50, 41]);
  assert.equal(states[43], "OPEN");
});

test("A group funds one Engine unit for every covered gap and returns their cards together", () => {
  const groups = engineGroups([{ number: 51, state: "OPEN", body: "Covers: #42, #9" },
    { number: 50, state: "OPEN", body: "Shared cause.\n\nCovers: #41, #42\n" }]);
  assert.deepEqual(groups.map(g => [g.issue, g.covers]), [[50, [41, 42]], [51, [9]]]);
  const records = [["a", 41], ["b", 42], ["c", 77]].map(([id, blocker]) => ({ oracle_id: id, name: id, revision: "r", status: "blocked", blocker }));
  const unit = { status: "blocked", worktree: "/w", task: { taskType: "card", id: "cards", reach: { a: 1, b: 1, c: 1 } },
    claim: { cards: records.map(r => ({ oracleId: r.oracle_id, revision: r.revision, name: r.name })) },
    result: { blockedCards: records.map(r => ({ oracleId: r.oracle_id, gap: r.blocker, reason: "missing", evidence: `probe ${r.name}` })) } };
  const issues = { 50: open(50), 51: open(51), 77: open(77) };
  const gaps = knownGaps({ records, units: [unit], groups });
  assert.deepEqual(gaps.map(g => [g.issue, g.cards.map(c => c.oracleId)]), [[50, ["a", "b"]], [51, []], [77, ["c"]]]);
  const choice = chooseWork({ next: {}, units: [unit], gaps, issues, records });
  assert.equal(choice.gap.issue, 50, "groups take priority over individual gaps");
  const fix = { status: "landed", task: gapTask(choice), worktree: "/fix", landing: { commit: "new" }, result: { summary: "shared", evidence: ["PASS"] } };
  assert.deepEqual(fix.task.covers, [41, 42]);
  // Its cards come back in one batch, and each clears its own recorded blocker.
  const back = chooseWork({ next: {}, units: [unit, fix], gaps, issues, records });
  assert.deepEqual(back.cards.map(c => c.oracleId), ["a", "b"]);
  const task = followupTask(back, { corpus_sha256: "pin", records }, "resume");
  assert.equal(task.memberPrerequisites.a[41].runtime_revision, "new");
  assert.equal(task.memberPrerequisites.b[42].runtime_revision, "new");
  // A closed group adds no work, and one with no waiting cards is built once.
  const closed = knownGaps({ records: [], groups: [{ ...groups[1], state: "CLOSED" }] });
  assert.deepEqual(closed, []);
  const later = { issues: { ...issues, 50: { ...open(50), state: "CLOSED" } }, gaps, records, next: {} };
  const empty = chooseWork({ ...later, units: [] });
  assert.equal(empty.gap.issue, 51);
  assert.notEqual(chooseWork({ ...later, units: [{ status: "blocked", task: gapTask(empty) }] }).gap?.issue, 51);
});

test("An unfinished or failed group leaves its gaps workable on their own", async () => {
  const body = "Covers: #41, #43", card = { gap: 43, issues: { 41: open(41), 43: open(43), 50: { ...open(50), state: "CLOSED" } } };
  const records = waitingRecords(), unit = blockedCard(card.gap);
  // The group closed but handed #43 back: it is an ordinary gap again.
  const done = engineGroups([{ number: 50, state: "CLOSED", body }], { 41: { state: "CLOSED" }, 43: { state: "OPEN" } });
  assert.deepEqual(done[0].covers, [41]);
  const pick = (groups, units, issues) => chooseWork({ next: {}, issues, records, units, gaps: knownGaps({ records, units, groups }) });
  assert.equal(pick(done, [unit], card.issues).gap.issue, 43);
  // A rejected group unit releases its gaps rather than stranding their cards.
  const groups = engineGroups([{ number: 50, state: "OPEN", body }]), issues = { ...card.issues, 50: open(50) };
  const first = pick(groups, [unit], issues);
  assert.equal(first.gap.issue, 50);
  assert.equal(pick(groups, [unit, { status: "review_rejected", task: gapTask(first) }], issues).gap.issue, 43);
  // The review may accept that hand-back for a waiting card, but only in a group.
  const optional = task => engineAcceptance(task, "").filter(row => row.behavior.startsWith("x:")).map(row => row.allowOutOfScope);
  assert.deepEqual(optional(gapTask(first)), [true]);
  assert.deepEqual(optional({ ...gapTask(first), covers: undefined }), [undefined]);
  assert.deepEqual(finishedIssues(gapTask(first)), [50, 41, 43]);
  assert.deepEqual(finishedIssues(gapTask(first), [{ id: "#43" }]), [50, 41]);
  assert.deepEqual(finishedIssues(gapTask(first), [{ id: "#50" }]), []);
});

test("A reported gap is checked first, and a disproved one goes back to the author", async () => {
  const card = (oracleId, gap) => ({ oracleId, gap, reason: "missing", evidence: "probe" });
  const answer = { status: "blocked", blockedCards: [card("a", 41), card("b", 42)] };
  const row = (oracleId, supported = true) => ({ oracleId, supported, route: supported ? "Condition" : "", evidence: "PASS" });
  const never = async () => assert.fail("nothing was disproved");
  for (const cards of [[row("a", false)], [row("unknown")], [{ ...row("a"), evidence: " " }]]) {
    assert.equal(await recheckGaps({ answer, check: async () => ({ cards }), retry: never }), answer);
  }
  assert.equal(await recheckGaps({ answer, check: async () => null, retry: never }), answer);
  const finished = { status: "complete", blockedCards: [card("b", 42)] };
  const fixed = await recheckGaps({ answer, check: async () => ({ cards: [row("a"), row("b", false)] }), retry: async () => finished });
  assert.deepEqual(fixed.blockedCards, finished.blockedCards);
  assert.deepEqual(fixed.disprovedGaps, [{ oracleId: "a", gap: 41, route: "Condition", evidence: "PASS" }]);
  // A lost retry keeps the author's own result.
  assert.equal((await recheckGaps({ answer, check: async () => ({ cards: [row("a")] }), retry: async () => null })).status, "blocked");
});

test("A remainder naming the split parent keeps the parent open", async () => {
  const states = { 3476: "OPEN", 3347: "OPEN" };
  const gh = async args => {
    if (args[0] === "issue" && args[1] === "view") return JSON.stringify({ state: states[args[2]] });
    if (args[0] === "issue" && args[1] === "close") { states[args[2]] = "CLOSED"; return ""; }
    if (args[1].endsWith("/parent")) return JSON.stringify({ number: 3347 });
    if (args[1].endsWith("/sub_issues")) return JSON.stringify([[{ number: 3476, state: states[3476].toLowerCase() }]]);
    return "";
  };
  assert.deepEqual((await closeLandedIssue("/repo", 3476, [{ id: "3347" }], { url: "pr/2" }, undefined, gh)).closed, [3476]);
  assert.equal(states[3347], "OPEN");
});

test("Reviews block only on regressions, acceptance and common-play harm", () => {
  const bar = reviewBar("abc123", 3357);
  assert.match(bar, /regression[\s\S]*abc123[\s\S]*acceptance[\s\S]*common-play harm/);
  assert.match(bar, /follow-up[\s\S]*sub-issue of #3357[\s\S]*followUps/);
  assert.match(bar, /Approve when no finding blocks/);
  assert.doesNotMatch(reviewBar("abc123", undefined), /sub-issue of #/);
});

test("Earlier local runs carry blocked-card gaps and landed gap fixes forward", async t => {
  const root = await mkdtemp(path.join(os.tmpdir(), "council4-history-"));
  t.after(() => rm(root, { recursive: true }));
  for (const [run, units] of [["old", [blockedCard(41)]], ["fix", [landedGap(42)]], ["current", [blockedCard(43)]]]) {
    await mkdir(path.join(root, ".cardwork/workflows", run), { recursive: true });
    await writeFile(path.join(root, ".cardwork/workflows", run, "state.json"), JSON.stringify({ units }));
  }
  await mkdir(path.join(root, ".cardwork/workflows/empty"));
  const priorUnits = await earlierUnits(root, "current");
  assert.equal(priorUnits.length, 2);
  const records = waitingRecords();
  const gaps = knownGaps({ records, priorUnits });
  assert.deepEqual(gaps.map(gap => gap.issue), [41]);
  const choice = chooseWork({ next: { batch: readyBatch }, gaps, priorUnits, issues: { 41: open(41) } });
  assert.equal(choice.gap.issue, 41);
  assert.deepEqual(await earlierUnits(path.join(root, "missing"), "x"), []);
});

test("Coordinator reassesses only filled-gap blocked plan members before batching", async t => {
  const workPath = await mkdtemp(path.join(os.tmpdir(), "council4-reassess-"));
  t.after(() => rm(workPath, { recursive: true }));
  const manifest = path.join(workPath, "testdata/card-authoring/production.json");
  await mkdir(path.dirname(manifest), { recursive: true });
  const cards = ["a", "b", "c"].map(id => ({ oracle_id: id, revision: `r-${id}`, name: id, status: "unclaimed" }));
  cards[0] = { ...cards[0], status: "blocked", blocker: 3285, reason: "missing" };
  await writeFile(manifest, JSON.stringify({ corpus_sha256: "pin", batches: [], records: cards }));
  const plan = { corpus_sha256: "pin", batches: [{ id: "new" }], records: cards.map(({ oracle_id, revision, name }) => ({ oracle_id, revision, name })) };
  for (const evidence of [{}, { 3285: { runtime_revision: "commit", evidence: "landed" } }]) {
    const calls = [];
    const command = async (_cwd, _executable, args) => {
      const operation = args[args.indexOf("-operation") + 1];
      calls.push(operation);
      if (operation === "reassess") {
        const reassess = JSON.parse(await readFile(args[args.indexOf("-plan") + 1], "utf8"));
        assert.deepEqual(reassess.records, [{ oracle_id: "a", revision: "r-a", name: "a",
          reassessment: { issue: 3285, runtime_revision: "commit", evidence: "landed" } }]);
      }
      if (operation === "next") return JSON.stringify({ batch: { id: "new" }, cards: cards.map(card => ({ ...card, status: "claimed", owner: "run" })) });
      return "";
    };
    const options = { workPath, before: { corpus_sha256: "pin", batches: [], records: cards },
      task: { id: "new", batchPlan: JSON.stringify(plan) }, corpus: "/c", owner: "run",
      planPath: path.join(workPath, ".cardwork/plan.json"), command, prerequisiteEvidence: evidence };
    if (!evidence[3285]) {
      await assert.rejects(prepareCardBatch(options), /still blocked by #3285/);
      assert.deepEqual(calls, []);
    } else {
      await prepareCardBatch(options);
      assert.deepEqual(calls, ["reassess", "add-reviewed-batch", "claim", "next"]);
    }
  }
});

async function repositoryFixture(t) {
  const directory = await mkdtemp(path.join(os.tmpdir(), "council4-landing-"));
  t.after(() => rm(directory, { recursive: true }));
  const remote = path.join(directory, "remote.git");
  const repo = path.join(directory, "repo");
  await mkdir(repo);
  await git(directory, ["init", "--bare", remote]);
  await git(repo, ["init", "-b", "main"]);
  await git(repo, ["config", "user.name", "Workflow tests"]);
  await git(repo, ["config", "user.email", "workflow-tests@example.invalid"]);
  await writeFile(path.join(repo, ".gitignore"), ".cardwork/\n");
  await writeFile(path.join(repo, "card.txt"), "baseline\n");
  await git(repo, ["add", "card.txt", ".gitignore"]);
  await git(repo, ["commit", "-m", "baseline"]);
  await git(repo, ["remote", "add", "origin", remote]);
  await git(repo, ["push", "-u", "origin", "main"]);
  const base = await git(repo, ["rev-parse", "HEAD"]);
  const work = { path: path.join(directory, "task"), base, branch: "task" };
  await git(repo, ["worktree", "add", "-b", "task", work.path, base]);
  await writeFile(path.join(work.path, "card.txt"), "implemented\n");
  const expected = await changes(work.path);
  await git(work.path, ["add", "card.txt"]);
  expected.tree = await git(work.path, ["write-tree"]);
  return { repo, remote, base, work, expected };
}

const remoteHead = f => git(f.repo, ["ls-remote", "origin", "refs/heads/main"]).then(out => out.split(/\s+/)[0]);

test("Resume arguments, retained units and seeding fail closed and preserve work", async t => {
  checkArgs({ mode: "produce", maxTasks: 2, resumeUnits: [{ runId: "run-1", index: 0 }, { runId: "run-1", index: 3 }] });
  for (const resumeUnits of [[], [{ runId: "../x", index: 0 }], [{ runId: "r", index: -1 }],
    [{ runId: "r", index: 0 }, { runId: "r", index: 0 }], [{ runId: "r", index: 0 }, { runId: "r", index: 1 }, { runId: "r", index: 2 }]]) {
    assert.throws(() => checkArgs({ mode: "produce", maxTasks: 2, resumeUnits }));
  }

  const f = await repositoryFixture(t);
  const runId = "old-run";
  const run = path.join(f.repo, ".cardwork", "workflows", runId);
  const retained = path.join(run, "work", "0");
  await git(f.repo, ["worktree", "add", "-b", "retained", retained, f.base]);
  await writeFile(path.join(retained, "card.txt"), "retained fix\n");
  await writeFile(path.join(retained, "new_test.go"), "package rules\n");
  const unit = { index: 0, task: { taskType: "engine", id: "gap-3287", issue: 3287, unitIndex: 0 }, status: "review_rejected",
    worktree: retained, result: { ...complete, gaps: [] }, verdict: { verdict: "changes_needed", findings: ["final"] } };
  const stages = [
    { unitIndex: 0, phase: "review", verdict: "changes_needed", findings: ["first"] },
    { unitIndex: 0, phase: "re_review", verdict: "changes_needed", findings: ["final"] },
  ];
  const writeState = units => writeFile(path.join(run, "state.json"), JSON.stringify({ units, stages }));
  await writeState([unit, { ...unit, index: 1, task: { taskType: "card", id: "b" } }, { ...unit, index: 2, status: "landed" },
    { ...unit, index: 3, worktree: f.work.path }]);
  const loaded = await retainedUnit(f.repo, { runId, index: 0 });
  assert.deepEqual(loaded.history, [{ round: 0, verdict: "changes_needed", findings: ["first"], preexisting: [], followUps: [] }]);
  for (const index of [1, 2, 3, 4]) await assert.rejects(retainedUnit(f.repo, { runId, index }));
  // Another top-level worktree of the repository (a new session) finds the run.
  assert.equal((await retainedUnit(f.work.path, { runId, index: 0 })).unit.worktree, retained);
  assert.equal((await earlierUnits(f.work.path, "current")).length, 4);
  await assert.rejects(retainedUnit(f.repo, { runId: "missing", index: 0 }), /No retained run/);

  // Main advanced independently; the resumed worktree gets both.
  await writeFile(path.join(f.repo, "other.txt"), "main moved\n");
  await git(f.repo, ["add", "other.txt"]);
  await git(f.repo, ["commit", "-m", "main moved"]);
  const head = await git(f.repo, ["rev-parse", "HEAD"]);
  const target = { path: path.join(path.dirname(f.repo), "resumed"), base: head };
  await git(f.repo, ["worktree", "add", "-b", "resumed", target.path, head]);
  const sourceStatus = await git(retained, ["status", "--porcelain"]);
  const checkpoint = await prepareResume(f.repo, { runId, index: 0 }, target);
  assert.deepEqual(JSON.parse(JSON.stringify(checkpoint)), checkpoint);
  assert.deepEqual(checkpoint.verdict, unit.verdict);
  assert.deepEqual(checkpoint.history, loaded.history);
  assert.deepEqual(checkpoint.task.resumedFrom, { runId, index: 0, status: "review_rejected", retainedBase: f.base });
  assert.equal(Object.hasOwn(checkpoint.task, "unitIndex"), false);
  assert.equal(await git(target.path, ["rev-parse", "HEAD"]), head);
  assert.deepEqual((await changes(target.path)).files, ["card.txt", "new_test.go"]);
  assert.equal(await readFile(path.join(target.path, "card.txt"), "utf8"), "retained fix\n");
  assert.equal(await readFile(path.join(target.path, "other.txt"), "utf8"), "main moved\n");
  assert.equal(await git(target.path, ["diff", "--cached", "--name-only"]), "");
  assert.equal(await git(retained, ["status", "--porcelain"]), sourceStatus);
  await assert.rejects(seedFromRetained(retained, target), /not clean/);

  // Conflicting main changes are left as conflict markers for an integration
  // repair, with both sides present and non-conflicting files applied.
  const clash = { path: path.join(path.dirname(f.repo), "clash"), base: null };
  await writeFile(path.join(f.repo, "card.txt"), "main changed card\n");
  await git(f.repo, ["commit", "-am", "conflict"]);
  clash.base = await git(f.repo, ["rev-parse", "HEAD"]);
  await git(f.repo, ["worktree", "add", "-b", "clash", clash.path, clash.base]);
  const conflicted = await seedFromRetained(retained, clash);
  assert.deepEqual(conflicted.conflicts, ["card.txt"]);
  const card = await readFile(path.join(clash.path, "card.txt"), "utf8");
  assert.match(card, /^<{7} [\s\S]*main changed card[\s\S]*retained fix[\s\S]*^>{7} /m);
  assert.ok(await readFile(path.join(clash.path, "new_test.go"), "utf8"));
  assert.equal(await git(clash.path, ["diff", "--cached", "--name-only"]), "");
  assert.equal(await git(retained, ["status", "--porcelain"]), sourceStatus);
  assert.deepEqual(await unresolvedConflicts(clash.path, ["card.txt", "missing.txt"]), ["card.txt"]);
  await writeFile(path.join(clash.path, "card.txt"), "main changed card\nretained fix\n");
  assert.deepEqual(await unresolvedConflicts(clash.path, ["card.txt"]), []);
});

test("Validation-failed units can be loaded without a verdict and retain all earlier reviews", async t => {
  const f = await repositoryFixture(t);
  const runId = "validation-run";
  const run = path.join(f.repo, ".cardwork", "workflows", runId);
  const retained = path.join(run, "work", "0");
  await git(f.repo, ["worktree", "add", "-b", "retained", retained, f.base]);
  await writeFile(path.join(retained, "card.txt"), "retained fix\n");
  await writeFile(path.join(retained, "new_test.go"), "package rules\n");
  const unit = { index: 0, task: { taskType: "engine", id: "gap-3287" }, status: "validation_failed",
    worktree: retained, result: complete, validation: { ok: false, error: "obsolete validation target" } };
  const writeState = (candidate, stages = []) =>
    writeFile(path.join(run, "state.json"), JSON.stringify({ units: [candidate], stages }));
  await writeState(unit);
  const loaded = await retainedUnit(f.repo, { runId, index: 0 });
  assert.equal(loaded.unit.status, "validation_failed");
  assert.equal(loaded.unit.verdict, undefined);
  assert.deepEqual(loaded.history, []);
  const stages = [
    { unitIndex: 0, phase: "review", verdict: "changes_needed", findings: ["first"] },
    { unitIndex: 0, phase: "re_review", verdict: "changes_needed", findings: ["last"] },
    { unitIndex: 1, phase: "review", verdict: "changes_needed", findings: ["another unit"] },
  ];
  await writeState(unit, stages);
  assert.deepEqual((await retainedUnit(f.repo, { runId, index: 0 })).history.map(round => round.findings),
    [["first"], ["last"]]);
  for (const overrides of [
    { status: "blocked" }, { status: "landed" }, { status: "ci_failed" },
    { status: "review_rejected" }, { task: { taskType: "card" } }, { worktree: f.work.path },
    { result: null }, { result: { ...complete, status: "blocked" } }, { result: { ...complete, evidence: [] } },
  ]) {
    await writeState({ ...unit, ...overrides });
    await assert.rejects(retainedUnit(f.repo, { runId, index: 0 }));
  }
  await writeState(unit, [
    { unitIndex: 0, taskId: "gap-3287", phase: "validation_fix", workerSlot: "escalation" },
    { unitIndex: 1, taskId: "gap-3287", phase: "implementation", workerSlot: "simple" },
  ]);
  const target = { path: path.join(path.dirname(f.repo), "resumed-validation"), base: f.base };
  await git(f.repo, ["worktree", "add", "-b", "resumed-validation", target.path, target.base]);
  const before = await changes(retained);
  const checkpoint = await prepareResume(f.repo, { runId, index: 0 }, target);
  assert.deepEqual(JSON.parse(JSON.stringify(checkpoint)), checkpoint);
  assert.equal(checkpoint.verdict, null);
  assert.deepEqual(checkpoint.result, complete);
  assert.deepEqual(checkpoint.history, []);
  assert.deepEqual(checkpoint.conflicts, []);
  assert.deepEqual(checkpoint.task.resumedFrom, { runId, index: 0, status: "validation_failed", retainedBase: f.base });
  assert.equal(stageRoute(policy, checkpoint.task, "integration_fix", 0, null, []).settings.model, "gpt-6.2-sol");
  assert.deepEqual((await changes(target.path)).files, ["card.txt", "new_test.go"]);
  assert.equal(await readFile(path.join(target.path, "new_test.go"), "utf8"), "package rules\n");
  assert.deepEqual(await changes(retained), before);
});

const required = { checks: ["Tests", "Race Tests"], reviewRequired: false };
const successfulChecks = head => ({
  head, statuses: [],
  runs: ["Tests", "Race Tests"].map((name, index) => ({
    id: index + 1, name, status: "completed", conclusion: "success", app: { slug: "github-actions" },
  })),
});

function landingServices(f) {
  const calls = { created: 0, merged: 0, validation: 0, review: 0, commands: [] };
  let pr = null;
  const services = {
    protection: async () => required,
    validate: async () => { calls.validation++; },
    reviewIntegration: async () => { calls.review++; },
    api: {
      find: async () => pr,
      create: async () => {
        calls.created++;
        pr = { number: 1, url: "https://github.com/test/repo/pull/1", state: "OPEN", isDraft: false,
          baseRefName: "main", mergeStateStatus: "CLEAN", reviewDecision: "" };
        return services.api.view();
      },
      view: async () => {
        if (!pr) throw new Error("PR does not exist");
        return { ...pr, headRefOid: await git(f.work.path, ["rev-parse", "HEAD"]),
          baseRefOid: await remoteHead(f) };
      },
      checks: async (_cwd, head) => successfulChecks(head),
      watch: async () => ({ status: "pending" }),
      failedLogs: async (_cwd, checks) => ({ checks, logs: ["Actual failing check log"],
        failures: checks.failed.map(check => ({ name: check.name, id: check.id, run: "9", infrastructure: null })),
        infrastructure: null }),
      settle: async () => true,
      rerunFailed: async () => true,
      merge: async (_cwd, _number, expectedHead) => {
        assert.equal(expectedHead, await git(f.work.path, ["rev-parse", "HEAD"]));
        calls.merged++;
        // Simulate GitHub's squash-merge server with a real temporary remote.
        await git(f.repo, ["fetch", "origin", f.work.branch]);
        await git(f.repo, ["merge", "--squash", expectedHead]);
        await git(f.repo, ["commit", "-m", "GitHub squash merge"]);
        await git(f.repo, ["push", "origin", "main"]);
        pr = { ...pr, state: "MERGED", mergeCommit: { oid: await remoteHead(f) } };
        return services.api.view();
      },
    },
    git: async (...args) => {
      calls.commands.push(args[1]);
      return git(...args);
    },
    calls,
  };
  return services;
}

test("CI watch waits for required check registration even when unrelated checks appear first", async () => {
  const waits = [];
  const api = pullRequestAPI(assert.fail, undefined, async ms => { waits.push(ms); });
  const head = "reviewed-head";
  api.view = async () => ({ headRefOid: head, state: "OPEN", baseRefName: "main", mergeStateStatus: "CLEAN" });
  const running = successfulChecks(head).runs.map(check => ({ ...check, status: "in_progress", conclusion: null }));
  const manual = { id: 3, name: "Manual", status: "completed", conclusion: "skipped" };
  const observations = [[], [manual], [manual, running[0]], running, successfulChecks(head).runs];
  let reads = 0;
  api.checks = async () => ({
    head, runs: observations[reads++],
    statuses: required.checks.map(context => ({ context, state: "success" })),
  });
  assert.equal((await api.watch("/repo", 42, head, required)).status, "ready");
  assert.equal(reads, 5);
  assert.deepEqual(waits, [15000, 15000, 15000, 30000]);
});

test("Missing registrations and stuck CI return distinct bounded pending reasons", async () => {
  const head = "reviewed-head";
  const pr = { headRefOid: head, state: "OPEN", baseRefName: "main", mergeStateStatus: "CLEAN" };
  const stuck = successfulChecks(head);
  stuck.statuses.push({ context: "extra CI", state: "pending" });
  for (const [checks, limit, reason] of [
    [{ head, runs: [], statuses: [] }, 24, /did not register.*Tests, Race Tests/],
    [stuck, 240, /still pending.*inspect the PR checks/],
  ]) {
    let waits = 0;
    const api = pullRequestAPI(assert.fail, undefined, async () => { assert.ok(++waits <= limit); });
    api.view = async () => pr;
    api.checks = async () => checks;
    const result = await api.watch("/repo", 42, head, required);
    assert.equal(waits, limit);
    assert.equal(result.status, "pending");
    assert.match(result.reason, reason);
    assert.ok(result.reason.includes(head));
  }
});

test("CI polling detects a changed head and propagates read errors and cancellation", async () => {
  for (const mode of ["head", "read", "cancel"]) {
    const head = "reviewed-head";
    const failure = new Error(mode);
    const controller = new AbortController();
    let waited = false;
    const api = pullRequestAPI(assert.fail, controller.signal,
      mode === "cancel" ? undefined : async () => { assert.equal(waited, false); waited = true; });
    api.view = async () => ({
      headRefOid: mode === "head" && waited ? "changed-head" : head,
      state: "OPEN", baseRefName: "main", mergeStateStatus: "CLEAN",
    });
    api.checks = async () => {
      if (mode === "read" && waited) throw failure;
      if (mode === "cancel") controller.abort();
      const checks = successfulChecks(head);
      checks.runs[1].status = "in_progress";
      return checks;
    };
    await assert.rejects(api.watch("/repo", 42, head, required),
      mode === "head" ? /expected open main-bound reviewed head/ :
        mode === "cancel" ? { name: "AbortError" } : failure);
  }
});

for (const [scenario, initial, conclusion] of [
  ["CI registers late and then passes", "missing", "success"],
  ["CI starts at the final merge gate and then fails", "success", "failure"],
]) {
  test(`Landing waits through queued and running checks when ${scenario}`, async t => {
    const f = await repositoryFixture(t);
    const services = landingServices(f);
    let reviewedHead;
    services.validate = async ({ head }) => { reviewedHead = head; };
    const observations = [initial, "queued", "in_progress", "in_progress"];
    services.api.checks = async (_cwd, head) => {
      assert.equal(head, reviewedHead);
      const state = observations.shift() ?? conclusion;
      if (state === "missing") return { head, runs: [], statuses: [] };
      const checks = successfulChecks(head);
      if (state === "queued" || state === "in_progress") {
        Object.assign(checks.runs[1], { status: state, conclusion: null });
      } else {
        checks.runs[1].conclusion = state;
      }
      return checks;
    };
    let waits = 0;
    services.api.watch = pullRequestAPI(assert.fail, undefined, async () => { waits++; }).watch;
    const result = await land(f.repo, f.work, { title: "card" }, f.expected, "session", undefined, services);
    assert.ok(waits >= 2);
    if (conclusion === "success") {
      assert.equal(result.published, true);
      assert.equal(services.calls.merged, 1);
    } else {
      assert.equal(result.status, "ci_failed");
      assert.equal(result.checks.failed[0].name, "Race Tests");
      assert.equal(services.calls.merged, 0);
    }
  });
}

for (const at of ["after CI finishes", "at the final merge gate"]) {
  test(`Landing waits for GitHub's merge status to settle ${at}`, async t => {
    const f = await repositoryFixture(t);
    const services = landingServices(f);
    const view = services.api.view;
    let openReads = 0;
    const mergeStates = ["BLOCKED", "UNKNOWN", "UNSTABLE", "CLEAN"];
    services.api.view = async (...args) => {
      const pr = await view(...args);
      if (pr.state === "OPEN" && ++openReads > 2) {
        return { ...pr, mergeStateStatus: mergeStates.shift() ?? "CLEAN" };
      }
      return pr;
    };
    if (at === "after CI finishes") {
      let firstRead = true;
      services.api.checks = async (_cwd, head) => {
        const checks = successfulChecks(head);
        if (firstRead) checks.runs[1].status = "in_progress";
        firstRead = false;
        return checks;
      };
      services.api.watch = pullRequestAPI(assert.fail, undefined, assert.fail).watch;
    }
    let waits = 0;
    services.wait = async () => {
      assert.equal(services.calls.merged, 0);
      waits++;
    };
    const result = await land(f.repo, f.work, { title: "card" }, f.expected, "session", undefined, services);
    assert.equal(result.published, true);
    assert.equal(waits, 3);
    assert.equal(services.calls.merged, 1);
  });
}

test("A persistently blocked PR stops polling after five minutes, including API latency", async t => {
  const f = await repositoryFixture(t);
  const services = landingServices(f);
  const view = services.api.view;
  services.api.view = async (...args) => ({ ...await view(...args), mergeStateStatus: "BLOCKED" });
  let elapsed = 0;
  const waits = [];
  services.now = () => elapsed;
  services.wait = async ms => {
    assert.ok(elapsed + ms <= 300_000);
    waits.push(ms);
    elapsed += ms;
  };
  const checks = services.api.checks;
  services.api.checks = async (...args) => {
    if (waits.length && elapsed < 300_000) elapsed += 1_000;
    return checks(...args);
  };
  const result = await land(f.repo, f.work, { title: "card" }, f.expected, "session", undefined, services);
  assert.equal(elapsed, 300_000);
  assert.equal(waits[0], 15_000);
  assert.equal(waits.at(-1), 12_000);
  assert.equal(result.published, false);
  assert.equal(result.status, "not_mergeable");
  assert.match(result.reason, /BLOCKED.*five minutes/);
  assert.equal(services.calls.merged, 0);
});

test("Landing waits briefly when GitHub reports a stale ancestor PR head right after push, but rejects foreign heads immediately", async t => {
  const f = await repositoryFixture(t);
  const waits = [];
  const services = landingServices(f);
  services.wait = async ms => { waits.push(ms); };
  const baseView = services.api.view;
  let staleReads = 3; // create() calls view() once, then two post-push reads return f.base
  services.api.view = async (cwd, number) => {
    const pr = await baseView(cwd, number);
    return staleReads-- > 0 ? { ...pr, headRefOid: f.base } : pr;
  };
  const landed = await land(f.repo, f.work, { title: "stale sync" }, f.expected, "session", undefined, services);
  assert.equal(landed.published, true);
  assert.deepEqual(waits, [3000, 3000]);

  const g = await repositoryFixture(t);
  const foreignWaits = [];
  const foreignServices = landingServices(g);
  foreignServices.wait = async ms => { foreignWaits.push(ms); };
  const foreignBaseView = foreignServices.api.view;
  foreignServices.api.view = async (cwd, number) => ({ ...(await foreignBaseView(cwd, number)), headRefOid: "f".repeat(40) });
  await assert.rejects(land(g.repo, g.work, { title: "foreign head" }, g.expected, "session", undefined, foreignServices),
    /expected open main-bound reviewed head/);
  assert.deepEqual(foreignWaits, []);
});

test("Landing publishes only a PR branch and verifies CI before squash merge; replay is idempotent", async t => {
  const f = await repositoryFixture(t);
  const services = landingServices(f);
  const first = await land(f.repo, f.work, { title: "Implement card" }, f.expected, "session", undefined, services);
  assert.equal(first.published, true);
  assert.equal(await remoteHead(f), first.commit);
  const replay = await land(f.repo, f.work, { title: "Implement card" }, f.expected, "session", undefined, services);
  assert.equal(replay.commit, first.commit);
  assert.equal(services.calls.created, 1);
  assert.equal(services.calls.merged, 1);
  assert.equal(services.calls.validation, 1);
  const pushes = services.calls.commands.filter(command => command[0] === "push");
  assert.ok(pushes.length);
  assert.ok(pushes.every(command => command.at(-1) === "HEAD:refs/heads/task"));
  await checkCoordinator(f.work.path, first.head, first.main);
  // Main advancing after a squash merge or clean sync merge must not strand a clean coordinator worktree.
  await writeFile(path.join(f.repo, "later.txt"), "later main change\n");
  await git(f.repo, ["add", "later.txt"]);
  await git(f.repo, ["commit", "-m", "later main commit"]);
  const laterMain = await git(f.repo, ["rev-parse", "HEAD"]);
  await checkCoordinator(f.work.path, first.head, laterMain);
  await git(f.work.path, ["merge", "--no-edit", laterMain]);
  const syncedHead = await git(f.work.path, ["rev-parse", "HEAD"]);
  await writeFile(path.join(f.repo, "later2.txt"), "second main change\n");
  await git(f.repo, ["add", "later2.txt"]);
  await git(f.repo, ["commit", "-m", "second main commit"]);
  const evenLaterMain = await git(f.repo, ["rev-parse", "HEAD"]);
  await checkCoordinator(f.work.path, syncedHead, evenLaterMain);
  await writeFile(path.join(f.work.path, "unpublished.txt"), "unlanded work\n");
  await git(f.work.path, ["add", "unpublished.txt"]);
  await git(f.work.path, ["commit", "-m", "unpublished"]);
  await assert.rejects(checkCoordinator(f.work.path, await git(f.work.path, ["rev-parse", "HEAD"]), evenLaterMain), /unlanded/);
});

test("removeLandedWorktree deletes the task worktree and local branch idempotently without touching the coordinator", async t => {
  const f = await repositoryFixture(t);
  await assert.rejects(removeLandedWorktree(f.repo, { path: f.repo, branch: "main" }), /coordinator/);
  assert.deepEqual(await removeLandedWorktree(f.repo, f.work), { removedWorktree: true, deletedBranch: true });
  // Idempotent on replay and returns a JSON-serializable result for ctx.step.
  assert.deepEqual(await removeLandedWorktree(f.repo, f.work), { removedWorktree: false, deletedBranch: false });
  const listing = await git(f.repo, ["worktree", "list", "--porcelain"]);
  assert.ok(!listing.includes(f.work.path));
  assert.equal(await git(f.repo, ["for-each-ref", "--format=%(refname)", `refs/heads/${f.work.branch}`]), "");
  // Cleanup guard preserves worktrees for partial card batches and repairs that emit blockedCards: [].
  const blocked = [{ oracleId: "b", gap: 42, reason: "r", evidence: "e" }];
  assert.deepEqual(carryGaps({ gaps: [], blockedCards: blocked }, { status: "complete", gaps: [], blockedCards: [] }).blockedCards, blocked);
  const claim = { cards: [{ oracleId: "a" }, { oracleId: "b" }] };
  assert.equal(canRemoveLandedWorktree(null, { result: { blockedCards: [] } }), true);
  assert.equal(canRemoveLandedWorktree(claim, { result: { blockedCards: [] },
    prepared: { delivered: { newlySupported: [{ oracleId: "a" }], existingSupportVerified: [{ oracleId: "b" }] } } }), true);
  assert.equal(canRemoveLandedWorktree(claim, { result: { blockedCards: blocked },
    prepared: { delivered: { newlySupported: [{ oracleId: "a" }], existingSupportVerified: [] } } }), false);
  assert.equal(canRemoveLandedWorktree(claim, { result: { blockedCards: [] },
    prepared: { delivered: { newlySupported: [{ oracleId: "a" }], existingSupportVerified: [] } } }), false);
});

test("Changed submission and unreviewed crash commits reject publication", async t => {
  const f = await repositoryFixture(t);
  const services = landingServices(f);
  await writeFile(path.join(f.work.path, "card.txt"), "different\n");
  await assert.rejects(land(f.repo, f.work, { title: "bad" }, f.expected, "session", undefined, services), /Reviewed content/);
  assert.equal(await remoteHead(f), f.base);
  await git(f.work.path, ["add", "card.txt"]);
  await git(f.work.path, ["commit", "-m", "unreviewed\n\nCopilot-Session: session"]);
  await assert.rejects(land(f.repo, f.work, { title: "bad" }, f.expected, "session", undefined, services), /Unexpected task/);
});

test("Review fingerprints do not change when new, renamed, binary and executable files are staged", async t => {
  const f = await repositoryFixture(t);
  await writeFile(path.join(f.work.path, "new.txt"), "new card source\n");
  await writeFile(path.join(f.work.path, "empty.txt"), "");
  await writeFile(path.join(f.work.path, "binary.dat"), Buffer.from([0, 255, 0, 128]));
  await writeFile(path.join(f.work.path, "tool.sh"), "#!/bin/sh\nexit 0\n");
  await chmod(path.join(f.work.path, "tool.sh"), 0o755);
  await rename(path.join(f.work.path, "card.txt"), path.join(f.work.path, "renamed.txt"));
  const before = await changes(f.work.path);
  await git(f.work.path, ["add", "--", ...before.files]);
  assert.deepEqual(await changes(f.work.path), before);
  await git(f.work.path, ["restore", "--staged", "--", ...before.files]);
  assert.deepEqual(await changes(f.work.path), before);
  await chmod(path.join(f.work.path, "tool.sh"), 0o644);
  assert.notEqual((await changes(f.work.path)).digest, before.digest);
  await chmod(path.join(f.work.path, "tool.sh"), 0o755);
  assert.deepEqual(await changes(f.work.path), before);
  await rm(path.join(f.work.path, "empty.txt"));
  assert.notEqual((await changes(f.work.path)).digest, before.digest);
  await writeFile(path.join(f.work.path, "empty.txt"), "");
  assert.deepEqual(await changes(f.work.path), before);
  await writeFile(path.join(f.work.path, "new.txt"), "different, unreviewed source\n");
  assert.notEqual((await changes(f.work.path)).digest, before.digest);
});

test("A prepared tree with a staged rename and new file lands without losing its review fingerprint", async t => {
  const f = await repositoryFixture(t);
  await git(f.work.path, ["mv", "card.txt", "renamed.txt"]);
  await writeFile(path.join(f.work.path, "new-card.txt"), "real new card\n");
  const expected = await changes(f.work.path);
  expected.tree = await stageReviewedTree(f.work.path, expected.files);
  assert.deepEqual(await changes(f.work.path), { files: expected.files, digest: expected.digest });
  assert.deepEqual((await git(f.work.path, ["diff", "--cached", "--no-renames", "--name-status"])).split("\n"),
    ["D\tcard.txt", "A\tnew-card.txt", "A\trenamed.txt"]);
  const services = landingServices(f);
  const result = await land(f.repo, f.work, { title: "rename and add" }, expected, "session", undefined, services);
  assert.equal(result.published, true);
  assert.equal(await git(f.repo, ["rev-parse", `${result.commit}^{tree}`]), expected.tree);
});

test("Preparing a reviewed tree rejects unrelated staged changes", async t => {
  const f = await repositoryFixture(t);
  await writeFile(path.join(f.work.path, "unreviewed.txt"), "not part of the review\n");
  await git(f.work.path, ["add", "unreviewed.txt"]);
  await assert.rejects(stageReviewedTree(f.work.path, f.expected.files), /outside the reviewed paths/);
});

test("New main is merged locally and changed integration is reviewed and validated before PR", async t => {
  const race = await repositoryFixture(t);
  const services = landingServices(race);
  await writeFile(path.join(race.repo, "other.txt"), "other writer\n");
  await git(race.repo, ["add", "other.txt"]);
  await git(race.repo, ["commit", "-m", "concurrent"]);
  await git(race.repo, ["push", "origin", "main"]);
  const main = await remoteHead(race);
  const result = await land(race.repo, race.work, { title: "card" }, race.expected, "session", undefined, services);
  assert.equal(result.published, true);
  assert.equal(services.calls.review, 1);
  assert.equal(services.calls.validation, 1);
  assert.equal(await git(race.repo, ["merge-base", result.commit, main]), main);
});

test("CI fixes change the PR head, rerun validation and require fresh successful CI", async t => {
  const f = await repositoryFixture(t);
  const services = landingServices(f);
  let initialHead;
  let fixed = false;
  services.api.checks = async (_cwd, head) => {
    initialHead ??= head;
    const checks = successfulChecks(head);
    if (head === initialHead) checks.runs[1].conclusion = "failure";
    return checks;
  };
  services.fixCI = async feedback => {
    assert.equal(feedback.head, initialHead);
    assert.ok(feedback.logs[0].includes("failing"));
    await writeFile(path.join(f.work.path, "card.txt"), "fixed actual CI problem\n");
    fixed = true;
  };
  const result = await land(f.repo, f.work, { title: "card" }, f.expected, "session", undefined, services);
  assert.ok(fixed);
  assert.equal(result.ciFixes, 1);
  assert.notEqual(result.head, initialHead);
  assert.equal(services.calls.validation, 2);
  assert.equal(services.calls.created, 1);
});

test("Failed job evidence is per job, survives missing logs and classifies infrastructure", async () => {
  const commands = [];
  const api = pullRequestAPI(async (_cwd, _executable, args) => {
    commands.push(args.join(" "));
    if (args[1].endsWith("/jobs/11/logs")) throw new Error("HTTP 404: log not found");
    if (args[1].endsWith("/jobs/12/logs")) return "x".repeat(40000) + "--- FAIL: TestCard";
    if (args[1].endsWith("/check-runs/11/annotations")) {
      return JSON.stringify([{ message: "The hosted runner lost communication with the server." }]);
    }
    if (args[1].endsWith("/check-runs/12/annotations")) return "[]";
    assert.fail(`unexpected ${args.join(" ")}`);
  });
  const actions = (id, name) => ({ id, name, app: { slug: "github-actions" },
    html_url: `https://github.com/natefinch/council4/actions/runs/7/job/${id}` });
  const runner = await api.failedLogs("/repo", { failed: [actions(11, "Race Tests")] });
  assert.equal(runner.infrastructure, "runner");
  assert.match(runner.logs[0], /log unavailable: HTTP 404/);
  assert.deepEqual(runner.failures, [{ name: "Race Tests", run: "7", id: 11, infrastructure: "runner",
    annotations: ["The hosted runner lost communication with the server."] }]);
  const mixed = await api.failedLogs("/repo", { failed: [actions(11, "Race Tests"), actions(12, "Tests")] });
  assert.equal(mixed.infrastructure, null);
  assert.ok(mixed.logs[1].endsWith("--- FAIL: TestCard"));
  assert.ok(mixed.logs[1].length < 33000);
  assert.ok(commands.every(command => !command.startsWith("run view")));
  assert.equal(classifyInfrastructure("recent account payments have failed"), "billing");
  assert.equal(classifyInfrastructure("write /tmp/x: No space left on device"), "runner");
  assert.equal(classifyInfrastructure("--- FAIL: TestCard"), null);
});

test("A merge whose response is lost counts only if GitHub merged that exact head", async () => {
  const view = state => JSON.stringify({ number: 5, state, headRefOid: "h", mergeCommit: state === "MERGED" ? { oid: "m" } : null });
  const reset = new Error("read: connection reset by peer");
  const api = (state, viewFails = false) => pullRequestAPI(async (_cwd, _executable, args) => {
    if (args[1] === "merge") throw reset;
    if (viewFails) throw new Error("offline");
    return view(state);
  }, undefined, async () => {});
  assert.equal((await api("MERGED").merge("/repo", 5, "h")).mergeCommit.oid, "m");
  await assert.rejects(api("OPEN").merge("/repo", 5, "h"), /connection reset/);
  await assert.rejects(api("MERGED").merge("/repo", 5, "other"), /connection reset/);
  await assert.rejects(api("MERGED", true).merge("/repo", 5, "h"), /connection reset/);
});

test("Rerun waits for replacement check runs before reporting registration", async () => {
  const commands = [];
  let reads = 0;
  const api = pullRequestAPI(async (_cwd, _executable, args) => { commands.push(args.join(" ")); return ""; },
    undefined, async () => {});
  api.checks = async () => ({ head: "h", statuses: [], runs: reads++ < 2 ?
    [{ id: 11, name: "Race Tests", status: "completed", conclusion: "failure" }] :
    [{ id: 11, name: "Race Tests", status: "completed", conclusion: "failure" },
      { id: 13, name: "Race Tests", status: "queued", conclusion: null }] });
  assert.equal(await api.rerunFailed("/repo", "h", [{ name: "Race Tests", id: 11, run: "7" }]), true);
  assert.equal(reads, 3);
  assert.deepEqual(commands, ["run rerun 7 --repo natefinch/council4 --failed"]);
});

function infrastructureLanding(f, kinds) {
  const services = landingServices(f);
  let attempt = 0;
  const reruns = [];
  services.api.checks = async (_cwd, head) => {
    const checks = successfulChecks(head);
    const kind = kinds[attempt];
    if (kind && kind !== "pending_real") checks.runs[1].conclusion = "failure";
    if (kind === "pending_real") checks.runs[0].conclusion = "failure";
    checks.runs[1].id += attempt * 10;
    return checks;
  };
  services.api.failedLogs = async (_cwd, checks) => {
    const infrastructure = kinds[attempt] === "pending_real" ? null : kinds[attempt];
    return { checks, logs: ["evidence"], infrastructure,
      failures: checks.failed.map(check => ({ name: check.name, id: check.id, run: "7", infrastructure })) };
  };
  services.api.rerunFailed = async (_cwd, _head, failures) => {
    reruns.push(failures.map(failure => failure.id));
    attempt++;
    return true;
  };
  services.fixCI = async () => assert.fail("Infrastructure failures must not invoke the CI fixer");
  return { services, reruns };
}

test("Infrastructure CI failures rerun failed jobs without the CI fixer, within a bound", async t => {
  const f = await repositoryFixture(t);
  const { services, reruns } = infrastructureLanding(f, ["runner"]);
  let settled = 0;
  services.api.settle = async () => { settled++; return true; };
  const result = await land(f.repo, f.work, { title: "card" }, f.expected, "session", undefined, services);
  assert.equal(result.published, true);
  assert.equal(settled, 1);
  assert.deepEqual(reruns, [[2]]);
  assert.equal(result.ciFixes, 0);

  const g = await repositoryFixture(t);
  const exhausted = infrastructureLanding(g, ["runner", "runner", "runner"]);
  const failed = await land(g.repo, g.work, { title: "card" }, g.expected, "session", undefined, exhausted.services);
  assert.equal(failed.status, "ci_failed");
  assert.match(failed.reason, /infrastructure/);
  assert.equal(exhausted.reruns.length, 2);
  assert.equal(exhausted.services.calls.merged, 0);
});

test("Billing failures pause the landing and resuming reruns the blocked jobs", async t => {
  const f = await repositoryFixture(t);
  const { services, reruns } = infrastructureLanding(f, ["billing"]);
  const blocked = await land(f.repo, f.work, { title: "card" }, f.expected, "session", undefined, services);
  assert.equal(blocked.status, "ci_blocked");
  assert.equal(reruns.length, 0);
  const resumed = await land(f.repo, f.work, { title: "card" }, f.expected, "session", undefined, services);
  assert.equal(resumed.published, true);
  assert.deepEqual(reruns, [[2]]);
});

test("Infrastructure failures wait for sibling jobs and defer to a real sibling failure", async t => {
  const f = await repositoryFixture(t);
  const services = landingServices(f);
  let settled = false;
  let initialHead;
  services.api.checks = async (_cwd, head) => {
    initialHead ??= head;
    const checks = successfulChecks(head);
    if (head !== initialHead) return checks;
    checks.runs[1].conclusion = "failure";
    if (settled) checks.runs[0].conclusion = "failure";
    else Object.assign(checks.runs[0], { status: "in_progress", conclusion: null });
    return checks;
  };
  services.api.failedLogs = async (_cwd, checks) => {
    const real = checks.failed.some(check => check.name === "Tests");
    return { checks, logs: ["evidence"], infrastructure: real ? null : "runner",
      failures: checks.failed.map(check => ({ name: check.name, id: check.id, run: "7",
        infrastructure: check.name === "Tests" ? null : "runner" })) };
  };
  services.api.settle = async () => { settled = true; return true; };
  services.api.rerunFailed = async () => assert.fail("A real sibling failure must not be rerun");
  let fixed = 0;
  services.fixCI = async () => {
    fixed++;
    await writeFile(path.join(f.work.path, "card.txt"), "fixed real failure\n");
  };
  const result = await land(f.repo, f.work, { title: "card" }, f.expected, "session", undefined, services);
  assert.equal(result.published, true);
  assert.equal(fixed, 1);
});

test("Failed or missing CI, external review and nonmergeable PRs never merge", async t => {
  for (const mode of ["failure", "missing", "pending", "approval", "conflict", "stale"]) {
    const f = await repositoryFixture(t);
    const services = landingServices(f);
    services.wait = assert.fail;
    if (mode === "failure") services.api.checks = async (_cwd, head) => {
      const checks = successfulChecks(head);
      checks.runs[1].conclusion = "failure";
      return checks;
    };
    if (mode === "missing") services.api.checks = async (_cwd, head) => ({ head, runs: [], statuses: [] });
    if (mode === "pending") services.api.checks = async (_cwd, head) => {
      const checks = successfulChecks(head);
      checks.runs[1].status = "in_progress";
      return checks;
    };
    const view = services.api.view;
    if (mode === "approval") services.api.view = async () => ({ ...await view(), reviewDecision: "CHANGES_REQUESTED" });
    if (mode === "conflict") services.api.view = async () => ({ ...await view(), mergeStateStatus: "DIRTY" });
    if (mode === "stale") services.api.checks = async () => successfulChecks("some-other-head");
    if (mode === "stale") {
      await assert.rejects(land(f.repo, f.work, { title: "card" }, f.expected, "session", undefined, services), /stale commit/);
    } else {
      const result = await land(f.repo, f.work, { title: "card" }, f.expected, "session", undefined, services);
      assert.equal(result.published, false);
    }
    assert.equal(services.calls.merged, 0);
    assert.equal(await remoteHead(f), f.base);
  }
});

test("Pending PR resume reuses its checkpoint without duplicate PR or validation", async t => {
  const f = await repositoryFixture(t);
  const services = landingServices(f);
  services.api.checks = async (_cwd, head) => ({ head, runs: [], statuses: [] });
  const first = await land(f.repo, f.work, { title: "card" }, f.expected, "session", undefined, services);
  assert.equal(first.status, "pending");
  services.api.checks = async (_cwd, head) => successfulChecks(head);
  const resumed = await land(f.repo, f.work, { title: "card" }, f.expected, "session", undefined, services);
  assert.equal(resumed.published, true);
  assert.equal(services.calls.created, 1);
  assert.equal(services.calls.validation, 1);
});

test("The next unit is drafted during CI and continues on the squash without delaying the merge", async t => {
  const f = await repositoryFixture(t);
  const services = landingServices(f);
  const started = Promise.withResolvers(), merged = Promise.withResolvers();
  const directory = path.join(path.dirname(f.repo), "run");
  let early, calls = 0, watches = 0;
  services.prepareNext = async head => {
    calls++;
    const work = await earlyWorkspace(f.repo, directory, "run", 1, head);
    started.resolve();
    assert.equal(await readFile(path.join(work.path, "card.txt"), "utf8"), "implemented\n");
    await merged.promise;
    await writeFile(path.join(work.path, "next.txt"), "drafted during CI\n");
    early = { index: 1, slot: "1-early", work };
  };
  services.api.checks = async (_cwd, head) => {
    const checks = successfulChecks(head);
    if (watches < 2) checks.runs[1].status = "in_progress";
    return checks;
  };
  services.api.watch = async () => {
    await started.promise;
    assert.equal(services.calls.merged, 0);
    watches++;
    return { status: "ready" };
  };
  const merge = services.api.merge;
  services.api.merge = async (...args) => {
    const pr = await merge(...args);
    merged.resolve();
    return pr;
  };
  const landing = await land(f.repo, f.work, { title: "card" }, f.expected, "session", undefined, services);
  assert.equal(watches, 2);
  assert.equal(calls, 1);
  assert.equal(services.calls.merged, 1);
  const before = await changes(early.work.path);
  const work = await adoptEarly(f.repo, directory, early, landing);
  assert.equal(work.base, landing.commit);
  assert.equal(await git(work.path, ["rev-parse", "HEAD"]), landing.commit);
  assert.deepEqual(await changes(work.path), before);
  assert.deepEqual(before.files, ["next.txt"]);
  // A crash after the move adopts the same work again.
  assert.deepEqual(await adoptEarly(f.repo, directory, early, landing), work);
});

test("A draft from a commit that did not land unchanged is kept aside, not adopted", async t => {
  for (const mode of ["unpublished", "repaired head", "different tree"]) {
    const f = await repositoryFixture(t);
    const directory = path.join(path.dirname(f.repo), "run");
    const work = await earlyWorkspace(f.repo, directory, "run", 1, f.base);
    await writeFile(path.join(work.path, "next.txt"), "draft\n");
    const other = await git(f.repo, ["commit-tree", await git(f.work.path, ["write-tree"]), "-p", f.base, "-m", "other"]);
    await writeFile(path.join(f.repo, "other.txt"), "x\n");
    await git(f.repo, ["add", "other.txt"]);
    const changed = await git(f.repo, ["commit-tree", await git(f.repo, ["write-tree"]), "-p", f.base, "-m", "changed"]);
    const landing = mode === "unpublished" ? { published: false, status: "ci_failed", head: f.base } :
      mode === "repaired head" ? { published: true, head: other, commit: other } :
        { published: true, head: f.base, commit: changed };
    const early = { index: 1, slot: "1-early", work };
    assert.equal(await adoptEarly(f.repo, directory, early, landing), null, mode);
    assert.equal(await readFile(path.join(directory, "early", "1", "next.txt"), "utf8"), "draft\n");
    // Its place and branch name are free for the replacement unit.
    const replacement = await earlyWorkspace(f.repo, directory, "run", 1, f.base);
    assert.deepEqual((await changes(replacement.path)).files, []);
    assert.equal(await adoptEarly(f.repo, directory, early, landing), null, "replay");
  }
});

test("An interrupted early start never becomes the next unit's checkout", async t => {
  for (const mode of ["uncommitted draft", "worker commit", "clean unmerged head"]) {
    const f = await repositoryFixture(t);
    const directory = path.join(path.dirname(f.repo), "run");
    await git(f.work.path, ["commit", "-m", "pending PR head"]);
    const head = await git(f.work.path, ["rev-parse", "HEAD"]);
    const work = await earlyWorkspace(f.repo, directory, "run", 1, head);
    if (mode !== "clean unmerged head") await writeFile(path.join(work.path, "next.txt"), "half done\n");
    // Resuming on the same commit continues that draft.
    assert.deepEqual(await earlyWorkspace(f.repo, directory, "run", 1, head), work);
    if (mode === "worker commit") {
      await git(work.path, ["add", "next.txt"]);
      await git(work.path, ["commit", "-m", "unreviewed"]);
    }
    const retired = await clearLeftover(f.repo, directory, "run", 1);
    assert.ok(retired, mode);
    if (mode !== "clean unmerged head") assert.equal(await readFile(path.join(retired, "next.txt"), "utf8"), "half done\n");
    const fresh = await earlyWorkspace(f.repo, directory, "run", 1, f.base);
    assert.equal(await clearLeftover(f.repo, directory, "run", 1), null, "a clean checkout of main is kept");
    // A landing that moved on to a newer commit replaces the draft too.
    await writeFile(path.join(fresh.path, "next.txt"), "older\n");
    const moved = await earlyWorkspace(f.repo, directory, "run", 1, head);
    assert.equal(await git(moved.path, ["rev-parse", "HEAD"]), head);
    assert.deepEqual((await changes(moved.path)).files, []);
    assert.equal(await readFile(path.join(directory, "early", "1-2", "next.txt"), "utf8"), "older\n");
    assert.equal(await retiredDrafts(directory, 1), 2);
    assert.equal(await retiredDrafts(directory, 2), 0);
  }
});

test("A branch left without its worktree does not block the next start", async t => {
  const f = await repositoryFixture(t);
  const directory = path.join(path.dirname(f.repo), "run"), branch = "council4-production/run/1";
  for (const start of [() => earlyWorkspace(f.repo, directory, "run", 1, f.base),
    async () => {
      assert.equal(await clearLeftover(f.repo, directory, "run", 1), null);
      return earlyWorkspace(f.repo, directory, "run", 1, f.base);
    }]) {
    await git(f.repo, ["branch", branch, f.base]);
    const work = await start();
    assert.equal(await git(work.path, ["branch", "--show-current"]), branch);
    await git(f.repo, ["worktree", "remove", work.path]);
    await git(f.repo, ["branch", "-D", branch]);
  }
});

test("A set-aside family is used up only by a recorded attempt", () => {
  const families = [{ oracleId: "a", ids: ["a", "b"] }, { oracleId: "c", ids: ["c"] }];
  const unit = (status, oracleId) => ({ status, task: { taskType: "card", triage: { oracleId } } });
  assert.deepEqual(settleFamilies(families, { status: "landed", task: { taskType: "card" } }), families);
  assert.deepEqual(settleFamilies(families, unit("blocked", "a")), [{ ...families[0], tried: true }, families[1]]);
  assert.deepEqual(settleFamilies(families, unit("landed", "a")), [families[1]]);
  assert.deepEqual(settleFamilies(undefined, unit("landed", "a")), []);
});

test("Landing repeats validation unless the exact validated tree is still on the same base", () => {
  const same = { main: "m", base: "m", tree: "t", validatedTree: "t" };
  assert.ok(alreadyValidated(same));
  for (const change of [{ main: "newer" }, { tree: "merged" }, { repair: true }, { tree: "", validatedTree: "" }]) {
    assert.ok(!alreadyValidated({ ...same, ...change }), JSON.stringify(change));
  }
});

test("No speculative selection beyond scope or ahead of a resume, Engine return or blocked handoff", () => {
  const args = { maxTasks: 2 }, task = { taskType: "card" };
  assert.ok(canPrepareNext(args, 0, task, []));
  assert.ok(!canPrepareNext(args, 1, task, []));
  assert.ok(!canPrepareNext({ ...args, resumeUnits: [{}, {}] }, 0, task, []));
  assert.ok(!canPrepareNext({ ...args, blockersOnly: true }, 0, task, []));
  assert.ok(!canPrepareNext(args, 0, { taskType: "engine" }, []));
  assert.ok(!canPrepareNext(args, 0, task, [{ oracleId: "a", gap: 123 }]));
});

test("Interrupted merge and CI-fix commit resume only their exact journaled transition", async t => {
  for (const mode of ["merge", "ci_commit"]) {
    const f = await repositoryFixture(t);
    const services = landingServices(f);
    if (mode === "merge") {
      await writeFile(path.join(f.repo, "other.txt"), "concurrent main\n");
      await git(f.repo, ["add", "other.txt"]);
      await git(f.repo, ["commit", "-m", "main progressed"]);
      await git(f.repo, ["push", "origin", "main"]);
    } else {
      let firstHead;
      services.api.checks = async (_cwd, head) => {
        firstHead ??= head;
        const checks = successfulChecks(head);
        if (head === firstHead) checks.runs[1].conclusion = "failure";
        return checks;
      };
      services.fixCI = async () => writeFile(path.join(f.work.path, "card.txt"), "reviewed repair\n");
    }
    const original = services.git;
    let interrupted = false;
    services.git = async (...args) => {
      const result = await original(...args);
      if (!interrupted && args[0] === f.work.path &&
          (mode === "merge" && args[1][0] === "merge" ||
           mode === "ci_commit" && args[1][0] === "commit" && args[1][2].startsWith("Fix CI:"))) {
        interrupted = true;
        throw new Error("interrupted after Git succeeded");
      }
      return result;
    };
    await assert.rejects(land(f.repo, f.work, { title: "card" }, f.expected, "session", undefined, services), /interrupted after/);
    const result = await land(f.repo, f.work, { title: "card" }, f.expected, "session", undefined, services);
    assert.equal(result.published, true);
    assert.equal(services.calls.created, 1);
    assert.equal(services.calls.merged, 1);
    if (mode === "merge") assert.equal(services.calls.review, 1);
  }
});

test("Exact-head checks require real Actions tests and reject skipped required checks", () => {
  const pr = { state: "OPEN", baseRefName: "main", headRefOid: "head", isDraft: false, mergeStateStatus: "CLEAN", reviewDecision: "" };
  assert.equal(assessChecks(pr, successfulChecks("head"), required, "head").status, "ready");
  const skipped = successfulChecks("head");
  skipped.runs[1].conclusion = "skipped";
  assert.equal(assessChecks(pr, skipped, required, "head").status, "failed");
  const forged = successfulChecks("head");
  forged.runs[1].app.slug = "not-actions";
  assert.throws(() => assessChecks(pr, forged, required, "head"), /not a GitHub Actions/);
});

test("Reports show every review round, falling back to a legacy final verdict", async t => {
  const directory = await mkdtemp(path.join(os.tmpdir(), "council4-report-"));
  t.after(() => rm(directory, { recursive: true }));
  const stages = [
    { label: "engine/1/unit-0/implementation/0", unitIndex: 0, phase: "implementation", round: 0, outcome: "returned" },
    { label: "engine/1/unit-0/review/0", unitIndex: 0, phase: "review", round: 0, verdict: "changes_needed", findings: ["wrong | controller"] },
    { label: "engine/1/unit-0/re_review/1", unitIndex: 0, phase: "re_review", round: 1, verdict: "approve", findings: [] },
  ];
  const units = [
    { index: 0, task: { taskType: "engine", id: "gap-1" }, status: "landed" },
    { index: 1, task: { taskType: "engine", id: "gap-2", issue: 2, waitingCards: [{ name: "Starbreach Whale" }] },
      status: "review_rejected", reason: "Repair round limit reached", worktree: "/retained", result: complete,
      verdict: { verdict: "changes_needed", findings: ["legacy finding"] } },
    { index: 2, task: { taskType: "card", id: "batch" }, status: "blocked" },
    { index: 3, task: { taskType: "card", id: "handoff" }, status: "blocked",
      result: { status: "blocked", blockedCards: [{ gap: 2 }] } },
  ];
  assert.deepEqual(reviewHistory(units[0], stages).map(r => [r.phase, r.round, r.verdict]),
    [["review", 0, "changes_needed"], ["re_review", 1, "approve"]]);
  assert.deepEqual(reviewHistory(units[1], stages), [{ phase: "final review", round: null, verdict: "changes_needed", findings: ["legacy finding"] }]);
  assert.deepEqual(reviewHistory(units[2], stages), []);
  writeReport(directory, { runId: "r", policyVersion: "1.10.0", runtimeStatus: "running", outcome: "partial",
    finishedAt: "2026-10-28T13:52:00Z", runtimeAic: 36,
    reconciliation: "matched", unallocatedNanoAiu: 0,
    groups: [{ unitIndex: 2, taskType: "card", observedAic: 1 }, { unitIndex: 1, taskType: "engine", observedAic: 30 }],
    stages, units, note: "" });
  const markdown = await readFile(path.join(directory, "report.md"), "utf8");
  assert.match(markdown, /status: \*\*partial\*\* · finished: 2026-10-28T13:52:00Z/);
  assert.match(markdown, /- engine \/ gap-1: \*\*landed\*\*\n  - review 0: \*\*changes_needed\*\*\n    - wrong \\\| controller\n  - re_review 1: \*\*approve\*\*\n/);
  assert.match(markdown, /- engine \/ gap-2: \*\*review_rejected\*\*\n  - final review: \*\*changes_needed\*\*\n    - legacy finding\n/);
  assert.match(markdown, /- card \/ batch: \*\*blocked\*\*\n/);
  assert.match(markdown, /Needs attention \(2\)[\s\S]*Unit 1 — review_rejected[\s\S]*30\.00 AIC[\s\S]*Waiting: Starbreach Whale[\s\S]*Resume:[\s\S]*Unit 2 — blocked/);
  const report = JSON.parse(await readFile(path.join(directory, "report.json"), "utf8"));
  assert.deepEqual(report.attention.map(unit => unit.index), [1, 2]);
  assert.equal(report.reviewMetrics.attentionAic, 31);
  const result = productionResult({ status: "partial", attention: attentionUnits(report), units });
  assert.deepEqual(result.attention, report.attention);
  assert.ok(!Object.hasOwn(result.attention[1], "issue"));
});

test("Configuration identity rejects changed workflow resume before execution", async () => {
  // This is read-only preflight, so it is valid even while CI runs the tests.
  await assert.rejects(runProduction({
    args: { mode: "preflight" },
    step: async () => ({ revision: "old-incompatible-code" }),
  }), /changed since this run/);
});

test("Agents are started with the policy's explicit model, effort and context tier", async t => {
  const runId = `test-explicit-models-${process.pid}`;
  const root = (await git(process.cwd(), ["rev-parse", "--show-toplevel"]));
  t.after(async () => {
    await rm(path.join(root, ".cardwork/workflows", runId), { recursive: true, force: true });
    await rm(path.join(await sharedRunsDirectory(root), runId), { recursive: true, force: true });
  });
  const calls = [];
  await runProduction({
    runId, args: { mode: "telemetry-smoke" }, signal: undefined,
    step: async (_key, fn) => fn(), phase() {}, log() {},
    session: {
      sessionId: "session", on: () => () => {},
      rpc: { agent: { reload: async () => {}, list: async () => ({ agents: productionAgents.map(name => ({ name, tools: ["bash"] })) }) } },
      workflow: { getRunDetail: async () => ({ runId, workflowName: "test", status: "running", observedAt: 0,
        agents: [], consumed: { nanoAiu: 0, activeMs: 0 } }) },
    },
    agent: async (_prompt, options) => { calls.push(options); return { ready: true }; },
  });
  const { model, reasoningEffort, contextTier } = policy.models.card.implementation;
  assert.equal(calls.length, 1);
  assert.deepEqual({ model: calls[0].model, reasoningEffort: calls[0].reasoningEffort, contextTier: calls[0].contextTier },
    { model, reasoningEffort, contextTier });
  assert.equal(calls[0].agent, "council4-author");
});

test("A review lost to its provider is asked once more of a different model", async () => {
  const { review, review_fallback: fallback } = policy.models.engine;
  assert.notEqual(fallback.model.split("-")[0], review.model.split("-")[0], "the same provider would apply the same filter");
  const ask = answers => { const asked = []; return [asked, async model => { asked.push(model); return answers.shift(); }]; };
  const verdict = { verdict: "approve", findings: [] };
  for (const [phase, answers, models, expected] of [
    ["review", [null, verdict], [undefined, fallback], verdict],
    ["review", [null, null], [undefined, fallback], null],
    ["review", [verdict], [undefined], verdict],
    ["implementation", [null], [undefined], null],
  ]) {
    const [asked, run] = ask(answers);
    assert.equal(await askReviewer(phase, run, fallback), expected);
    assert.deepEqual(asked, models);
  }
});

test("Each production stage runs as an agent limited to its job", async () => {
  const tools = Object.fromEntries(await Promise.all(productionAgents.map(async name => {
    const definition = await readFile(new URL(`../../agents/${name}.agent.md`, import.meta.url), "utf8");
    assert.match(definition, new RegExp(`^name: ${name}$`, "m"));
    // This flag also stops workflows from starting the agent.
    assert.doesNotMatch(definition, /disable-model-invocation/);
    return [name, /^tools: \[(.+)\]$/m.exec(definition)[1].split(", ")];
  })));
  for (const phase of ["selection", "split", "review", "re_review", "ci_review", "integration_review", "resume_proof", "gap_check"]) {
    assert.ok(!tools[stageAgent(phase)].some(tool => ["edit", "create"].includes(tool)), phase);
  }
  assert.ok(!tools["council4-selector"].includes("create_issue"));
  for (const phase of ["implementation", "probe", "validation_fix", "review_fix", "ci_fix", "integration_fix"]) {
    assert.ok(tools[stageAgent(phase)].includes("edit"), phase);
  }
  assert.ok(tools[stageAgent("gap_retry")].includes("edit"));
  const loaded = productionAgents.map(name => ({ name, tools: tools[name] }));
  assert.doesNotThrow(() => checkAgents(loaded));
  assert.throws(() => checkAgents(loaded.slice(1)), /not loaded/);
  assert.throws(() => checkAgents(loaded.map(agent => ({ ...agent, tools: null }))), /no tool limits/);
});

test("Production refuses to run in GitHub Actions without launching agents", async () => {
  const original = process.env.GITHUB_ACTIONS;
  process.env.GITHUB_ACTIONS = "true";
  try {
    await assert.rejects(runProduction({
      args: { mode: "produce", maxTasks: 1, corpusPath: "/unused" },
      agent: () => assert.fail("CI launched a production agent"),
    }), /not GitHub Actions/);
  } finally {
    if (original === undefined) delete process.env.GITHUB_ACTIONS;
    else process.env.GITHUB_ACTIONS = original;
  }
});

test("Branch protection cannot silently use admin bypass privileges", async t => {
  assert.deepEqual(checkProtection({ required_status_checks: { contexts: ["Race Tests"] } }, []).checks, ["Tests", "Race Tests"]);
  assert.equal(checkProtection({ required_pull_request_reviews: { required_approving_review_count: 1 } }, []).reviewRequired, true);
  assert.equal(checkProtection(null, [{ type: "pull_request", parameters: { required_approving_review_count: 1 } }]).reviewRequired, true);
  assert.throws(() => checkProtection(null, [{ type: "required_signatures" }]), /explicit integration/);
  const f = await repositoryFixture(t);
  const services = landingServices(f);
  services.protection = async () => { throw new Error("unsupported protection"); };
  await assert.rejects(land(f.repo, f.work, { title: "protected" }, f.expected, "session", undefined, services), /unsupported protection/);
  assert.equal(await remoteHead(f), f.base);
});

test("catalog examples use only declared arguments and registration follows the catalog", async () => {
  const { workflows, describe } = await import("./catalog.mjs");
  for (const { meta: m, examples } of workflows) {
    assert.ok(examples.length, `${m.name} has examples`);
    const properties = m.argsSchema?.properties ?? {};
    for (const { args } of examples) {
      for (const key of Object.keys(args)) assert.ok(properties[key], `${m.name} example uses undeclared ${key}`);
      for (const key of m.argsSchema?.required ?? []) assert.ok(key in args, `${m.name} example omits required ${key}`);
      if (properties.mode?.enum && args.mode) assert.ok(properties.mode.enum.includes(args.mode));
    }
  }
  assert.deepEqual(describe().map(w => w.name), ["council4-production", "council4-production-report", "council4-engine-triage"]);
  const extension = await readFile(new URL("./extension.mjs", import.meta.url), "utf8");
  assert.match(extension, /workflows\.map\(\(\{ meta, run \}\) => defineWorkflow\(\{ meta, run \}\)\)/);
});

test("recorded workflows leave a mirrored run record with phases, outcome and native AIC", async () => {
  const { recorded, costsByModel } = await import("./record.mjs");
  const repo = await mkdtemp(path.join(os.tmpdir(), "c4-record-"));
  await git(repo, ["init", "-q"]);
  const listeners = [];
  const ctx = {
    runId: "run-1", args: { issues: [1] }, signal: new AbortController().signal, phases: [],
    phase(title) { this.phases.push(title); },
    session: {
      on: listener => { listeners.push(listener); return () => listeners.splice(listeners.indexOf(listener), 1); },
      workflow: { getRunDetail: async () => ({ consumed: { nanoAiu: 2_500_000_000, activeMs: 1200 }, agents: [{}, {}] }) },
    },
  };
  const before = process.cwd();
  process.chdir(repo);
  try {
    const result = await recorded("demo", async run => {
      run.phase("Index");
      assert.equal(run.runId, "run-1");
      listeners[0]({ type: "subagent.started", agentId: "a", data: { workflowRunId: "run-1" } });
      listeners[0]({ type: "assistant.usage", agentId: "a", id: "u1", timestamp: "t", data: { model: "m", copilotUsage: { totalNanoAiu: 2_500_000_000 } } });
      run.phase("Report");
      return 42;
    })(ctx);
    assert.equal(result, 42);
    assert.deepEqual(ctx.phases, ["Index", "Report"]);
    assert.equal(listeners.length, 0);
    const local = JSON.parse(await readFile(path.join(repo, ".cardwork/runs/run-1/run.json"), "utf8"));
    const mirrored = JSON.parse(await readFile(path.join(repo, ".git/council4-production/workflow-runs/run-1/run.json"), "utf8"));
    assert.deepEqual(mirrored, local);
    assert.equal(local.workflow, "demo");
    assert.equal(local.outcome, "finished");
    assert.ok(local.finishedAt >= local.startedAt);
    assert.equal(local.aic, 2.5);
    assert.equal(local.agents, 2);
    assert.deepEqual(local.phases.map(p => p.title), ["Index", "Report"]);
    assert.deepEqual(local.models, [{ model: "m", calls: 1, aic: 2.5 }]);

    await assert.rejects(recorded("demo", async () => { throw new Error("boom"); })({ ...ctx, runId: "run-2" }), /boom/);
    const failed = JSON.parse(await readFile(path.join(repo, ".cardwork/runs/run-2/run.json"), "utf8"));
    assert.equal(failed.outcome, "error");
    assert.equal(failed.error, "boom");
  } finally {
    process.chdir(before);
    await rm(repo, { recursive: true, force: true });
  }
  assert.deepEqual(costsByModel([{ kind: "usage", key: "k", model: "x", nanoAiu: 1e9 }, { kind: "usage", key: "k", model: "x", nanoAiu: 1e9 }]),
    [{ model: "x", calls: 1, aic: 1 }]);
});

test("Issue states are batched, keep missing issues absent and fail on other errors", async () => {
  const queries = [];
  const issue = number => ({ number, state: "OPEN", title: `t${number}`, url: `u${number}`,
    labels: { pageInfo: { hasNextPage: false }, nodes: [{ name: "Engine" }] },
    subIssues: { pageInfo: { hasNextPage: false }, nodes: [{ number: number * 10, state: "CLOSED", title: "s", url: "su", labels: { nodes: [{ name: "Parked" }] } }] } });
  const graphql = async query => {
    queries.push(query);
    const numbers = [...query.matchAll(/i(\d+): issue/g)].map(match => Number(match[1]));
    const repository = Object.fromEntries(numbers.map(number => [`i${number}`, number === 13 ? null : issue(number)]));
    return { data: { repository }, errors: numbers.includes(13) ? [{ type: "NOT_FOUND", path: ["repository", "i13"] }] : undefined };
  };
  const numbers = Array.from({ length: 20 }, (_, i) => i + 1);
  const issues = await issueStates("/repo", [...numbers, 1], undefined, graphql, 8);
  assert.equal(queries.length, 3);
  assert.equal(Object.keys(issues).length, 19);
  assert.equal(issues[13], undefined);
  assert.deepEqual(issues[2], { number: 2, state: "OPEN", title: "t2", url: "u2", labels: ["Engine"],
    subIssues: [{ number: 20, state: "CLOSED", title: "s", url: "su", labels: ["Parked"] }] });
  await assert.rejects(issueStates("/repo", [1], undefined, async () => ({ data: null, errors: [{ type: "RATE_LIMITED" }] })),
    /Issue state lookup failed/);
  await assert.rejects(issueStates("/repo", [1], undefined, async () => ({ data: { repository: { i1: {
    ...issue(1), subIssues: { pageInfo: { hasNextPage: true }, nodes: [] } } } } })), /more than 100/);
});

// Engine fixes whose waiting cards each used to return alone (#4115, #4135, #4175).
const siblings = ids => ids.map(id => ({ oracle_id: id, name: `Card ${id}`, revision: `r-${id}`, status: "blocked", blocker: 0 }));
function engineReturn(issue, ids, { evidence = id => `probe ${id}` } = {}) {
  const records = siblings(ids).map(r => ({ ...r, blocker: issue }));
  const blocked = { status: "blocked", task: { taskType: "card", id: `family-${issue}` }, worktree: `/retained/${issue}`, base: "base",
    claim: { cards: records.map(r => ({ oracleId: r.oracle_id, revision: r.revision, name: r.name })) },
    result: { status: "blocked", blockedCards: ids.map(oracleId => ({ oracleId, gap: issue, reason: `needs #${issue}`, evidence: evidence(oracleId) })) } };
  const gaps = knownGaps({ records, priorUnits: [blocked] });
  const fix = { task: gapTask({ gap: gaps[0], issue: open(issue) }), status: "landed", base: "main", worktree: `/fix/${issue}`,
    landing: { commit: `merged-${issue}` }, result: { summary: "shared operation", evidence: ["PASS TestShared"] } };
  return { records, blocked, gaps, fix, history: [blocked, fix] };
}

test("A proven Engine fix returns up to four exact siblings as one card batch with individual outcomes", () => {
  for (const [issue, ids] of [[4115, ["a", "b", "c", "d"]], [4135, ["e", "f", "g", "h", "i"]], [4175, ["j", "k", "l"]]]) {
    const { records, gaps, history } = engineReturn(issue, ids);
    const choice = chooseWork({ next: {}, priorUnits: history, gaps, records });
    assert.equal(choice.kind, "followup");
    assert.deepEqual(choice.cards.map(c => c.oracleId), ids.slice(0, 4));
    const task = followupTask(choice, { records, corpus_sha256: "pin" }, `resume-${issue}`);
    assert.deepEqual(task, JSON.parse(JSON.stringify(task)));
    assert.deepEqual(JSON.parse(task.batchPlan).batches[0].oracle_ids, ids.slice(0, 4));
    assert.equal(task.followup.oracleId, ids[0]);
    assert.deepEqual(task.followups.map(f => [f.oracleId, f.worktree, f.cardRevision, f.revision]),
      ids.slice(0, 4).map(id => [id, `/retained/${issue}`, `r-${id}`, `merged-${issue}`]));
    assert.equal(task.prerequisiteEvidence[issue].runtime_revision, `merged-${issue}`);
    // Partial success: one lands, one blocks on a second gap, the rest are released.
    const unit = { task, status: "landed", result: { blockedCards: [{ oracleId: ids[1], gap: 9001 }] },
      prepared: { delivered: { newlySupported: [{ oracleId: ids[0] }, { oracleId: ids[2] }] } } };
    assert.deepEqual(followupOutcomes(unit).slice(0, 3), [{ oracleId: ids[0], outcome: "landed" },
      { oracleId: ids[1], outcome: "blocked", gap: 9001 }, { oracleId: ids[2], outcome: "landed" }]);
    // An attempted member is not paid for again at this revision, but an
    // untried fifth sibling still returns.
    const after = chooseWork({ next: {}, priorUnits: [...history, unit], gaps, records });
    if (ids.length > 4) assert.deepEqual(after.cards.map(c => c.oracleId), [ids[4]]);
    else assert.equal(after.kind, "prepare");
    // The shared fix is charged once across every delivered sibling.
    assert.deepEqual(engineYield([history[1], unit], [{ taskType: "engine", observedAic: 60 }], "matched"),
      { observedEngineAic: 60, cards: 2, aicPerCard: 30 });
  }
});

test("A fully blocked second return carries just its own original reassessment", () => {
  const { records, gaps, history } = engineReturn(4113, ["a", "b"]);
  const first = followupTask(chooseWork({next: {}, priorUnits: history, gaps, records}), { records, corpus_sha256: "pin" }, "first");
  first.memberPrerequisites.b[87] = { runtime_revision: "other", evidence: "only b" };
  const next = { task: first, status: "blocked", worktree: "/new", claim: history[0].claim,
    result: { blockedCards: [{ oracleId: "a", gap: 123, reason: "another rule", evidence: "new play" }] } };
  const waiting = knownGaps({ records, units: [next] });
  const fixed = { ...history[1], task: gapTask({gap: waiting[0], issue: open(123)}), landing: {commit:"new-fix"} };
  const choice = chooseWork({next: {}, priorUnits: [...history, next, fixed], gaps: waiting, records});
  assert.equal(choice.kind, "followup");
  const second = followupTask(choice, { records, corpus_sha256: "pin" }, "second");
  assert.equal(second.memberPrerequisites.a[4113].runtime_revision, "merged-4113");
  assert.equal(second.memberPrerequisites.a[123].runtime_revision, "new-fix");
  assert.equal(second.memberPrerequisites.a[87], undefined);
});

test("A malformed singleton return recovers only from matching coordinator identities", () => {
  const id = "054c00b4-c940-455a-ad88-b8aa35931ecf";
  const { records, gaps, history } = engineReturn(4368, [id]);
  const task = followupTask(chooseWork({ next: {}, priorUnits: history, gaps, records }), { records, corpus_sha256: "pin" }, "return");
  const claim = history[0].claim;
  const report = { oracleId: id.slice(0, -1), gap: 4555, reason: `${records[0].name} did not change protection`, evidence: "probe" };
  const unit = { status: "blocked", worktree: "/return", task, claim, result: { status: "blocked", blockedCards: [report] } };
  const recover = extra => knownGaps({ records, priorUnits: [{ ...unit, ...extra }] });
  const waiting = recover({});
  assert.equal(waiting[0].cards[0].oracleId, id);
  assert.equal(waiting[0].cards[0].prerequisiteEvidence[4368].runtime_revision, "merged-4368");
  assert.deepEqual(followupOutcomes(unit), [{ oracleId: id, outcome: "blocked", gap: 4555 }]);
  assert.equal(report.oracleId, id.slice(0, -1));
  for (const extra of [
    { status: "landed" },
    { claim: { cards: [...claim.cards, { oracleId: "sibling" }] } },
    { task: { ...task, followups: [{ ...task.followups[0], cardRevision: "stale" }] } },
    { result: { ...unit.result, blockedCards: [{ ...report, oracleId: `1${id.slice(1)}` }] } },
    { result: { ...unit.result, blockedCards: [{ ...report, reason: "another card" }] } },
  ]) assert.deepEqual(recover(extra), []);
});

test("Each card author can report only its own claimed identities, without changing other agent schemas", () => {
  const ids = schema => schema.properties.blockedCards.items.properties.oracleId.enum;
  const first = workSchemaFor({ cards: [{ oracleId: "a" }, { oracleId: "b" }] });
  const second = workSchemaFor({ cards: [{ oracleId: "c" }] });
  assert.deepEqual(ids(first), ["a", "b"]);
  assert.deepEqual(ids(second), ["c"]);
  assert.equal(ids(workSchemaFor(null)), undefined);
});

test("Grouping rejects false matches, stale printings, saved batches and never displaces a claim", () => {
  const { records, gaps, history } = engineReturn(4115, ["a", "b", "c"]);
  // A different demonstrated play on the same issue was not what the Engine inspected.
  const other = engineReturn(4115, ["a", "b", "c"], { evidence: id => id === "b" ? "a new play" : `probe ${id}` });
  const mismatch = chooseWork({ next: {}, priorUnits: history, gaps: other.gaps, records });
  assert.deepEqual(mismatch.cards.map(c => c.oracleId), ["a", "c"]);
  // An inspected attempt missing its printing or demonstrated play fails closed.
  for (const field of ["revision", "evidence"]) {
    const fix = { ...history[1], task: { ...history[1].task, waitingCards: history[1].task.waitingCards.map(w =>
      w.oracleId === "b" ? { ...w, [field]: undefined } : w) } };
    assert.deepEqual(chooseWork({ next: {}, priorUnits: [history[0], fix], gaps, records }).cards.map(c => c.oracleId), ["a", "c"]);
  }
  // A changed printing drops out of knownGaps; a new blocker or saved batch is not grouped.
  const changed = records.map(r => r.oracle_id === "a" ? { ...r, revision: "new" } : r.oracle_id === "b" ? { ...r, blocker: 77 } : r);
  const fresh = knownGaps({ records: changed, priorUnits: history.slice(0, 1) });
  assert.deepEqual(chooseWork({ next: {}, priorUnits: history, gaps: fresh, records: changed }).cards.map(c => c.oracleId), ["c"]);
  const saved = records.map(r => r.oracle_id === "a" ? { ...r, batch: "old" } : r);
  const single = chooseWork({ next: {}, priorUnits: history, gaps, records: saved });
  assert.deepEqual(single.cards.map(c => c.oracleId), ["a"]);
  assert.equal(followupTask(single, { records: saved, corpus_sha256: "pin" }, "x").id, "old");
  assert.equal(chooseWork({ next: { batch: readyBatch, cards: [{ status: "claimed" }] }, priorUnits: history, gaps, records }).kind, "card");
  // An older singular ledger still records its member as attempted and delivered.
  const legacy = { status: "landed", task: { followup: { oracleId: "a", issue: 4115, revision: "merged-4115", engineWorktree: "/fix/4115" } },
    prepared: { delivered: { newlySupported: [{ oracleId: "a" }] } } };
  assert.deepEqual(chooseWork({ next: {}, priorUnits: [...history, legacy], gaps, records }).cards.map(c => c.oracleId), ["b", "c"]);
  assert.deepEqual(followupOutcomes(legacy), [{ oracleId: "a", outcome: "landed" }]);
  assert.equal(engineYield([history[1], legacy], [], "matched").cards, 1);
  assert.equal(followupOutcomes({ task: { followups: [{ oracleId: "a" }] }, status: "claim_failed" })[0].outcome, "stale");
});

test("Grouped follow-ups claim their own batch, and a saved batch must contain every member", async t => {
  const f = await queueFixture(t);
  f.options.task = { id: "batch", batchPlan: "", followups: [{ oracleId: "a" }, { oracleId: "b" }] };
  await assert.rejects(prepareCardBatch(f.options), /Unexpected queue operation/);
  assert.deepEqual(f.calls, ["view", "claim-followup"]);
  const g = await queueFixture(t);
  g.options.task = { id: "batch", batchPlan: "", followups: [{ oracleId: "a" }, { oracleId: "zz" }] };
  await assert.rejects(prepareCardBatch(g.options), /does not contain its waiting card/);
});

const candidateView = {
  candidates: [
    { key: "c1", slot: "family", why: "shares", new_paragraph: "backup n", members: [
      { key: "m1", oracle_id: "a", revision: "ra", name: "Alpha", layout: "normal", decks: [] },
      { key: "m2", oracle_id: "b", revision: "rb", name: "Beta", layout: "normal", decks: ["moxfield-deck.json"] }] },
    { key: "c2", slot: "tail", why: "uncommon", members: [{ key: "m3", oracle_id: "d", revision: "rd", name: "Desert", layout: "normal", decks: ["moxfield-deck.json"] }] },
  ],
  secondary: [{ key: "s1", slot: "secondary", why: "other format", members: [{ key: "m4", oracle_id: "o", revision: "ro", name: "Outside", layout: "normal" }] }],
  decks: [{ path: "moxfield-deck.json", missing: [{ name: "Desert" }] }, { path: "deck1.txt", missing: [] }],
  historical_blocked: [
    { key: "h1", oracle_id: "t", revision: "rt", name: "Tolaria", blocker: 1446, decks: ["moxfield-deck.json"] },
    { key: "h2", oracle_id: "n", revision: "rn", name: "Necromancy", blocker: 3285 },
  ],
};
const candidateQueue = { corpus_sha256: "pin", records: [
  { oracle_id: "a", revision: "ra", name: "Alpha", status: "unclaimed" },
  { oracle_id: "b", revision: "rb", name: "Beta", status: "unclaimed" },
  { oracle_id: "d", revision: "rd", name: "Desert", status: "unclaimed" },
  { oracle_id: "o", revision: "ro", name: "Outside", status: "unclaimed" },
  { oracle_id: "t", revision: "rt", name: "Tolaria", status: "blocked", blocker: 1446 },
] };

test("Named batches reserve units after resumes and use fresh exact unclaimed records", () => {
  const batch = { family: "pair", names: ["Beta", "Alpha"], operations: ["existing operation"] };
  const args = { mode: "produce", maxTasks: 2, resumeUnits: [{ runId: "old", index: 0 }], cardBatches: [batch] };
  checkArgs(args, 2);
  assert.throws(() => checkArgs(args, 1), /exact names/);
  assert.throws(() => checkArgs({ ...args, maxTasks: 1 }), /maxTasks/);
  assert.throws(() => checkArgs({ ...args, cardBatches: [batch, batch] }), /repeats/);
  const pick = (names, waiting = new Set()) => requestedCardTask({ ...batch, names }, candidateQueue, waiting, 2, "retry");
  const task = pick(batch.names);
  assert.deepEqual(JSON.parse(task.batchPlan).records.map(r => [r.oracle_id, r.revision]), [["b", "rb"], ["a", "ra"]]);
  assert.deepEqual(task, JSON.parse(JSON.stringify(task)));
  assert.throws(() => pick(["Alpha", "Tolaria"]), /not an unbatched/);
  assert.throws(() => pick(batch.names, new Set(["b"])), /already waiting/);
});

test("The selector chooses short keys and the coordinator rebuilds exact reviewed plans", () => {
  const packet = selectorPacket(candidateView, 4);
  assert.deepEqual(selectorPacket(candidateView, 4, [{ task: { selectionSlot: "family" } }]), packet);
  assert.deepEqual(packet.candidates.map(c => c.slot), ["family", "tail"]);
  assert.ok(!JSON.stringify(packet).includes("deck"));
  assert.deepEqual(packet.secondary, []);
  assert.equal(selectorPacket({ ...candidateView, candidates: [] }, 4).secondary[0].members[0].key, "m4");
  assert.ok(!JSON.stringify(packet).includes('"ra"'), "packets carry keys, not identities");
  const selected = { keys: ["m2", "m3"], family: "Backup cards!", operations: ["backup"], rationale: "fit" };
  const plan = planFromSelection({ selected, view: candidateView, manifest: candidateQueue, id: "select-1", limit: 4 });
  assert.deepEqual(plan.records, [{ oracle_id: "b", revision: "rb", name: "Beta" }, { oracle_id: "d", revision: "rd", name: "Desert" }]);
  assert.equal(plan.batches[0].family, "Backup-cards-");
  assert.match(plan.batches[0].review, /not a rules read/);
  const reject = (change, pattern, manifest = candidateQueue, extra = {}) => assert.throws(() =>
    planFromSelection({ selected: { ...selected, names: [], ...change }, view: candidateView, manifest, id: "x", limit: 4, ...extra }), pattern);
  reject({ keys: ["m9"] }, /Unknown candidate key/);
  reject({ keys: ["m4"] }, /Unknown candidate key/);
  reject({ keys: ["m1", "m1"] }, /twice/);
  reject({ keys: ["m1", "m2", "m3"] }, /limit/, candidateQueue, { limit: 2 });
  reject({ keys: [], names: ["Alpha"] }, /offered member keys/);
  reject({ keys: ["m1"], names: ["Outside"] }, /do not match/);
  reject({ keys: ["m1", "m2"], names: ["Alpha"] }, /do not match/);
  reject({ keys: ["m1"], names: ["Alpha", "Outside"] }, /do not match/);
  reject({ keys: [], names: ["Tolaria"] }, /not an unbatched/, candidateQueue, { view: {} });
  reject({ operations: [] }, /no operations/);
  reject({ keys: ["m1"] }, /stale/, { ...candidateQueue, records: candidateQueue.records.map(r => r.oracle_id === "a" ? { ...r, revision: "new" } : r) });
  reject({ keys: ["m1"] }, /stale/, { ...candidateQueue, records: candidateQueue.records.map(r => r.oracle_id === "a" ? { ...r, batch: "taken" } : r) });
  reject({ keys: ["m1"] }, /already waiting/, candidateQueue, { waiting: new Set(["a"]) });
});

test("Echoed selector names confirm keys without adding cards or consuming batch slots", () => {
  const args = { view: candidateView, manifest: candidateQueue, id: "select-1", limit: 4 };
  const selected = { keys: ["m1", "m2", "m3"], operations: ["backup"] };
  const echoed = { ...selected, names: ["Alpha", "Beta", "Desert"] };
  assert.deepEqual(planFromSelection({ ...args, selected: echoed }), planFromSelection({ ...args, selected }));
  const outside = { ...selected, keys: [], names: ["Outside"] };
  assert.throws(() => planFromSelection({ ...args, view: { candidates: [], secondary: candidateView.secondary }, selected: outside }),
    /offered member keys/);
  assert.deepEqual(planFromSelection({ ...args, view: {}, selected: outside }).records,
    [{ oracle_id: "o", revision: "ro", name: "Outside" }]);
});

test("A declined batch becomes the cheapest card to try, and new mechanics are set aside", () => {
  const packet = selectorPacket(candidateView, 4);
  const offers = triageOffers({ packet, view: candidateView });
  assert.deepEqual(offers.map(c => [c.key, c.size]), [["c1", 2], ["c2", 1]]);
  const row = (key, scope, operations = ["trigger dispatch"]) => ({ key, scope, operations, missing: scope === "none" ? "" : "target choice" });
  const args = { view: candidateView, manifest: candidateQueue, id: "triage-1", limit: 4 };
  const names = (...assessments) => {
    const { cheap } = rankOffers(offers, { assessments });
    return cheap && triagePlan(cheap, args).records.map(r => r.name);
  };
  // A small extension beats a larger family that needs a new mechanic.
  assert.deepEqual(names(row("c1", "new"), row("c2", "extension")), ["Desert"]);
  // A family that fits is authored together; a suspected gap is tried on one card.
  assert.deepEqual(names(row("c1", "none"), row("c2", "none")), ["Alpha", "Beta"]);
  assert.deepEqual(names(row("c1", "extension"), row("c2", "extension")), ["Alpha"]);
  assert.match(triagePlan(rankOffers(offers, { assessments: [row("c1", "extension")] }).cheap, args).batches[0].review, /target choice/);
  // Naming no route is not evidence of cheap work.
  const vague = rankOffers(offers, { assessments: [row("c1", "none", []), row("c2", "new"), row("c9", "none")] });
  assert.equal(vague.cheap, null);
  assert.deepEqual(vague.costly.map(r => r.candidate.key), ["c1", "c2"]);
  const small = rankOffers(offers, { assessments: [row("c1", "extension"), row("c2", "none")] });
  assert.equal(small.cheap.candidate.key, "c2");
  assert.deepEqual(small.costly, []);
  assert.equal(rankOffers(offers, null).assessed, 0);
});

test("A planned batch runs once, and only while all its cards are free", () => {
  const { records } = candidateQueue;
  const batch = (...ids) => ({ plan: { records: records.filter(r => ids.includes(r.oracle_id)) } });
  const planned = [batch("a", "b"), batch("d")];
  const pick = extra => nextPlanned({ planned, records, ...extra });
  assert.equal(pick(), planned[0]);
  assert.equal(pick({ units: [{ status: "validation_failed", claim: { cards: [{ oracleId: "b" }] } }] }), planned[1]);
  assert.equal(pick({ waiting: new Set(["a"]) }), planned[1]);
  assert.equal(pick({ records: records.map(r => r.oracle_id === "a" ? { ...r, status: "implemented-verified" } : r) }), planned[1]);
  assert.equal(nextPlanned({ planned: [batch("t")], records }), null);
  assert.equal(nextPlanned({ records }), null);
});

test("A blocker finished by a later Engine unit no longer steers the selector away", () => {
  const card = (gap, extra) => ({ status: "blocked", task: { taskType: "card", title: `Card ${gap}` },
    result: { summary: "blocked", gaps: [{ id: String(gap) }] }, ...extra });
  const engine = (issue, status, gaps = []) => ({ status, task: { taskType: "engine", id: `gap-${issue}`, issue }, result: { gaps } });
  const open = units => openBlockers(units).flatMap(unit => unit.gaps);
  assert.deepEqual(open([card(41), engine(41, "landed")]), []);
  assert.deepEqual(open([card(41), engine(41, "already_supported")]), []);
  assert.deepEqual(open([card(41), engine(41, "review_incomplete")]), ["41"]);
  // A partial fix leaves its remainder open, and an earlier fix proves nothing
  // about a later demonstration of the same issue.
  assert.deepEqual(open([card(41), engine(41, "landed", [{ id: "#41" }])]), ["41"]);
  assert.deepEqual(open([engine(41, "landed"), card(41)]), ["41"]);
  assert.equal(openBlockers([{ status: "claim_failed", reason: "stale", task: { title: "x" } }]).length, 1);
});

test("A newly demonstrated singleton goes before a larger old gap and ready card work", () => {
  const records = waitingRecords(), issues = { 41: open(41), 42: open(42) };
  const old = { ...blockedCard(42, ["y", "z"]), worktree: "/old" };
  const unit = blockedCard(41);
  unit.task.reach = { x: 1 };
  unit.result.blockedCards[0].facts = { scope: "new", mechanisms: ["sheet"], changes: ["identity"], passingRuntimeTest: "" };
  const input = { records, issues, priorUnits: [old], units: [unit], next: { batch: readyBatch, cards: [] } };
  const gaps = knownGaps(input);
  const choice = chooseWork({ ...input, gaps, deferred: new Set(["x"]) });
  assert.equal(choice.gap.issue, 41);
  const failed = { task: gapTask(choice), status: "review_rejected" };
  assert.equal(chooseWork({ ...input, gaps, units: [unit, failed] }).gap.issue, 42);
});

test("Blocker recovery returns the exact linked card then stops instead of selecting unrelated work", () => {
  const args = { mode: "produce", maxTasks: 3, blockersOnly: true };
  checkArgs(args);
  for (const extra of [{ cardsOnly: true }, { cardBatches: [{}] }, { probeBlocked: 1 }, { blockersOnly: "true" }]) {
    assert.throws(() => checkArgs({ ...args, ...extra }), /blockersOnly/);
  }
  const records = waitingRecords(), priorUnits = [blockedCard(41)];
  const gaps = knownGaps({ records, priorUnits });
  const input = { blockersOnly: true, next: { batch: readyBatch, cards: [] }, issues: { 41: open(41) }, records, priorUnits, gaps };
  const choice = chooseWork(input);
  assert.equal(choice.gap.issue, 41);
  const fix = { ...landedGap(41), task: gapTask(choice), worktree: "/fix", result: { summary: "fixed", evidence: ["PASS"] } };
  const back = chooseWork({ ...input, units: [fix] });
  assert.equal(back.kind, "followup");
  assert.deepEqual(back.cards.map(c => c.oracleId), ["x"]);
  const returned = { task: followupTask(back, { records, corpus_sha256: "pin" }, "return"), status: "landed" };
  assert.deepEqual(chooseWork({ ...input, units: [fix, returned] }), { kind: "stop" });
  assert.deepEqual(chooseWork({ ...input, next: {}, gaps: [] }), { kind: "stop" });
  assert.match(chooseWork({ ...input, next: { cards: [{ status: "claimed" }] } }).reason, /claim/);
});

test("Historical blockers get one bounded probe only after their issue closes", () => {
  assert.equal(probeChoice({ view: candidateView, issues: { 1446: { state: "OPEN" } } }), null);
  const member = probeChoice({ view: candidateView, issues: { 1446: { state: "CLOSED" }, 3285: { state: "CLOSED" } } });
  assert.equal(member.name, "Tolaria");
  const task = probeTask(member, candidateQueue, "probe-1");
  assert.deepEqual(task, JSON.parse(JSON.stringify(task)));
  assert.deepEqual(JSON.parse(task.batchPlan).records, [{ oracle_id: "t", revision: "rt", name: "Tolaria" }]);
  // Never the same blocker twice, whatever the earlier outcome.
  const next = probeChoice({ view: candidateView, issues: { 1446: { state: "CLOSED" }, 3285: { state: "CLOSED" } },
    history: [{ task, status: "probe_failed" }] });
  assert.equal(next.name, "Necromancy");
});

test("A historical probe reassesses only on an executed pass of its named scenario", async t => {
  const repo = await mkdtemp(path.join(os.tmpdir(), "council4-probe-"));
  t.after(() => rm(repo, { recursive: true }));
  await git(repo, ["init", "-b", "main"]);
  await writeFile(path.join(repo, "README"), "x\n");
  await git(repo, ["add", "README"]);
  await git(repo, ["-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-m", "base"]);
  const task = probeTask(candidateView.historical_blocked[0], candidateQueue, "probe-1");
  const work = { path: repo, base: await git(repo, ["rev-parse", "HEAD"]) };
  const passing = { status: "passes", summary: "Tolaria taps for U", pkg: "./mtg/rules", test: "TestTolariaProbe", missing: "" };
  const event = (Test, Action) => JSON.stringify({ Test, Action });
  const run = output => async () => output;
  const probe = (answer, output, extra = {}) => runProbe({ task, work, packages: ["./mtg/rules"], invoke: async () => answer,
    run: run(output), ...extra });
  assert.match((await probe(passing, event("TestTolariaProbe", "pass"))).reason, /new named scenario/);
  await mkdir(path.join(repo, "mtg/rules"), { recursive: true });
  await writeFile(path.join(repo, "mtg/rules/tolaria_test.go"), "package rules\nfunc TestTolariaProbe(t *testing.T) {}\n");
  const passed = await probe(passing, [event("TestTolariaProbe", "run"), event("TestTolariaProbe", "pass")].join("\n"));
  assert.ok(passed.ok);
  assert.ok(passed.evidence.startsWith(`${work.base}: go test -json -count=1 -run ^(TestTolariaProbe)$ ./mtg/rules passed`));
  assert.equal((await probe(passing, event("TestTolariaProbe", "skip"))).ok, false);
  assert.equal((await probe({ ...passing, pkg: "./mtg/game" }, "")).ok, false);
  const failed = await probe({ ...passing, status: "fails", missing: "banding still unsupported" }, "");
  assert.deepEqual([failed.ok, failed.reason], [false, "banding still unsupported"]);
  await mkdir(path.join(repo, "testdata/card-authoring"), { recursive: true });
  await writeFile(path.join(repo, "testdata/card-authoring/production.json"), "{}");
  assert.match((await probe(passing, event("TestTolariaProbe", "pass"))).reason, /saved queue/);
});

test("Admitted cards' cited scenarios must actually run and pass", async () => {
  const evidence = "mtg/rules/destruction_test.go: TestCast/Bedevil, TestIdentity; TestElsewhere; printing x; CR 608.2b";
  assert.deepEqual(scenarioReferences(evidence), [{ pkg: "./mtg/rules", test: "TestCast/Bedevil" }, { pkg: "./mtg/rules", test: "TestIdentity" }]);
  const ran = [];
  const output = events => async observe => {
    ran.push(events);
    for (const [Test, Action, pkg = "mtg/rules"] of events) observe({ Test, Action, Package: `github.com/natefinch/council4/${pkg}` });
  };
  const card = { name: "Bedevil", evidence };
  const punctuated = { name: "Eladamri's Call", evidence: "mtg/rules/tutors_test.go: TestTutor/Eladamri's_Call, TestOther" };
  assert.match((await namedScenarioCheck([punctuated], ["./mtg/rules"],
    output([["TestTutor/Eladamri's_Call", "skip"], ["TestOther", "pass"]]))).reason, /Eladamri's_Call did not run/);
  assert.throws(() => scenarioReferences("mtg/rules/tutors_test.go: TestOne, TestTwo/"), /Invalid named scenario/);
  ran.length = 0;
  const pass = await namedScenarioCheck([card], ["./mtg/rules"], output([["TestCast/Bedevil", "pass"], ["TestIdentity", "pass"]]));
  assert.deepEqual(pass, { passed: ["./mtg/rules:TestCast/Bedevil", "./mtg/rules:TestIdentity"] });
  assert.equal(ran.length, 1);
  assert.match((await namedScenarioCheck([card, { ...card, name: "Other" }], ["./mtg/rules"], output([]))).reason, /distinct/);
  assert.match((await namedScenarioCheck([card], ["./mtg/rules","./mtg/cards"],
    output([["TestCast/Bedevil", "pass", "mtg/cards"],["TestIdentity", "pass"]]))).reason, /did not run/);
  assert.match((await namedScenarioCheck([card], ["./mtg/rules"], output([["TestIdentity", "pass"]]))).reason, /TestCast\/Bedevil did not run/);
  assert.match((await namedScenarioCheck([card], ["./mtg/rules"], output([["TestCast/Bedevil", "pass"], ["TestIdentity", "pass"],
    ["TestIdentity/sub", "skip"]]))).reason, /TestIdentity did not run/);
  assert.match((await namedScenarioCheck([card], ["./mtg/game"], output([]))).reason, /outside the validated packages/);
  assert.match((await namedScenarioCheck([{ name: "Vague", evidence: "TestSomething; CR 1" }], ["./mtg/rules"], output([]))).reason, /cites no/);
});

test("Capture Commander legality from the exact pre-authoring packets, including other formats", () => {
  const claim = { cards: [{ oracleId: "a", revision: "ra", name: "A" }, { oracleId: "b", revision: "rb", name: "B" }] };
  const a = { oracle_id: "a", printing: "ra", name: "A", commander_legal: true };
  const b = { oracle_id: "b", printing: "rb", name: "B", commander_legal: false };
  assert.deepEqual(packetLegality(claim, [b, a]), { a: true, b: false });
  for (const packets of [[a], [a, a, b], [a, { ...b, printing: "stale" }], [a, { ...b, commander_legal: null }]]) {
    assert.throws(() => packetLegality(claim, packets), /Missing or stale packet/);
  }
});
