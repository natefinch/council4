export function engineAcceptance(task, body) {
  const sections = body.split(/^#{1,6}\s+/m).slice(1);
  const acceptance = sections.filter(s => /^(?:done when|acceptance(?: criteria| scenarios| requirements)?)\s*$/i.test(s.split("\n")[0].trim()))
    .flatMap(s => s.split("\n").slice(1).join("\n").split(/\n(?=(?:[-*+]|\d+\.)[ \t]+)/))
    .map(s => s.trim()).filter(Boolean);
  const risks = [...new Set((task.waitingCards ?? []).flatMap(c => c.facts?.changes ?? []))].sort();
  return [
    { behavior: task.title },
    ...(task.waitingCards ?? []).map(card => ({ behavior: `${card.name}: ${card.reason}`,
      // A group can land without a part it hands back as its own gap.
      ...(task.covers && { allowOutOfScope: true }) })),
    ...(task.defect ? [{ behavior: `${task.defect.name}: ${task.defect.evidence}` }] : []),
    ...(acceptance.length ? acceptance : [body.trim()].filter(Boolean)).map(behavior => ({ behavior, allowOutOfScope: true })),
    ...risks.flatMap(risk => risk === "hidden_information" ?
      ["player observations", "public choice logs", "public events", "seat replay"]
        .map(surface => ({ behavior: `Preserve hidden information in ${surface} on affected routes.` })) :
      [{ behavior: `Verify affected ${risk} semantics.` }]),
  ].map((requirement, index) => ({ id: index + 1, ...requirement }));
}

const meaningful = text => typeof text === "string" && !!text.trim();

export function trackReview(acceptance, verdict, known, active, round) {
  if (!verdict || verdict.verdict === "blocked") return { error: "Reviewer returned no actionable verdict" };
  const { findings, findingRefs, findingKinds, resolvedFindings, coverage } = verdict;
  if (!Array.isArray(findings) || !findings.every(meaningful) ||
      !["approve", "changes_needed"].includes(verdict.verdict) ||
      (verdict.verdict === "approve") !== (findings.length === 0) ||
      !Array.isArray(findingRefs) || findingRefs.length !== findings.length ||
      !Array.isArray(findingKinds) || findingKinds.length !== findings.length ||
      findingKinds.some(kind => !["rules", "mechanical", "unknown"].includes(kind)) ||
      !Array.isArray(resolvedFindings) || !Array.isArray(coverage)) {
    return { error: "Review is missing structured findings, resolutions or acceptance evidence" };
  }
  for (const requirement of acceptance) {
    const rows = coverage.filter(row => row.requirement === requirement.id);
    if (!rows.length || rows.some(row => !meaningful(row.behavior) || !meaningful(row.evidence) ||
        !["verified", "failed", ...(requirement.allowOutOfScope ? ["out_of_scope"] : [])].includes(row.status))) {
      return { error: `Review did not establish acceptance coverage for requirement ${requirement.id}` };
    }
  }
  if (coverage.some(row => !acceptance.some(req => req.id === row.requirement)) ||
      (verdict.verdict === "approve" && coverage.some(row => row.status === "failed"))) {
    return { error: "Review contradicts the acceptance checklist" };
  }
  const existing = findingRefs.filter(id => id !== "");
  const resolved = resolvedFindings.map(row => row.id);
  if (new Set(existing).size !== existing.length || existing.some(id => !known.has(id)) ||
      new Set(resolved).size !== resolved.length ||
      resolvedFindings.some(row => !active.includes(row.id) || existing.includes(row.id) ||
        !["fixed", "non_blocking"].includes(row.status) || !meaningful(row.evidence)) ||
      active.some(id => !existing.includes(id) && !resolved.includes(id)) ||
      findingRefs.some((id, i) => (/^\s*\[unresolved\]/i.test(findings[i]) && !active.includes(id)) ||
        (/^\s*\[new\]/i.test(findings[i]) && id !== "") ||
        (id && !active.includes(id) && !/^\s*\[regression\]/i.test(findings[i])))) {
    return { error: "Review did not account for every prior finding or used an invalid finding reference" };
  }
  const ids = findingRefs.map((id, i) => id || `F${round + 1}.${i + 1}`);
  const newFindings = ids.filter((id, i) => !findingRefs[i]);
  // A new regression is not evidence that the repair cycle is converging.
  const progressed = resolvedFindings.some(row => row.status === "fixed") &&
    findings.every((f, i) => !findingRefs[i] && /^\s*\[new\]/i.test(f));
  return { ids, newFindings, fixed: resolvedFindings.filter(row => row.status === "fixed").map(row => row.id), progressed };
}

export function disputedFinding(implementation, review) {
  const dispute = implementation?.rulesDispute;
  const position = review?.rulesPosition;
  return review?.findingKinds?.[position?.findingIndex] === "rules" && dispute?.id && dispute.id === position?.id &&
    meaningful(dispute.source) && meaningful(dispute.interpretation) &&
    meaningful(position.source) && meaningful(position.interpretation) &&
    dispute.interpretation.trim() !== position.interpretation.trim() &&
    review.findingIds?.includes(dispute.id) ? dispute.id : null;
}
