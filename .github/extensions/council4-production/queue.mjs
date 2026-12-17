import { mkdir, readFile, writeFile } from "node:fs/promises";
import path from "node:path";
import { followupLinks } from "./selection.mjs";

export async function queueView(workPath, corpus, command, signal) {
  return JSON.parse(await command(workPath, "go", ["run", "./cmd/cardqueue", "-operation", "view", "-corpus", corpus], signal));
}

// The first complete JSON object in text; agents sometimes append commentary.
export function firstJSONObject(text) {
  const start = text.indexOf("{");
  if (start < 0) throw new Error("Batch plan has no JSON object");
  let depth = 0, inString = false, escaped = false;
  for (let i = start; i < text.length; i++) {
    const c = text[i];
    if (inString) {
      if (escaped) escaped = false;
      else if (c === "\\") escaped = true;
      else if (c === '"') inString = false;
    } else if (c === '"') inString = true;
    else if (c === "{") depth++;
    else if (c === "}" && --depth === 0) return JSON.parse(text.slice(start, i + 1));
  }
  throw new Error("Batch plan JSON is incomplete");
}

// Selector agents copy 36-character Oracle and printing IDs by hand and
// sometimes corrupt them; card names are reliable. Rebuild every plan identity
// from the saved queue: an exact Oracle ID match wins, otherwise the unique
// candidate (unclaimed and unbatched, or blocked) with that name.
export function normalizeBatchPlan(text, queue) {
  const plan = firstJSONObject(text);
  if (!Array.isArray(plan.batches) || plan.batches.length !== 1 || !Array.isArray(plan.records)) {
    throw new Error("Batch plan needs exactly one batch and its records");
  }
  const candidate = record => (record.status === "unclaimed" && !record.batch) || record.status === "blocked";
  const byID = new Map(queue.records.map(record => [record.oracle_id, record]));
  const records = plan.records.map(planned => {
    const exact = byID.get(planned.oracle_id);
    if (exact?.name === planned.name && candidate(exact)) return { ...planned, oracle_id: exact.oracle_id, revision: exact.revision };
    const named = queue.records.filter(record => record.name === planned.name && candidate(record));
    if (named.length !== 1) {
      throw new Error(`${planned.name}: ${named.length ? "ambiguous name; give its exact Oracle ID" : "not an unbatched or blocked queue card"}`);
    }
    return { ...planned, oracle_id: named[0].oracle_id, revision: named[0].revision };
  });
  const ids = records.map(record => record.oracle_id);
  if (new Set(ids).size !== ids.length) throw new Error("Batch plan names the same card twice");
  return { ...plan, corpus_sha256: queue.corpus_sha256, records,
    batches: [{ ...plan.batches[0], oracle_ids: ids }] };
}

// prerequisiteEvidence maps a filled gap issue to {runtime_revision, evidence};
// plan members still blocked on that issue are reassessed before batching.
export async function prepareCardBatch({ workPath, task, corpus, owner, planPath, command, signal, prerequisiteEvidence = {}, before }) {
  const manifest = path.join(workPath, "testdata/card-authoring/production.json");
  const run = (operation, args = []) => command(workPath, "go", ["run", "./cmd/cardqueue",
    "-operation", operation, "-manifest", manifest, "-owner", owner, "-corpus", corpus, ...args], signal);
  const queue = before ?? await queueView(workPath, corpus, command, signal);
  const saved = queue.batches.find(batch => batch.id === task.id);
  const links = followupLinks(task);
  if (saved && links.some(link => !saved.oracle_ids.includes(link.oracleId))) {
    throw new Error("Saved batch does not contain its waiting card");
  }
  if (!saved) {
    if (!task.batchPlan?.trim()) throw new Error("Card selection needs a saved batch or an explicit reviewed batch plan");
    const plan = JSON.parse(task.batchPlan);
    if (!plan || plan.corpus_sha256 !== queue.corpus_sha256 ||
        !Array.isArray(plan.batches) || plan.batches.length !== 1 || plan.batches[0].id !== task.id) {
      throw new Error("New card selection has an invalid or mismatched reviewed batch plan");
    }
    await mkdir(path.dirname(planPath), { recursive: true });
    const current = new Map(queue.records.map(record => [record.oracle_id, record]));
    const blocked = (plan.records ?? []).map(record => current.get(record.oracle_id))
      .filter(record => record?.status === "blocked");
    if (blocked.length) {
      const records = blocked.map(record => {
        const evidence = (task.memberPrerequisites?.[record.oracle_id] ?? prerequisiteEvidence)[record.blocker];
        if (!evidence) throw new Error(`${record.name} is still blocked by #${record.blocker}; that gap has not been filled`);
        return { oracle_id: record.oracle_id, revision: record.revision, name: record.name,
          reassessment: { issue: record.blocker, ...evidence } };
      });
      const reassessPath = planPath.replace(/\.json$/, "-reassess.json");
      await writeFile(reassessPath, JSON.stringify({ corpus_sha256: queue.corpus_sha256, records }, null, 2) + "\n");
      await run("reassess", ["-plan", reassessPath]);
    }
    await writeFile(planPath, JSON.stringify(plan, null, 2) + "\n");
    // The existing CLI validates exact identity, prerequisites and ownership;
    // this helper never independently promotes a candidate as ready.
    await run("add-reviewed-batch", ["-batch", task.id, "-plan", planPath]);
  } else if (task.batchPlan?.trim()) {
    throw new Error("A reviewed plan cannot rewrite an existing saved batch");
  }
  // claim itself requires the next executable saved batch (or, for a
  // follow-up, exactly this batch) and prints the claimed state, so the queue
  // is loaded once rather than before and after the claim.
  const claimed = await run(links.length || task.skippedWaitingBatch || task.probe ? "claim-followup" : "claim", ["-batch", task.id]);
  const resumed = JSON.parse(claimed.trim() || await run("next"));
  if (resumed.batch?.id !== task.id || !resumed.cards?.length ||
      resumed.cards.some(card => card.status !== "claimed" || card.owner !== owner)) {
    throw new Error("Coordinator could not verify the durable whole-batch claim");
  }
  return { batchId: task.id, owner, cards: resumed.cards.map(card => ({
    oracleId: card.oracle_id, revision: card.revision, name: card.name,
  })) };
}

// blocked lists members the worker left unregistered, each on its canonical
// Engine gap: [{ oracleId, gap, reason }]. The rest of the batch is admitted
// and those members are blocked, so finished cards land without waiting.
export async function verifyCardBatch({ workPath, batchId, corpus, owner, command, signal, claim, blocked = [], planPath, validate }) {
  const manifest = path.join(workPath, "testdata/card-authoring/production.json");
  const gaps = new Map(blocked.map(card => [card.oracleId, card]));
  if (!claim?.cards.length || claim.batchId !== batchId || claim.owner !== owner) throw new Error("Missing coordinator claim");
  const queue = JSON.parse(await readFile(manifest, "utf8"));
  const batch = queue.batches.find(candidate => candidate.id === batchId);
  const members = claim.cards.map(c => ({ oracle_id: c.oracleId, revision: c.revision, name: c.name }));
  if (gaps.size !== blocked.length || [...gaps.keys()].some(id => !members.some(card => card.oracle_id === id))) {
    throw new Error("Blocked cards must be distinct members of the claimed batch");
  }
  const run = (operation, args = []) => command(workPath, "go", ["run", "./cmd/cardqueue", "-operation", operation,
    "-manifest", manifest, "-owner", owner, "-corpus", corpus, "-batch", batchId, ...args], signal);
  let after, settle;
  if (batch) {
    const claimed = queue.records.filter(r => r.batch === batchId);
    if (claimed.length !== members.length || batch.oracle_ids.length !== members.length ||
        members.some(m => !batch.oracle_ids.includes(m.oracle_id) || !claimed.some(r => r.oracle_id === m.oracle_id &&
          r.revision === m.revision && r.name === m.name && r.status === "claimed" && r.owner === owner))) {
      throw new Error("Workers changed queue ownership or partially promoted the card batch");
    }
    if (gaps.size) {
      const file = planPath ?? path.join(workPath, ".cardwork", `settle-${batchId}.json`);
      await mkdir(path.dirname(file), { recursive: true });
      await writeFile(file, JSON.stringify({ corpus_sha256: queue.corpus_sha256, records: members
        .filter(card => gaps.has(card.oracle_id)).map(card => ({ oracle_id: card.oracle_id, revision: card.revision,
          name: card.name, blocker: gaps.get(card.oracle_id).gap, reason: gaps.get(card.oracle_id).reason })) }, null, 2) + "\n");
      settle = extra => run("settle", ["-plan", file, ...extra]);
    } else {
      settle = extra => run("verify", extra);
    }
    after = JSON.parse(await settle(["-preview"]));
  } else {
    // Settlement removes completed work. Repairs and replay must recheck
    // the original claim against the current registry, not a saved success.
    const ids = members.filter(m => !gaps.has(m.oracle_id)).map(m => m.oracle_id);
    after = JSON.parse(await run("view", ["-oracle-ids", ids.join(",")]));
  }
  const current = new Map(after.records.map(r => [r.oracle_id, r]));
  const admitted = [];
  for (const member of members) {
    const r = current.get(member.oracle_id);
    if (!r || r.revision !== member.revision || r.name !== member.name || r.owner ||
        (gaps.has(r.oracle_id) ? r.status !== "blocked" || r.blocker !== gaps.get(r.oracle_id).gap || r.batch
          : r.status !== "implemented-verified" || !r.evidence)) {
      throw new Error("Workers changed queue ownership or partially promoted the card batch");
    }
    if (!gaps.has(r.oracle_id)) admitted.push(r);
  }
  if (!admitted.length) throw new Error("No admitted member in the completed batch");
  const evidence = await validate(admitted, after);
  if (settle) await settle([]);
  return evidence;
}
