// Models, effort and context come only from policy, never from a worker's
// handoff or the issue text. The implementation slot is also the safe fallback.
export const workerSlots = {
  card: ["implementation", "escalation"],
  engine: ["simple", "moderate", "implementation"],
};

const scopes = ["admission", "extension", "new", "unknown"];
const risks = ["timing", "identity", "payment", "replacement", "hidden_information", "persistent_state"];
export const factsSchema = {
  type: "object", required: ["scope", "mechanisms", "changes", "passingRuntimeTest"],
  properties: {
    scope: { type: "string", enum: scopes },
    mechanisms: { type: "array", items: { type: "string" } },
    changes: { type: "array", items: { type: "string", enum: risks } },
    passingRuntimeTest: { type: "string" },
  },
};

function citesRuntimeTest(evidence, name) {
  if (!/^Test[\p{L}\p{N}_]+(?:\/[^\s/]+)*$/u.test(name)) return false;
  return typeof evidence === "string" && evidence.split(/[^\p{L}\p{N}_/-]+/u).includes(name);
}

export function predict(task) {
  if (task.taskType === "card") return { complexity: "routine", reason: "Card authoring with existing operations" };
  const mechanisms = new Set(), changes = new Set();
  let unknown = !!task.defect || !task.waitingCards?.length;
  let extension = false;
  for (const card of task.waitingCards ?? []) {
    const f = card.facts;
    if (!scopes.includes(f?.scope) || !Array.isArray(f.changes) || !f.changes.every(c => risks.includes(c)) ||
        !Array.isArray(f.mechanisms) || !f.mechanisms.length ||
        !f.mechanisms.every(m => typeof m === "string" && m.trim()) || typeof f.passingRuntimeTest !== "string") {
      unknown = true;
      continue;
    }
    for (const change of f.changes) changes.add(change);
    for (const mechanism of f.mechanisms) mechanisms.add(mechanism.trim().toLowerCase());
    if (f.scope === "new") changes.add("new mechanism");
    if (f.scope === "extension") extension = true;
    if (f.scope === "unknown" || (f.scope === "admission" && !citesRuntimeTest(card.evidence, f.passingRuntimeTest))) {
      unknown = true;
    }
  }
  if (mechanisms.size > 1) changes.add("interacting mechanisms");
  if (changes.size) return { complexity: "complex", reason: `Changes ${[...changes].sort().join(", ")}` };
  if (unknown) return { complexity: "unknown", reason: "Incomplete handoff or unproven runtime behavior" };
  if (extension) return { complexity: "moderate", reason: "Extends one existing mechanism" };
  return { complexity: "simple", reason: "Admission only; each handoff cites a passing runtime probe" };
}

export function predictRoute(policy, task) {
  const { complexity, reason } = predict(task);
  const slot = ["simple", "moderate"].includes(complexity) ? complexity : "implementation";
  return { complexity, reason, slot, initialModel: policy.models[task.taskType][slot].model };
}

// Positive evidence only: missing logs and generic nonzero exits do not
// justify increasing the repair budget or paying for a stronger model.
function failureKind(phase, feedback) {
  if (phase === "review_fix") {
    return feedback?.findings?.length && ["rules", "mechanical"].includes(feedback.repairKind)
      ? feedback.repairKind : "unknown";
  }
  const text = phase === "ci_fix" ? (feedback?.logs ?? []).join("\n") : feedback?.error ?? "";
  if (/--- FAIL:\s+(?:Test|Example|Fuzz)|WARNING: DATA RACE|panic: (?!test timed out)/.test(text)) return "rules";
  if (/\[build failed\]|\.go:\d+:\d+: (?:undefined:|syntax error|cannot |not enough |too many |.*not used)|git diff --check failed|trailing whitespace|gofmt -[ld]/i.test(text)) return "mechanical";
  return "unknown";
}

export function stageRoute(policy, task, phase, round, feedback, stages) {
  const models = policy.models;
  if (phase === "selection") return { settings: models.selection };
  const type = task.taskType, slots = workerSlots[type], config = models[type];
  if (phase === "split") return { settings: config.split };
  if (["review", "re_review", "resume_proof", "ci_review", "integration_review"].includes(phase)) {
    if (type === "engine" && phase === "re_review" && feedback?.disputedFinding &&
        !stages.some(s => s.unitIndex === task.unitIndex && s.taskId === task.id && s.disputedFinding)) {
      return { settings: config.dispute_review, escalatedFrom: config.review.model,
        disputedFinding: feedback.disputedFinding, routeReason: `Conflicting cited interpretations (${feedback.disputedFinding})` };
    }
    return { settings: config.review, routeReason: "Independent review" };
  }
  if (phase === "gap_check") return { settings: config.review, routeReason: "Independent check of reported Engine gaps" };
  const route = task.routing ?? predictRoute(policy, task);
  if (["implementation", "probe", "gap_retry"].includes(phase)) {
    return { settings: config[route.slot], workerSlot: route.slot, routeReason: route.reason };
  }
  if (!["integration_fix", "validation_fix", "review_fix", "ci_fix"].includes(phase)) {
    throw new Error(`Unknown production stage ${type}/${phase}`);
  }
  const previous = stages.findLast(s => s.unitIndex === task.unitIndex && s.taskId === task.id &&
    s.taskType === type && slots.includes(s.workerSlot))?.workerSlot ?? route.slot;
  const kind = failureKind(phase, feedback);
  if (phase === "ci_fix" && kind === "mechanical") {
    if (round === 1) return { settings: config.ci_fix, repairKind: kind, routeReason: "Mechanical CI repair" };
    return { settings: config[route.slot], repairKind: kind, routeReason: "Retry with original implementer" };
  }
  if (type === "engine") {
    const repeated = phase === "review_fix" && feedback?.repeatedFinding;
    const next = repeated ? slots[Math.min(slots.indexOf(route.slot) + 1, slots.indexOf("implementation"))] : route.slot;
    return { settings: config[next], workerSlot: next, repairKind: kind,
      routeReason: repeated ? `Same behavioral finding survived repair (${repeated})` : "Use original implementation tier",
      ...(next !== route.slot && { escalatedFrom: config[route.slot].model }) };
  }
  const next = kind === "rules" ? slots[slots.indexOf(previous) + 1] ?? previous : previous;
  return { settings: config[next], workerSlot: next, repairKind: kind,
    routeReason: kind === "rules" ? "Behavioral failure" : kind === "mechanical" ? "Mechanical repair" : "Keep current implementer",
    ...(next !== previous && { escalatedFrom: config[previous].model }) };
}

// Each stage runs as a repository agent whose tool list is limited to its job.
export function stageAgent(phase) {
  if (["selection", "split"].includes(phase)) return "council4-selector";
  if (["review", "re_review", "resume_proof", "ci_review", "integration_review", "gap_check"].includes(phase)) return "council4-reviewer";
  return "council4-author";
}

export const productionAgents = ["council4-author", "council4-selector", "council4-reviewer"];

// An unknown agent makes every ctx.agent call return null, which looks like a
// failed worker. Confirm the restricted agents loaded before spending credits.
export function checkAgents(agents) {
  for (const name of productionAgents) {
    const agent = agents.find(a => a.name === name);
    if (!agent) throw new Error(`Production agent ${name} is not loaded; check .github/agents/${name}.agent.md`);
    if (!agent.tools?.length) throw new Error(`Production agent ${name} has no tool limits`);
  }
}
