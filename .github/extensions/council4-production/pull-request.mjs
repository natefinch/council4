import { mkdir, readFile } from "node:fs/promises";
import { setTimeout as delay } from "node:timers/promises";
import path from "node:path";
import { writeJSON } from "./telemetry.mjs";

const repository = "natefinch/council4";
const settlingMergeStates = new Set(["BLOCKED", "UNKNOWN", "UNSTABLE"]);
const mergeStateWindowMs = 5 * 60_000;
const mergeStatePollMs = 15_000;
const headSyncPollMs = 3_000;
const headSyncMaxWaits = 10;

export function assessChecks(pr, checks, required, expectedHead) {
  if (pr.headRefOid !== expectedHead || pr.baseRefName !== "main" || pr.isDraft || pr.state !== "OPEN") {
    throw new Error("PR is not the expected open main-bound reviewed head");
  }
  if (checks.head !== expectedHead) throw new Error("CI observations belong to a stale commit");
  const latest = new Map();
  for (const check of checks.runs) {
    const previous = latest.get(check.name);
    if (!previous || check.id > previous.id) latest.set(check.name, check);
  }
  const failed = checks.runs.filter(check => latest.get(check.name) === check &&
    check.status === "completed" && !["success", "neutral", "skipped"].includes(check.conclusion));
  const statusFailures = checks.statuses.filter(check => ["failure", "error"].includes(check.state));
  if (failed.length || statusFailures.length) return { status: "failed", failed: [...failed, ...statusFailures] };
  for (const name of required.checks) {
    const run = latest.get(name);
    const status = checks.statuses.find(check => check.context === name);
    if (run) {
      if (run.status !== "completed") return { status: "pending" };
      if (run.conclusion !== "success") return { status: "failed", failed: [run] };
      if (["Tests", "Race Tests"].includes(name) && run.app?.slug !== "github-actions") {
        throw new Error(`Required ${name} result is not a GitHub Actions check run`);
      }
    } else {
      if (["Tests", "Race Tests"].includes(name) || status?.state !== "success") return { status: "pending" };
    }
  }
  if ([...latest.values()].some(check => check.status !== "completed") ||
      checks.statuses.some(check => check.state === "pending")) return { status: "pending" };
  if (required.reviewRequired && pr.reviewDecision !== "APPROVED") return { status: "review_required" };
  if (["CHANGES_REQUESTED", "REVIEW_REQUIRED"].includes(pr.reviewDecision)) return { status: "review_required" };
  if (pr.mergeStateStatus === "BEHIND") return { status: "behind" };
  if (pr.mergeStateStatus !== "CLEAN") return {
    status: "not_mergeable", mergeStateStatus: pr.mergeStateStatus,
    reason: `GitHub merge state is ${pr.mergeStateStatus}`,
  };
  return { status: "ready" };
}

// GitHub-hosted failures that a code change cannot repair.
export function classifyInfrastructure(text) {
  if (/recent account payments have failed|spending limit needs to be increased/i.test(text)) return "billing";
  if (/lost communication with the server|runner has received a shutdown signal|No space left on device|hosted runner encountered an error/i.test(text)) return "runner";
  return null;
}

export function pullRequestAPI(command, signal, wait = ms => delay(ms, undefined, { signal })) {
  const gh = (cwd, args) => command(cwd, "gh", args, signal);
  const fields = "number,url,state,isDraft,headRefOid,baseRefName,baseRefOid,mergeStateStatus,reviewDecision,mergeCommit";
  return {
    async find(cwd, branch) {
      const all = JSON.parse(await gh(cwd, ["pr", "list", "--repo", repository, "--head", branch,
        "--base", "main", "--state", "all", "--json", fields, "--limit", "10"]));
      if (all.length > 1) throw new Error("Ambiguous existing workflow PRs");
      return all[0] ?? null;
    },
    async create(cwd, branch, task) {
      // Unit worktrees aren't the app session's tracked head; use the REST API
      // rather than the current-session PR tool. No admin/auto-merge flags.
      const pr = JSON.parse(await gh(cwd, ["api", `repos/${repository}/pulls`, "--method", "POST",
        "-f", `head=${branch}`, "-f", "base=main", "-f", `title=${task.title}`,
        "-f", `body=Production ${task.taskType} unit \`${task.id}\`.\n\n${task.issue ? `Engine gap #${task.issue}.\n\n` : ""}Local behavioral validation and applicable independent review completed. The workflow waits for Tests, Race Tests, every other reported check, and repository-required approval before merging. CI fixes and integration re-review are separately attributed. No protection bypass.`]));
      return this.view(cwd, pr.number);
    },
    async view(cwd, number) {
      return JSON.parse(await gh(cwd, ["pr", "view", String(number), "--repo", repository, "--json", fields]));
    },
    async checks(cwd, head) {
      const pages = JSON.parse(await gh(cwd, ["api", `repos/${repository}/commits/${head}/check-runs?per_page=100`, "--paginate", "--slurp"]));
      const statusPages = JSON.parse(await gh(cwd, ["api", `repos/${repository}/commits/${head}/statuses?per_page=100`, "--paginate", "--slurp"]));
      const byContext = new Map();
      for (const status of statusPages.flat()) {
        if (!byContext.has(status.context)) byContext.set(status.context, status);
      }
      return { head, runs: pages.flatMap(page => page.check_runs), statuses: [...byContext.values()] };
    },
    async watch(cwd, number, expectedHead, required) {
      let registrationWaits = 0;
      let activeWaits = 0;
      for (;;) {
        const pr = await this.view(cwd, number);
        if (pr.state === "MERGED") return { status: "merged", pr };
        const checks = await this.checks(cwd, expectedHead);
        const assessed = assessChecks(pr, checks, required, expectedHead);
        if (assessed.status !== "pending") return assessed;
        const missing = required.checks.filter(name =>
          !checks.runs.some(check => check.name === name) &&
          (["Tests", "Race Tests"].includes(name) ||
            !checks.statuses.some(check => check.context === name)));
        if (missing.length) {
          if (registrationWaits++ === 24) return { status: "pending",
            reason: `Required CI checks did not register on ${expectedHead}: ${missing.join(", ")}` };
          await wait(15000);
        } else {
          if (activeWaits++ === 240) return { status: "pending",
            reason: `CI is still pending on ${expectedHead} after two hours of polling; inspect the PR checks before resuming` };
          await wait(30000);
        }
      }
    },
    // Per-job evidence works while sibling jobs still run and tolerates jobs
    // whose runner died before uploading logs. Only cancellation propagates.
    async failedLogs(cwd, checks) {
      const read = async args => {
        try { return { output: await gh(cwd, args) }; }
        catch (error) {
          if (signal?.aborted) throw error;
          return { error: String(error.message ?? error).slice(0, 2000) };
        }
      };
      const logs = [];
      const failures = [];
      for (const check of checks.failed) {
        const url = check.html_url ?? check.target_url ?? check.details_url ?? "";
        const run = /\/actions\/runs\/(\d+)/.exec(url)?.[1] ?? null;
        const name = check.name ?? check.context;
        if (!run || check.app?.slug !== "github-actions") {
          failures.push({ name, run, infrastructure: null });
          continue;
        }
        const log = await read(["api", `repos/${repository}/actions/jobs/${check.id}/logs`]);
        const notes = await read(["api", `repos/${repository}/check-runs/${check.id}/annotations`]);
        const annotations = notes.error ? [] :
          JSON.parse(notes.output || "[]").map(note => note.message ?? "").filter(Boolean);
        const text = log.error ? `Job log unavailable: ${log.error}` : log.output.slice(-32000);
        const infrastructure = classifyInfrastructure([...annotations, text].join("\n"));
        failures.push({ name, run, id: check.id, infrastructure, annotations });
        logs.push(`${name} (job ${check.id})\n${annotations.map(note => `annotation: ${note}`).join("\n")}\n${text}`);
      }
      const kinds = failures.map(failure => failure.infrastructure);
      const infrastructure = kinds.length && kinds.every(Boolean) ?
        (kinds.includes("billing") ? "billing" : "runner") : null;
      return { checks, logs, failures, infrastructure };
    },
    // Wait for every check on the head to finish so an infrastructure failure
    // is never retried while a sibling job could still report a real failure.
    async settle(cwd, head, polls = 240) {
      for (let attempt = 0; attempt < polls; attempt++) {
        const checks = await this.checks(cwd, head);
        if (checks.runs.every(check => check.status === "completed")) return true;
        await wait(30000);
      }
      return false;
    },
    // Rerun only failed jobs of completed workflow runs, then wait for GitHub
    // to register replacement check runs so stale failures are not reread.
    async rerunFailed(cwd, head, failures, polls = 20) {
      const runs = [...new Set(failures.map(failure => failure.run).filter(Boolean))];
      if (!runs.length) throw new Error("Infrastructure failure has no rerunnable Actions run");
      for (const run of runs) await gh(cwd, ["run", "rerun", run, "--repo", repository, "--failed"]);
      for (let attempt = 0; attempt < polls; attempt++) {
        const checks = await this.checks(cwd, head);
        if (failures.every(failure => checks.runs.some(check => check.name === failure.name && check.id > failure.id))) return true;
        await wait(15000);
      }
      return false;
    },
    async merge(cwd, number, head) {
      try {
        await gh(cwd, ["pr", "merge", String(number), "--repo", repository, "--squash", "--match-head-commit", head]);
      } catch (error) {
        // A lost response (for example a connection reset) can follow a merge
        // that GitHub completed. Only that exact head merged counts.
        let pr;
        try { pr = await this.view(cwd, number); } catch { throw error; }
        if (pr?.state !== "MERGED" || pr.headRefOid !== head) throw error;
        return pr;
      }
      return this.view(cwd, number);
    },
  };
}

export async function landPullRequest({
  root, work, task, expected, sessionId, signal, git, changes, stageReviewedTree, protection, api,
  validate, reviewIntegration, fixCI, ciFixRounds = 1, ciInfrastructureReruns = 2, checkpoint,
  watchCI = watch => watch(), wait = ms => delay(ms, undefined, { signal }), now = () => performance.now(),
}) {
  if (!validate || !reviewIntegration) throw new Error("PR landing requires local validation and integration-review hooks");
  const file = checkpoint ?? path.join(work.path, ".cardwork", "production-landing.json");
  await mkdir(path.dirname(file), { recursive: true });
  let state;
  try { state = JSON.parse(await readFile(file, "utf8")); }
  catch (error) { if (error.code !== "ENOENT") throw error; }
  if (state && (state.base !== work.base || state.reviewedTree !== expected.tree || state.sessionId !== sessionId)) {
    throw new Error("Landing checkpoint does not match the reviewed unit");
  }
  const save = () => writeJSON(file, state);
  const head = () => git(work.path, ["rev-parse", "HEAD"], signal);
  const fetchMain = async () => {
    await git(root, ["fetch", "origin", "main"], signal);
    return git(root, ["rev-parse", "refs/remotes/origin/main"], signal);
  };
  const clean = async () => {
    if (await git(work.path, ["status", "--porcelain"], signal)) throw new Error("Landing checkout contains unreviewed edits");
  };
  const finishPending = async () => {
    const pending = state.pending;
    if (!pending) return;
    if (pending.kind === "merge") {
      if (await head() === pending.parent) {
        await clean();
        await git(work.path, ["merge", "--no-edit", pending.main], signal);
      }
      const parents = (await git(work.path, ["rev-list", "--parents", "-n", "1", "HEAD"], signal)).split(/\s+/);
      if (parents.length !== 3 || parents[1] !== pending.parent || parents[2] !== pending.main) {
        throw new Error("Interrupted integration does not match the saved merge parents");
      }
      state.head = await head();
      state.validatedHead = null;
      state.reviewedHead = await git(work.path, ["rev-parse", "HEAD^{tree}"], signal) === pending.beforeTree ? state.head : null;
    } else if (pending.kind === "ci_commit") {
      if (await head() === pending.parent) {
        if (await git(work.path, ["write-tree"], signal) !== pending.tree ||
            await git(work.path, ["diff", "--name-only"], signal) ||
            await git(work.path, ["ls-files", "--others", "--exclude-standard"], signal)) {
          throw new Error("Interrupted CI repair changed after review");
        }
        await git(work.path, ["commit", "-m", pending.message], signal);
      }
      if (await git(work.path, ["rev-parse", "HEAD^"], signal) !== pending.parent ||
          await git(work.path, ["rev-parse", "HEAD^{tree}"], signal) !== pending.tree ||
          (await git(work.path, ["log", "-1", "--format=%B"], signal)).trim() !== pending.message.trim()) {
        throw new Error("Interrupted CI commit does not match the reviewed tree and parent");
      }
      state.head = await head();
      state.validatedHead = null;
      state.reviewedHead = state.head;
    } else {
      throw new Error("Unknown pending landing mutation");
    }
    delete state.pending;
    save();
  };
  if (!state) {
    const currentHead = await head();
    if (currentHead === work.base) {
      const current = await changes(work.path, signal);
      if (current.digest !== expected.digest || !current.files.length) throw new Error("Reviewed content changed or is empty");
      if (await stageReviewedTree(work.path, current.files, signal) !== expected.tree) throw new Error("Prepared tree changed");
      await git(work.path, ["commit", "-m", `${task.title}\n\nCo-authored-by: Copilot App <223556219+Copilot@users.noreply.github.com>\nCopilot-Session: ${sessionId}`], signal);
    } else {
      if (await git(work.path, ["rev-parse", "HEAD^"], signal) !== work.base ||
          await git(work.path, ["rev-parse", "HEAD^{tree}"], signal) !== expected.tree ||
          !(await git(work.path, ["log", "-1", "--format=%B"], signal)).includes(`Copilot-Session: ${sessionId}`)) {
        throw new Error("Unexpected task commits; refusing unreviewed publication");
      }
      await clean();
    }
    state = { base: work.base, reviewedTree: expected.tree, sessionId, head: await head(),
      reviewedHead: await head(), round: 0, ciFixes: 0 };
    save();
  }
  await finishPending();
  await clean();
  if (await head() !== state.head) throw new Error("Task head differs from the durable landing checkpoint");
  let pr = state.pr ? await api.view(work.path, state.pr.number) : await api.find(work.path, work.branch);
  if (pr?.state === "MERGED") return confirmMerged(pr);
  if (pr && pr.state !== "OPEN") throw new Error("Workflow PR was closed without merging; preserve the work");

  async function confirmMerged(merged) {
    if (merged.headRefOid !== state.head || !merged.mergeCommit?.oid) throw new Error("Merged PR does not match the validated workflow head");
    const main = await fetchMain();
    if (await git(root, ["merge-base", main, merged.mergeCommit.oid], signal) !== merged.mergeCommit.oid) {
      throw new Error("PR merge commit is not on remote main");
    }
    return { commit: merged.mergeCommit.oid, head: state.head, main, published: true,
      pr: { number: merged.number, url: merged.url }, ciFixes: state.ciFixes };
  }

  landing: for (;;) {
    let required = await protection(root, signal);
    const main = await fetchMain();
    if (await git(work.path, ["merge-base", main, state.head], signal) !== main) {
      const before = await git(work.path, ["rev-parse", "HEAD^{tree}"], signal);
      state.round++;
      state.pending = { kind: "merge", parent: state.head, main, beforeTree: before };
      save();
      await finishPending();
    }
    if (state.reviewedHead !== state.head) {
      await reviewIntegration({ round: state.round, head: state.head, main });
      await clean();
      if (await head() !== state.head) throw new Error("Integration reviewer committed outside landing");
      state.reviewedHead = state.head;
      save();
    }
    if (state.validatedHead !== state.head) {
      await validate({ round: state.round, head: state.head, main });
      await clean();
      if (await head() !== state.head) throw new Error("Validation changed the landing head");
      state.validatedHead = state.head;
      save();
    }
    // Push only the task branch. Never write refs/heads/main.
    await git(work.path, ["push", "origin", `HEAD:refs/heads/${work.branch}`], signal);
    pr ??= await api.create(work.path, work.branch, task);
    state.pr = { number: pr.number, url: pr.url };
    save();
    pr = await api.view(work.path, pr.number);
    if (pr.state === "MERGED") return confirmMerged(pr);
    const isStaleAncestor = async oid => {
      if (!/^[0-9a-f]{40}$/i.test(oid ?? "") || oid === state.head) return false;
      try { await git(work.path, ["merge-base", "--is-ancestor", oid, state.head], signal); return true; }
      catch (error) { if (signal?.aborted) throw error; return false; }
    };
    for (let sync = 0; pr.state === "OPEN" && pr.baseRefName === "main" && !pr.isDraft &&
        pr.headRefOid !== state.head && sync < headSyncMaxWaits && await isStaleAncestor(pr.headRefOid); sync++) {
      await wait(headSyncPollMs);
      pr = await api.view(work.path, pr.number);
      if (pr.state === "MERGED") return confirmMerged(pr);
    }
    let assessed = assessChecks(pr, await api.checks(work.path, state.head), required, state.head);
    let mergeStateDeadline;
    for (;;) {
      if (assessed.status === "pending") {
        assessed = await watchCI(() => api.watch(work.path, pr.number, state.head, required), { pr: state.pr, head: state.head });
        if (assessed.status === "merged") return confirmMerged(assessed.pr);
      }
      const finalGate = assessed.status === "ready";
      if (finalGate) {
        if (await fetchMain() !== main) continue landing;
      } else if (assessed.status === "not_mergeable" && settlingMergeStates.has(assessed.mergeStateStatus)) {
        // Check runs may finish before GitHub recomputes the PR's merge status.
        const observedAt = now();
        mergeStateDeadline ??= observedAt + mergeStateWindowMs;
        const remaining = mergeStateDeadline - observedAt;
        if (remaining <= 0) {
          assessed.reason += ` after five minutes waiting for merge status on ${state.head}`;
          break;
        }
        await wait(Math.min(mergeStatePollMs, remaining));
      } else {
        break;
      }
      pr = await api.view(work.path, pr.number);
      if (pr.state === "MERGED") return confirmMerged(pr);
      required = await protection(root, signal);
      assessed = assessChecks(pr, await api.checks(work.path, state.head), required, state.head);
      if (finalGate && assessed.status === "ready") return confirmMerged(await api.merge(work.path, pr.number, state.head));
    }
    if (assessed.status === "failed") {
      const evidence = await api.failedLogs(work.path, assessed);
      if (evidence.infrastructure) {
        // Code repair cannot fix GitHub-hosted failures. Let sibling jobs
        // finish first, then rerun failed jobs a bounded number of times.
        if (!await api.settle(work.path, state.head)) {
          return { status: "pending", reason: "CI jobs are still running after an infrastructure failure", published: false, pr: state.pr };
        }
        const settled = assessChecks(await api.view(work.path, pr.number),
          await api.checks(work.path, state.head), required, state.head);
        if (settled.status !== "failed" ||
            settled.failed.some(check => !evidence.failures.some(failure => failure.id === check.id))) continue;
        if (state.ciReruns?.head !== state.head) state.ciReruns = { head: state.head, count: 0 };
        const blocked = evidence.infrastructure === "billing";
        if (blocked && state.ciBlocked !== state.head) {
          // Pause for the account owner; resuming retries the same jobs.
          state.ciBlocked = state.head;
          save();
          return { status: "ci_blocked", reason: "GitHub Actions billing prevented CI jobs from starting", published: false, pr: state.pr, checks: assessed };
        }
        if (!blocked && state.ciReruns.count >= ciInfrastructureReruns) {
          return { status: "ci_failed", reason: "CI infrastructure failed after bounded reruns", published: false, pr: state.pr, checks: assessed };
        }
        if (blocked) delete state.ciBlocked;
        else state.ciReruns.count++;
        save();
        if (!await api.rerunFailed(work.path, state.head, evidence.failures)) {
          return { status: "pending", reason: "Rerun CI jobs have not registered yet", published: false, pr: state.pr };
        }
        continue;
      }
      if (!fixCI || state.ciFixes >= ciFixRounds) {
        return { status: "ci_failed", published: false, pr: state.pr, checks: assessed };
      }
      const before = state.head;
      state.ciFixes++;
      state.round++;
      save();
      await fixCI({ round: state.ciFixes, head: before, main, ...evidence });
      if (await head() !== before) throw new Error("CI fixer committed outside landing");
      const fixed = await changes(work.path, signal);
      if (!fixed.files.length) throw new Error("CI fixer produced no changes; no empty success");
      state.pending = { kind: "ci_commit", parent: before,
        tree: await stageReviewedTree(work.path, fixed.files, signal),
        message: `Fix CI: ${task.title}\n\nCo-authored-by: Copilot App <223556219+Copilot@users.noreply.github.com>\nCopilot-Session: ${sessionId}` };
      save();
      await finishPending();
      continue;
    }
    if (assessed.status === "behind") {
      if (await fetchMain() !== main) continue;
      return { status: "pending", reason: "GitHub still reports the PR behind main", published: false, pr: state.pr };
    }
    return { ...assessed, published: false, pr: state.pr };
  }
}
