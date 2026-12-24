import { appendFileSync, existsSync, readFileSync, writeFileSync, renameSync } from "node:fs";
import { randomUUID } from "node:crypto";

export function writeJSON(destination, value) {
  const temporary = `${destination}.${randomUUID()}.tmp`;
  writeFileSync(temporary, JSON.stringify(value, null, 2) + "\n");
  renameSync(temporary, destination);
}

// Persist only attribution and billing facts, never prompts, responses or tokens'
// contents. Sequence identity deduplicates live and replayed usage receipts.
export function observeUsage(session, runId, file, onError) {
  const agents = new Set();
  const keys = new Set();
  if (existsSync(file)) {
    for (const row of readReceipts(file)) {
      if (row.kind === "agent") agents.add(row.agentId);
      if (row.kind === "usage") keys.add(row.key);
    }
  }
  return session.on(event => {
    try {
      if (event.type === "subagent.started" &&
          (event.data?.workflowRunId === runId || agents.has(event.data?.parentId))) {
        if (!event.agentId) throw new Error("Workflow agent event has no agent ID");
        agents.add(event.agentId);
        appendFileSync(file, JSON.stringify({
          kind: "agent", runId, agentId: event.agentId, parentId: event.data.parentId ?? null,
        }) + "\n");
      }
      if (!agents.has(event.agentId) ||
          !["assistant.usage", "session.usage_record"].includes(event.type)) return;
      const usage = event.data?.usage ?? event.data;
      const identity = usage.accounting;
      const key = identity
        ? `${identity.sourceSessionId}:${identity.sequence}`
        : event.id;
      if (!key) throw new Error("Usage event has no deduplication identity");
      if (keys.has(key)) return;
      keys.add(key);
      const nanoAiu = usage.copilotUsage?.totalNanoAiu;
      appendFileSync(file, JSON.stringify({
        kind: "usage", runId, key, agentId: event.agentId, at: event.timestamp,
        model: usage.model ?? null, reasoningEffort: usage.reasoningEffort ?? null,
        nanoAiu: Number.isSafeInteger(nanoAiu) && nanoAiu >= 0 ? nanoAiu : null,
        inputTokens: usage.inputTokens ?? null, outputTokens: usage.outputTokens ?? null,
        cacheReadTokens: usage.cacheReadTokens ?? null, cacheWriteTokens: usage.cacheWriteTokens ?? null,
      }) + "\n");
    } catch (error) {
      onError(error);
    }
  });
}

export function readReceipts(file) {
  return existsSync(file) ? readFileSync(file, "utf8").split("\n").filter(Boolean).map(JSON.parse) : [];
}

export function summarize(detail, stages, receipts) {
  const parents = new Map(receipts.filter(r => r.kind === "agent").map(r => [r.agentId, r.parentId]));
  const byAgent = new Map(detail.agents.map(a => [a.agentId, a]));
  const byLabel = new Map(stages.map(stage => [stage.label, stage]));
  const assigned = new Map();
  const seen = new Set();
  let observedNanoAiu = 0;
  let missingBillingReceipts = 0;
  for (const receipt of receipts) {
    if (receipt.kind !== "usage" || seen.has(receipt.key)) continue;
    seen.add(receipt.key);
    let id = receipt.agentId;
    const ancestry = new Set();
    while (!byAgent.has(id) && parents.has(id) && !ancestry.has(id)) {
      ancestry.add(id);
      id = parents.get(id);
    }
    const agent = byAgent.get(id);
    const stage = agent && byLabel.get(agent.label);
    if (receipt.nanoAiu === null) missingBillingReceipts++;
    else observedNanoAiu += receipt.nanoAiu;
    if (!stage) continue;
    const model = receipt.model ?? agent.model?.resolved ?? agent.resolvedModel ?? null;
    const key = JSON.stringify([stage.taskType, stage.taskId, stage.unitIndex ?? null, stage.phase, model]);
    const group = assigned.get(key) ?? {
      taskType: stage.taskType, taskId: stage.taskId, phase: stage.phase,
      unitIndex: stage.unitIndex ?? null,
      model,
      observedNanoAiu: 0, calls: 0, missingBillingReceipts: 0,
    };
    group.calls++;
    if (receipt.nanoAiu === null) group.missingBillingReceipts++;
    else group.observedNanoAiu += receipt.nanoAiu;
    assigned.set(key, group);
  }
  const agents = detail.agents.map(agent => ({
    agentId: agent.agentId, label: agent.label, status: agent.status,
    requestedModel: agent.model?.requested ?? agent.requestedModel ?? null,
    resolvedModel: agent.model?.resolved ?? agent.resolvedModel ?? null,
    activeMs: agent.activeMs, startedAt: agent.startedAt ?? null, completedAt: agent.completedAt ?? null,
    attribution: byLabel.get(agent.label) ?? null,
  }));
  for (const agent of agents) {
    const stage = agent.attribution;
    if (!stage) continue;
    const key = JSON.stringify([stage.taskType, stage.taskId, stage.unitIndex ?? null, stage.phase, agent.resolvedModel]);
    const group = assigned.get(key) ?? {
      taskType: stage.taskType, taskId: stage.taskId, phase: stage.phase, model: agent.resolvedModel,
      unitIndex: stage.unitIndex ?? null,
      observedNanoAiu: 0, calls: 0, missingBillingReceipts: 0,
    };
    group.activeMs = (group.activeMs ?? 0) + agent.activeMs;
    group.agents = (group.agents ?? 0) + 1;
    assigned.set(key, group);
  }
  const allocated = [...assigned.values()].reduce((sum, g) => sum + g.observedNanoAiu, 0);
  const runtimeNanoAiu = detail.consumed.nanoAiu;
  const missingAgentUsage = agents.some(agent => !receipts.some(r => r.kind === "usage" && r.agentId === agent.agentId));
  const matched = runtimeNanoAiu === allocated && missingBillingReceipts === 0 && !missingAgentUsage;
  return {
    runId: detail.runId, workflowName: detail.workflowName, runtimeStatus: detail.status,
    observedAt: detail.observedAt,
    runtimeActiveMs: detail.consumed.activeMs, runtimeNanoAiu, runtimeAic: runtimeNanoAiu / 1e9,
    observedNanoAiu, unallocatedNanoAiu: runtimeNanoAiu - allocated,
    reconciliation: matched ? "matched" : "incomplete",
    missingBillingReceipts,
    groups: [...assigned.values()].map(group => ({
      ...group, observedAic: group.observedNanoAiu / 1e9,
      complete: matched,
    })),
    agents, stages,
    note: "AIC = nano-AIU / 1e9, not USD. Missing/delayed attribution is unallocated, not zero. Agent active time differs from stage elapsed time and run wall time. Outer chat, CI and provider-independent compute are outside native workflow AIC.",
  };
}

// Every recorded review round for a unit. Runs before policy 1.10.0 kept only
// the final rejecting verdict on the unit itself.
export function reviewHistory(unit, stages) {
  const rounds = (stages ?? []).filter(stage => stage.verdict && stage.unitIndex === unit.index)
    .map(stage => ({ phase: stage.phase, round: stage.round, verdict: stage.verdict, findings: stage.findings ?? [] }));
  if (rounds.length || !unit.verdict) return rounds;
  return [{ phase: "final review", round: null, verdict: unit.verdict.verdict, findings: unit.verdict.findings ?? [] }];
}

// Same-run conversion only. Retained worktrees link outcomes across ledgers;
// don't charge a previous run's fix to an unrelated unit in this report.
export function engineYield(units, groups, reconciliation) {
  const engine = units.filter(u => u.task?.taskType === "engine" && u.worktree);
  const converted = new Set(engine.filter(u => u.status === "landed" && u.task.defect).map(u => u.task.defect.oracleId));
  for (const u of units) {
    if (u.status !== "landed") continue;
    // Grouped returns list every member; older ledgers have one link.
    const links = u.task?.followups?.length ? u.task.followups : u.task?.followup ? [u.task.followup] : [];
    for (const link of links) {
      if (!engine.some(e => e.worktree === link.engineWorktree)) continue;
      if (u.prepared?.delivered?.newlySupported?.some(c => c.oracleId === link.oracleId)) converted.add(link.oracleId);
    }
  }
  const aic = groups.filter(g => g.taskType === "engine").reduce((n, g) => n + g.observedAic, 0);
  return { observedEngineAic: aic, cards: converted.size,
    aicPerCard: reconciliation === "matched" && converted.size ? aic / converted.size : null };
}

export function attentionUnits({ units = [], groups = [], reconciliation, telemetryError, currentUnit, error }) {
  const costKnown = reconciliation === "matched" && !telemetryError &&
    !groups.some(g => g.unitIndex == null && g.observedAic !== 0);
  const interrupted = currentUnit && error && !error.cancelled && !units.some(unit => unit.index === currentUnit.index);
  const finished = interrupted ? [...units, { ...currentUnit, status: "interrupted", reason: error.message }] : units;
  return finished.filter(unit => !["landed", "already_supported", "split"].includes(unit.status) &&
      !(unit.status === "stopped" && !unit.reason) &&
      !(unit.status === "blocked" && unit.task?.taskType === "card" && unit.result?.blockedCards?.length))
    .map(unit => ({
      index: unit.index, taskId: unit.task?.id, title: unit.task?.title, issue: unit.task?.issue, status: unit.status,
      reason: unit.reason || unit.landing?.reason || unit.validation?.error?.split("\n")[0] ||
        (unit.status === "evidence_missing" ? "Completion had no verifiable evidence" : unit.result?.summary) || unit.status,
      findings: unit.verdict?.findings ?? [],
      waitingCards: (unit.task?.waitingCards ?? []).map(card => card.name),
      pr: unit.landing?.pr?.url,
      retained: !!unit.worktree,
      resumable: !!unit.worktree && unit.task?.taskType === "engine" && unit.result?.status === "complete" &&
        !!unit.result.evidence?.length && (["review_incomplete", "validation_failed", "budget_exhausted"].includes(unit.status) ||
          (unit.status === "review_rejected" && !!unit.verdict?.findings?.length)),
      aic: costKnown ? groups.filter(g => g.unitIndex === unit.index).reduce((sum, g) => sum + g.observedAic, 0) : null,
    })).sort((a, b) => (b.aic ?? -1) - (a.aic ?? -1) || a.index - b.index);
}

export function reviewMetrics(report) {
  const { units = [], stages = [], agents = [], groups = [] } = report;
  const first = stages.filter(s => s.phase === "review" && s.verdict && s.unitIndex != null);
  const rounds = units.filter(u => !u.task?.resumedFrom).flatMap(u => u.reviewProgress ?? []);
  const repairs = {};
  for (const stage of stages.filter(s => s.phase === "review_fix")) {
    const unit = units.find(u => u.index === stage.unitIndex);
    if (!unit?.reviewProgress) continue;
    const before = unit.reviewProgress.find(r => r.round === stage.round - 1);
    const after = unit.reviewProgress.find(r => r.round === stage.round);
    const model = agents.find(a => a.label === stage.label)?.resolvedModel ?? "unknown";
    const metric = repairs[`${model} / attempt ${stage.round}`] ??= { attempted: 0, resolved: 0, unverified: 0 };
    metric.attempted++;
    if (!before || !after) metric.unverified++;
    else if (before.outstanding.every(id => after.fixedFindings.includes(id))) metric.resolved++;
  }
  const astra = groups.filter(g => g.taskType === "engine" && g.model === "gpt-6.3-astra");
  const escalated = new Set(astra.map(g => g.unitIndex).filter(index => index != null));
  const resumed = units.filter(u => u.task?.resumedFrom);
  return {
    attentionAic: report.attention.every(u => u.aic != null) && report.reconciliation === "matched" && !report.telemetryError ?
      report.attention.reduce((sum, u) => sum + u.aic, 0) : null,
    firstReviews: first.length, firstApprovals: first.filter(s => {
      const progress = units.find(u => u.index === s.unitIndex)?.reviewProgress;
      return progress ? progress.some(r => r.round === 0 && r.approved) : s.verdict === "approve" && !s.findings?.length;
    }).length,
    firstFindings: rounds.filter(r => r.round === 0).reduce((sum, r) => sum + r.newFindings.length, 0),
    totalFindings: rounds.reduce((sum, r) => sum + r.newFindings.length, 0),
    repairs,
    astraObservedAic: astra.reduce((sum, g) => sum + g.observedAic, 0),
    astraFinishedUnits: units.filter(u => escalated.has(u.index)).length,
    astraLandedUnits: units.filter(u => escalated.has(u.index) && u.status === "landed").length,
    resumedUnits: resumed.length,
    recoveredUnits: resumed.filter(u => ["landed", "already_supported"].includes(u.status)).length,
  };
}

export function writeReport(directory, report) {
  report.engineYield = engineYield(report.units ?? [], report.groups, report.reconciliation);
  report.attention = attentionUnits(report);
  report.reviewMetrics = reviewMetrics(report);
  const destination = `${directory}/report.json`;
  writeJSON(destination, report);
  const cells = value => `"${String(value ?? "").replaceAll('"', '""')}"`;
  const columns = ["unitIndex", "taskType", "taskId", "phase", "model", "activeMs", "calls", "observedAic", "complete"];
  const csv = [columns.join(","), ...report.groups.map(row => columns.map(k => cells(row[k])).join(","))];
  writeFileSync(`${directory}/costs.csv`, csv.join("\n") + "\n");
  const cell = value => String(value ?? "unknown").replaceAll("|", "\\|").replaceAll("\n", " ");
  const metrics = report.reviewMetrics;
  const ratio = (value, total) => total ? `${value}/${total}` : "n/a";
  const markdown = [
    "# Council4 production run",
    "",
    `Run: \`${report.runId}\` · policy: \`${report.policyVersion}\` · status: **${report.outcome ?? report.runtimeStatus}**${report.finishedAt ? ` · finished: ${report.finishedAt}` : ""}`,
    "",
    `Native total: **${report.runtimeAic.toFixed(6)} AIC**. Accounting: **${report.reconciliation}**. Unallocated: **${(report.unallocatedNanoAiu / 1e9).toFixed(6)} AIC**.`,
    `Engine: ${report.engineYield.observedEngineAic.toFixed(2)} observed AIC; ${report.engineYield.cards} linked cards admitted or repaired in this run; AIC/card: ${report.engineYield.aicPerCard?.toFixed(2) ?? "n/a"}.`,
    "",
    `## Needs attention (${report.attention.length})`,
    "",
    ...report.attention.flatMap(unit => [
      `- **Unit ${unit.index} — ${cell(unit.status)}** · ${unit.aic == null ? "AIC unknown" : `${unit.aic.toFixed(2)} AIC`} · ` +
        `${unit.issue ? `[#${unit.issue}](https://github.com/natefinch/council4/issues/${unit.issue}) · ` : ""}${cell(unit.title ?? unit.taskId)}`,
      `  - ${cell(unit.reason)}${unit.waitingCards.length ? ` · Waiting: ${cell(unit.waitingCards.join(", "))}` : ""}`,
      ...unit.findings.map(finding => `  - ${cell(finding)}`),
      ...(unit.pr ? [`  - [Open PR](${unit.pr})`] : []),
      ...(unit.resumable ? [`  - Resume: \`resumeUnits: [{runId: "${report.runId}", index: ${unit.index}}]\``] :
        unit.retained ? ["  - Worktree retained for inspection."] : []),
    ]),
    "",
    `Attention spend: ${metrics.attentionAic == null ? "unknown" :
      `${metrics.attentionAic.toFixed(2)} AIC${report.runtimeAic ? ` (${(100 * metrics.attentionAic / report.runtimeAic).toFixed(1)}% of run)` : ""}`}. ` +
      `First-review approvals: ${ratio(metrics.firstApprovals, metrics.firstReviews)}. Distinct tracked findings found on first review: ${ratio(metrics.firstFindings, metrics.totalFindings)}.`,
    `Engine Astra spend: ${metrics.astraObservedAic.toFixed(2)} observed AIC; units landed: ${ratio(metrics.astraLandedUnits, metrics.astraFinishedUnits)}. ` +
      `Retained units recovered in this run: ${ratio(metrics.recoveredUnits, metrics.resumedUnits)}.`,
    ...Object.entries(metrics.repairs).map(([key, counts]) =>
      `- Review repair ${cell(key)}: ${counts.resolved}/${counts.attempted} verified all assigned findings resolved; ${counts.unverified} unverified.`),
    "",
    "| Unit | Task type | Task | Stage | Actual model | Agent active seconds | Observed AIC | Complete accounting |",
    "| --- | --- | --- | --- | --- | ---: | ---: | --- |",
    ...report.groups.map(row => `| ${[row.unitIndex ?? "unrecorded", row.taskType, row.taskId, row.phase, row.model,
      row.activeMs == null ? "unknown" : (row.activeMs / 1000).toFixed(2),
      row.observedAic.toFixed(6), row.complete ? "yes" : "no"].map(cell).join(" | ")} |`),
    "",
    "## Outcomes",
    "",
    ...(report.units ?? []).flatMap(unit => [
      `- ${cell(unit.task?.taskType)} / ${cell(unit.task?.id)}: **${cell(unit.status)}**${unit.landing?.commit ? ` (\`${unit.landing.commit}\` on origin/main)` : ""}`,
      ...(unit.task?.routing ? [
        `  - ${cell(unit.task.routing.complexity)} → ${cell(unit.task.routing.initialModel)}: ${cell(unit.task.routing.reason)}`,
        ...report.stages.filter(s => s.unitIndex === unit.index && s.escalatedFrom)
          .map(s => `  - ${cell(s.phase)} ${s.round}: ${cell(s.escalatedFrom)} → ${cell(s.requestedModel)} (${cell(s.routeReason)})`),
      ] : []),
      ...reviewHistory(unit, report.stages).flatMap(review => [
        `  - ${cell(review.phase)}${review.round == null ? "" : ` ${review.round}`}: **${cell(review.verdict)}**`,
        ...review.findings.map(finding => `    - ${cell(finding)}`),
      ]),
    ]),
    "",
    report.error ? `**Run error:** ${cell(report.error.message)}` : "",
    report.note,
  ];
  writeFileSync(`${directory}/report.md`, markdown.join("\n") + "\n");
}
