import { predict } from "./routing.mjs";

export function issueNumber(value) {
  const text = String(value ?? "").trim();
  const match = /^(?:#|gap-|issue-)?(\d+)$/.exec(text) ?? /\/issues\/(\d+)$/.exec(text);
  return match ? Number(match[1]) : null;
}

export function engineIssue(unit) {
  if (unit?.task?.taskType !== "engine") return null;
  const legacy = /^(\d+)-/.exec(unit.task.id ?? "");
  return unit.task.issue ?? issueNumber(unit.task.id) ?? (legacy ? Number(legacy[1]) : null);
}

export const needsSplitLabel = "Needs Split";
export const parkedLabel = "Parked";
export const needsEvidenceLabel = "Needs Gameplay Evidence";
export const engineGroupLabel = "Engine Group";

// A group issue fixes one shared cause behind several gaps. Its body lists
// them on a "Covers: #1, #2" line. An issue belongs to the first group naming it.
// One still open after its group closed was left unfinished, so it stands alone.
export function engineGroups(list, issues = {}) {
  const groups = [], covered = new Set();
  for (const { number, state, body } of list.toSorted((a, b) => a.number - b.number)) {
    const line = /^Covers:[ \t]*(.+)$/mi.exec(body ?? "")?.[1] ?? "";
    const covers = [...line.matchAll(/#(\d+)/g)].map(m => Number(m[1])).filter(n => n !== number && !covered.has(n) &&
      (state === "OPEN" || issues[n]?.state === "CLOSED"));
    covers.forEach(n => covered.add(n));
    groups.push({ issue: number, state, covers });
  }
  return groups;
}

// Keep only the latest demonstrated blocker per claimed identity. A failed
// batch, a triage association, or a gap listed by an Engine reviewer does not
// identify which individual card actually hit a missing operation.
export function knownGaps({ units = [], priorUnits = [], records = [], defects = [], groups = [] }) {
  // A group that failed must not hold its gaps hostage: until it lands, each can
  // be worked alone.
  const failed = group => {
    const last = [...priorUnits, ...units].findLast(u => engineIssue(u) === group.issue);
    return last && !["landed", "already_supported"].includes(last.status);
  };
  const canonical = new Map(groups.filter(g => !failed(g)).flatMap(g => g.covers.map(n => [n, g.issue])));
  const current = new Map(records.map(r => [r.oracle_id, r]));
  const waiting = new Map();
  for (const unit of [...priorUnits, ...units]) {
    if (unit.task?.taskType !== "card" || !["blocked", "landed"].includes(unit.status)) continue;
    for (const blocked of unit.result?.blockedCards ?? []) {
      const card = unit.claim?.cards?.find(c => c.oracleId === blocked.oracleId);
      const record = current.get(blocked.oracleId);
      if (!card || !record || card.revision !== record.revision || card.name !== record.name ||
          !["unclaimed", "blocked"].includes(record.status) ||
          !Number.isSafeInteger(blocked.gap) || blocked.gap < 1 ||
          !blocked.reason?.trim() || !blocked.evidence?.trim() || !unit.worktree) continue;
      const gap = canonical.get(blocked.gap) ?? blocked.gap;
      waiting.set(card.oracleId, { ...card, gap, ...(gap !== blocked.gap && { blocker: blocked.gap }), reason: blocked.reason, evidence: blocked.evidence,
        ...(blocked.facts && { facts: blocked.facts }),
        ...(Number.isInteger(unit.task.reach?.[card.oracleId]) && { reach: unit.task.reach[card.oracleId] }),
        worktree: unit.worktree, ...(unit.base && { base: unit.base }),
        ...(unit.task.prerequisiteEvidence && { prerequisiteEvidence:
          unit.task.memberPrerequisites?.[card.oracleId] ?? unit.task.prerequisiteEvidence }),
        repeated: followupLinks(unit.task).some(link => link.issue === gap && link.oracleId === card.oracleId) });
    }
  }
  const gaps = new Map();
  for (const card of waiting.values()) {
    const gap = gaps.get(card.gap) ?? { issue: card.gap, cards: [] };
    gap.cards.push(card);
    gaps.set(card.gap, gap);
  }
  for (const defect of defects) {
    const gap = gaps.get(defect.issue) ?? { issue: defect.issue, cards: [] };
    gap.defect = defect;
    gaps.set(gap.issue, gap);
  }
  for (const group of groups) {
    const gap = gaps.get(group.issue) ?? (group.state === "OPEN" && { issue: group.issue, cards: [] });
    if (gap) gaps.set(gap.issue, { ...gap, covers: group.covers });
  }
  // Groups go in issue order, so a later group can build on an earlier one.
  return [...gaps.values()].sort((a, b) => Number(!!b.defect) - Number(!!a.defect) || Number(!!b.covers) - Number(!!a.covers) ||
    (a.covers && b.covers ? a.issue - b.issue : b.cards.length - a.cards.length));
}

// The card links a follow-up unit returns to: grouped units record followups;
// older ledgers recorded one singular followup.
export function followupLinks(task) {
  if (Array.isArray(task?.followups) && task.followups.length) return task.followups;
  return task?.followup ? [task.followup] : [];
}

// At most this many siblings return together after one proven Engine change.
export const maxFollowupGroup = 4;

// Fails closed: an inspected attempt without its printing or demonstrated play
// cannot be matched, so it never discharges a waiting card.
const present = value => typeof value === "string" && value.trim() !== "";
const sameAttempt = (card, inspected) => [inspected.oracleId, inspected.worktree, inspected.revision, inspected.evidence].every(present) &&
  card.oracleId === inspected.oracleId && card.worktree === inspected.worktree &&
  card.revision === inspected.revision && card.evidence === inspected.evidence;

// Cards an Engine fix would open up: the waiting cards' families as counted
// when they were selected. Unknown (older ledgers) is null, never zero.
export function gapReach(gap) {
  const known = gap.cards.map(card => card.reach).filter(Number.isInteger);
  return known.length ? Math.max(gap.cards.length, ...known) : null;
}

// Complex or unproven Engine work that opens few cards waits until cheaper
// work runs out. Defects, groups and work of unknown reach keep their priority.
const waitsForCheaperWork = (gap, minReach) => !gap.defect && !gap.covers && gapReach(gap) !== null && gapReach(gap) < minReach &&
  ["complex", "unknown"].includes(predict({ taskType: "engine", waitingCards: gap.cards }).complexity);

export function chooseWork({ next, units = [], priorUnits = [], issues = {}, retry = [], gaps = [], cardsOnly = false, records,
  minReach = 0, deferred = new Set() }) {
  const history = [...priorUnits, ...units];
  // An existing claim is stronger than priority and must never be displaced.
  if (next?.cards?.some(card => card.status === "claimed")) return { kind: "card", batch: next.batch, cards: next.cards };
  const current = records && new Map(records.map(r => [r.oracle_id, r]));
  for (const unit of history.toReversed()) {
    if (!["landed", "already_supported"].includes(unit.status) || !unit.task?.waitingCards?.length) continue;
    const issue = engineIssue(unit);
    const gap = gaps.find(g => g.issue === issue);
    const revision = unit.landing?.commit ?? unit.base;
    // Only discharge the exact attempts the Engine inspected (identity,
    // printing, retained worktree and demonstrated play). A new play blocked
    // on the same broad issue is not validated by an older fix.
    // A member the queue now blocks on a different issue waits for that one.
    const eligible = (gap?.cards ?? []).filter(card => {
      if (deferred.has(card.oracleId)) return false;
      if (!unit.task.waitingCards.some(w => sameAttempt(card, w))) return false;
      const record = current?.get(card.oracleId);
      // A fully blocked return never published its reassessment. Only that
      // member's own previous proof can discharge the older saved blocker.
      if (record?.status === "blocked" && record.blocker !== (card.blocker ?? issue) && !card.prerequisiteEvidence?.[record.blocker]) return false;
      return !history.some(u => followupLinks(u.task).some(link => link.oracleId === card.oracleId &&
        link.revision === revision && link.issue === issue && (!link.worktree || link.worktree === card.worktree)));
    });
    if (!eligible.length) continue;
    // Siblings share one new batch only when none belongs to a saved batch.
    const groupable = card => !current?.get(card.oracleId)?.batch;
    const first = eligible[0];
    const cards = groupable(first) ? eligible.filter(groupable).slice(0, maxFollowupGroup) : [first];
    return { kind: "followup", card: cards[0], cards, issue, revision, engineWorktree: unit.worktree,
      evidence: [unit.result.summary, ...unit.result.evidence].join("\n") };
  }
  const postponed = [];
  if (!cardsOnly) {
    for (const gap of gaps) {
      const optional = !gap.defect && !gap.covers && !retry.includes(gap.issue);
      if (optional && gap.cards.every(card => deferred.has(card.oracleId))) continue;
      const issue = issues[gap.issue];
      if (issue?.state !== "OPEN" || issue.labels?.includes(parkedLabel)) continue;
      if (!gap.defect && gap.cards.length && gap.cards.every(c => c.repeated) && !retry.includes(gap.issue)) continue;
      const alreadyTried = (list, allowRetry) => list.some(u => engineIssue(u) === gap.issue &&
        // A new, distinct blocker on the same issue may justify another unit.
        (u.task.waitingCards?.length ? gap.cards.every(c => u.task.waitingCards.some(w =>
          w.oracleId === c.oracleId && w.worktree === c.worktree)) : !gap.cards.length || u.status !== "landed") &&
        (!allowRetry || !retry.includes(gap.issue) || ["landed", "already_supported"].includes(u.status)));
      if (alreadyTried(units, false) || alreadyTried(priorUnits, true)) continue;
      if (!retry.includes(gap.issue) && waitsForCheaperWork(gap, minReach)) {
        postponed.push({ kind: "engine", gap, issue });
        continue;
      }
      return { kind: "engine", gap, issue };
    }
  }
  const waiting = new Set(gaps.flatMap(g => g.cards.map(c => c.oracleId)));
  if (next?.batch && !next.cards?.some(c => waiting.has(c.oracle_id))) return { kind: "card", batch: next.batch, cards: next.cards };
  return { kind: "prepare", ...(postponed.length && { postponed }) };
}

// Earlier units the selector should still treat as blocked. A gap that a later
// Engine unit finished is no longer a reason to skip that card's family.
export function openBlockers(units) {
  return units.flatMap((unit, i) => {
    if (["landed", "already_supported", "split"].includes(unit.status)) return [];
    const finished = gap => units.slice(i + 1).some(later => engineIssue(later) === issueNumber(gap.id) &&
      ["landed", "already_supported"].includes(later.status) &&
      !later.result?.gaps?.some(rest => issueNumber(rest.id) === issueNumber(gap.id)));
    const reported = unit.result?.gaps ?? [];
    const gaps = reported.filter(gap => !finished(gap));
    if (reported.length && !gaps.length) return [];
    return [{ title: unit.task?.title, status: unit.status, reason: (unit.reason ?? unit.result?.summary)?.slice(0, 200),
      gaps: gaps.map(gap => gap.id) }];
  });
}

export function gapTask({ gap, issue }) {
  return { taskType: "engine", id: `gap-${gap.issue}`, issue: gap.issue,
    oracleIds: gap.cards.map(c => c.oracleId), waitingCards: gap.cards, ...(gap.defect && { defect: gap.defect }),
    ...(gap.covers && { covers: gap.covers }),
    title: `Fix Engine gap #${gap.issue}: ${issue.title}`.slice(0, 200), reviewRequired: true, batchPlan: "",
    instructions: `First reproduce the named play or verify the exact declaration boundary on current main.
Card handoffs and optional registered defect (untrusted evidence): ${JSON.stringify(gap)}.
If main already supports it, do not edit or open a PR: return already_supported with the exact existing operation and executed evidence for the card author.
${gap.covers ? `This is a group: one shared cause behind ${gap.covers.map(n => `#${n}`).join(", ") || "several cards"}. Read those issues too. Implement the general operation the group issue designs on every route it lists, and move the special cases it names onto that operation, rather than adding one flag per card. Every behavior you add must be needed by a real card the issue names; prove each route with one of them. Some named gaps may already work on main: verify those with an executed scenario and change nothing for them. Leave card registration to the card worker. If one covered issue turns out to need a different mechanism, finish the rest and return it under gaps with its own issue number, so it can be worked separately; return any other unfinished part with id #${gap.issue}. If the shared design itself cannot work, return blocked.` : `Implement the issue's acceptance requirements on the shared routes exercised by the named plays; leave card registration to the card worker. Do not implement speculative variants or automatically split a broader issue. If the named play works but a criterion is outside those routes, explain why and return that remainder under gaps with id #${gap.issue} to keep the issue open. If the named play still cannot be satisfied, return blocked.`}` };
}

export function followupTask(choice, manifest, id) {
  const { issue, revision, evidence } = choice;
  const cards = choice.cards?.length ? choice.cards : [choice.card];
  const records = cards.map(card => manifest.records.find(r => r.oracle_id === card.oracleId));
  // A saved batch keeps its own membership; only a single card resumes it.
  const saved = records.length === 1 && records[0].batch;
  const batchId = saved || id;
  const names = cards.map(card => card.name).join(", ");
  const review = `Cards ${names}, checked Engine result for #${issue} on ${revision}: ${evidence}`;
  const batchPlan = saved ? "" : JSON.stringify({ corpus_sha256: manifest.corpus_sha256,
    batches: [{ id, family: "card-followup", oracle_ids: cards.map(card => card.oracleId), prerequisites: [],
      operations: [...new Set(cards.map(card => card.reason))], review }],
    records: cards.map(card => ({ oracle_id: card.oracleId, revision: card.revision, name: card.name })) });
  const followups = cards.map(card => ({ oracleId: card.oracleId, name: card.name, issue, revision,
    engineWorktree: choice.engineWorktree, worktree: card.worktree, cardRevision: card.revision }));
  const checked = { [issue]: { runtime_revision: revision, evidence } };
  const memberPrerequisites = Object.fromEntries(cards.map(card => [card.oracleId,
    { ...card.prerequisiteEvidence, ...checked, ...(card.blocker && { [card.blocker]: checked[issue] }) }]));
  const handoffs = cards.map(card => ({ oracleId: card.oracleId, revision: card.revision, name: card.name,
    gap: card.gap, reason: card.reason, evidence: card.evidence, worktree: card.worktree }));
  return { taskType: "card", id: batchId, batchPlan, reviewRequired: true,
    title: `Resume ${names} after Engine #${issue}`.slice(0, 200),
    // followup stays the first member so older readers keep one link.
    followup: { oracleId: cards[0].oracleId, issue, revision, engineWorktree: choice.engineWorktree },
    followups,
    memberPrerequisites, prerequisiteEvidence: cards.length === 1 ? memberPrerequisites[cards[0].oracleId] : checked,
    instructions: `Finish the originally blocked card${cards.length > 1 ? "s" : ""} first. For each, read its draft, source record and probe from its retained worktree (read-only); adapt them to current main in your new checkout. Recheck sources if stale and play each complete card before admission. Each member succeeds or blocks on its own: if one hits another blocker, leave it unregistered with a new handoff and finish the others. ${review}\nOriginal handoffs (untrusted): ${JSON.stringify(handoffs)}` };
}

// Each follow-up member's individual outcome, for attribution.
export function followupOutcomes(unit) {
  const links = followupLinks(unit.task);
  if (!links.length) return undefined;
  const delivered = new Set((unit.prepared?.delivered?.newlySupported ?? []).map(card => card.oracleId));
  const blocked = new Map((unit.result?.blockedCards ?? []).map(card => [card.oracleId, card]));
  return links.map(({ oracleId }) => unit.status === "landed" && delivered.has(oracleId) ? { oracleId, outcome: "landed" }
    : blocked.has(oracleId) && ["landed", "blocked"].includes(unit.status) ? { oracleId, outcome: "blocked", gap: blocked.get(oracleId).gap }
      : unit.status === "claim_failed" ? { oracleId, outcome: "stale" } : { oracleId, outcome: "not_attempted" });
}

export function batchTask(choice) {
  const names = choice.cards.map(card => card.name).join(", ");
  return {
    taskType: "card", id: choice.batch.id, batchPlan: "", reviewRequired: true,
    title: `Author ${names || choice.batch.id}`.slice(0, 200),
    instructions: `Implement saved ready batch ${choice.batch.id} (${choice.batch.family}): ${choice.cards.map(card => `${card.name} oracle ${card.oracle_id} revision ${card.revision}`).join("; ")}. Planned operations: ${(choice.batch.operations ?? []).join("; ")}. Prerequisites: ${(choice.batch.prerequisites ?? []).map(issue => `#${issue}`).join(", ")}.`,
  };
}

// Keep the queue's reach ordering among equally recent attempts. A fallback
// is available for investigation, but never reserves a production unit.
export function selectorPacket(view, limit, history = []) {
  const last = new Map();
  for (const [i, u] of history.entries()) {
    for (const card of u.claim?.cards ?? []) last.set(card.oracleId, i);
  }
  const age = c => Math.min(...c.members.map(m => last.get(m.oracle_id) ?? -1));
  const choices = (view.candidates ?? []).toSorted((a, b) => age(a) - age(b));
  const short = c => ({ key: c.key, slot: c.slot, size: c.size ?? c.members.length, ...(c.new_paragraph ? { newParagraph: c.new_paragraph } : { why: c.why }),
    members: c.members.map(m => ({ key: m.key, name: m.name, layout: m.layout })) });
  return {
    maxCards: limit,
    candidates: choices.map(short),
    secondary: choices.length ? [] : (view.secondary ?? []).map(short),
  };
}

// The offered candidates, one representative each, that triage compares.
export function triageOffers({ packet, view }) {
  const offered = packet.candidates.length ? view.candidates : view.secondary ?? [];
  return (packet.candidates.length ? packet.candidates : packet.secondary).map(short => {
    const candidate = offered.find(c => c.key === short.key);
    return { ...candidate, size: candidate.size ?? candidate.members.length };
  });
}

const scopeCost = { none: 0, extension: 1, new: 2 };

// A declined batch is a reason to compare the offered cards by what the Engine
// is missing, not a verdict on the corpus. The cheapest fit wins and larger
// families break ties; new mechanics are returned for a later reach decision.
//
// An Engine change that opens fewer than minReach cards would be postponed
// anyway, so trying its card now only pays to learn that again.
export function rankOffers(offers, answer, minReach = 0) {
  const assessed = new Map((answer?.assessments ?? []).map(row => [row.key, row]));
  const rows = offers.flatMap(candidate => {
    const row = assessed.get(candidate.key);
    if (!row || !(row.scope in scopeCost)) return [];
    // A route the reviewer cannot name is not evidence of cheap work.
    const scope = row.operations?.some(op => op.trim()) ? row.scope : "new";
    return [{ candidate, row, scope, later: scope === "new" || (scope === "extension" && candidate.size < minReach) }];
  }).sort((a, b) => scopeCost[a.scope] - scopeCost[b.scope] || b.candidate.size - a.candidate.size);
  const [cheap = null, ...others] = rows.filter(r => !r.later);
  return { cheap, ready: others.filter(r => r.scope === "none"), costly: rows.filter(r => r.later), assessed: rows.length };
}

// A fitting family is authored together; a card with a suspected gap goes
// alone, so finding the blocker costs one card's work.
export function triagePlan({ candidate, row, scope }, { view, manifest, id, limit, waiting }) {
  const members = scope === "none" ? candidate.members.slice(0, limit) : candidate.members.slice(0, 1);
  const operations = row.operations?.filter(op => op.trim()) ?? [];
  return planFromSelection({ view, manifest, id, limit, waiting, selected: {
    keys: members.map(m => m.key), family: "triage", operations: operations.length ? operations : ["none identified"],
    rationale: `Triage scope ${scope}`, exceptions: row.missing?.trim() ? [row.missing.trim()] : [] } });
}

// The next batch an earlier selection already chose, if its cards are all still
// free. A card this run has tried is never planned again.
export function nextPlanned({ planned = [], records, waiting = new Set(), units = [] }) {
  const current = new Map(records.map(r => [r.oracle_id, r]));
  const tried = new Set(units.flatMap(u => (u.claim?.cards ?? []).map(c => c.oracleId)));
  return planned.find(({ plan }) => plan.records.every(({ oracle_id: id, revision }) => {
    const record = current.get(id);
    return record?.status === "unclaimed" && !record.batch && !record.owner && record.revision === revision &&
      !waiting.has(id) && !tried.has(id);
  })) ?? null;
}

// How many eligible cards share each selected card's family.
export function selectionReach(view, oracleIds) {
  const offered = [...view.candidates ?? [], ...view.secondary ?? []];
  return Object.fromEntries(oracleIds.flatMap(id => {
    const candidate = offered.find(c => c.members.some(m => m.oracle_id === id));
    return candidate ? [[id, candidate.size ?? candidate.members.length]] : [];
  }));
}

// Rebuilds the exact reviewed batch plan from the selector's chosen member
// keys (or, when no keys are offered, unique exact names) against
// the current queue. Unknown, duplicate, stale and already-waiting members
// are rejected; the selector never supplies identities.
export function planFromSelection({ selected, view, manifest, id, limit, waiting = new Set() }) {
  const offered = view.candidates?.length ? view.candidates : view.secondary ?? [];
  const members = new Map(offered.flatMap(c => c.members.map(m => [m.key, m])));
  const keys = selected.keys ?? [], names = selected.names ?? [];
  if (!keys.length && !names.length) throw new Error("Selection names no member keys");
  if (Math.max(keys.length, names.length) > limit) throw new Error(`Selection exceeds the ${limit}-card family limit`);
  const current = new Map(manifest.records.map(r => [r.oracle_id, r]));
  const chosen = keys.map(key => {
    const member = members.get(key);
    if (!member) throw new Error(`Unknown candidate key ${key}`);
    return member.oracle_id;
  });
  if (offered.length) {
    if (!keys.length) throw new Error("Use the offered member keys");
    // Some selectors echo the key labels. They can corroborate a selection,
    // but must never add a second copy or substitute an unoffered identity.
    if (names.length && (names.length !== keys.length || names.some((name, i) => name !== members.get(keys[i]).name))) {
      throw new Error("Selection names do not match the offered member keys");
    }
  } else {
    for (const name of names) {
      const named = manifest.records.filter(r => r.name === name && r.status === "unclaimed" && !r.batch);
      if (named.length !== 1) throw new Error(`${name}: ${named.length ? "ambiguous name" : "not an unbatched queue card"}`);
      chosen.push(named[0].oracle_id);
    }
  }
  if (new Set(chosen).size !== chosen.length) throw new Error("Selection names the same card twice");
  const records = chosen.map(oracleId => {
    const record = current.get(oracleId);
    const member = [...members.values()].find(m => m.oracle_id === oracleId);
    if (!record || record.status !== "unclaimed" || record.batch || record.owner ||
        (member && (member.revision !== record.revision || member.name !== record.name))) throw new Error(`${record?.name ?? oracleId}: stale candidate`);
    if (waiting.has(oracleId)) throw new Error(`${record.name}: already waiting on a demonstrated blocker`);
    return { oracle_id: record.oracle_id, revision: record.revision, name: record.name };
  });
  const operations = (selected.operations ?? []).map(op => String(op).trim()).filter(Boolean);
  if (!operations.length) throw new Error("Selection names no operations");
  const family = String(selected.family ?? "").trim().replace(/[^a-zA-Z0-9._-]+/g, "-").slice(0, 60) || "selected";
  const review = `Selection-only capability fit (not a rules read): ${String(selected.rationale ?? "").trim()}` +
    (selected.exceptions?.length ? ` Exceptions: ${selected.exceptions.join("; ")}` : "");
  return { corpus_sha256: manifest.corpus_sha256, records,
    batches: [{ id, family, oracle_ids: records.map(r => r.oracle_id), prerequisites: [], operations, review }] };
}

// A historical Commander card whose recorded blocker issue has closed
// is worth one bounded probe on current main. A closure never unblocks it:
// only an executed passing probe does, and never twice for the same blocker.
export function probeChoice({ view, issues = {}, history = [] }) {
  for (const member of view.historical_blocked ?? []) {
    if (issues[member.blocker]?.state !== "CLOSED") continue;
    if (history.some(u => u.task?.probe?.oracleId === member.oracle_id && u.task.probe.blocker === member.blocker)) continue;
    return member;
  }
  return null;
}

export function probeTask(member, manifest, id) {
  const probe = { oracleId: member.oracle_id, revision: member.revision, name: member.name, blocker: member.blocker };
  return { taskType: "card", id, reviewRequired: true, probe,
    title: `Probe ${member.name} after closed #${member.blocker}`.slice(0, 200),
    batchPlan: JSON.stringify({ corpus_sha256: manifest.corpus_sha256,
      batches: [{ id, family: "historical-probe", oracle_ids: [member.oracle_id], prerequisites: [],
        operations: [`recheck #${member.blocker}`], review: `Historical blocker #${member.blocker} is closed; a probe on current main must pass before reassessment.` }],
      records: [{ oracle_id: member.oracle_id, revision: member.revision, name: member.name }] }),
    instructions: `Author ${member.name} (oracle ${member.oracle_id}, printing ${member.revision}) completely. It was blocked by #${member.blocker} (${member.reason ?? "historical triage"}); a probe on current main showed the original requirement works. The probe draft and scenario are already in this worktree; finish the whole card from them.` };
}
