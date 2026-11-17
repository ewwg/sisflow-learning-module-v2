import type { ContentBundle, ValidatorIssue } from "@sisflow/contract";

const issue = (
  code: ValidatorIssue["code"],
  path: string,
  message: string,
): ValidatorIssue => ({ code, path, message });

/**
 * Validates cross-entity content relationships after individual Zod schemas
 * have parsed the bundle. This module is pure: it does not load content,
 * mutate entities, or depend on storage, HTTP, or UI code.
 */
export function validateContentBundle(bundle: ContentBundle): ValidatorIssue[] {
  const issues: ValidatorIssue[] = [];
  const concepts = new Map<string, ContentBundle["concepts"][number]>();
  const mechanics = new Map<string, ContentBundle["mechanics"][number]>();
  const capabilityByPair = new Map<string, ContentBundle["capabilities"][number]>();
  const variantIds = new Set<string>();
  const conceptIds = new Set<string>();
  const mechanicIds = new Set<string>();
  const evidenceOwners = new Map<string, string>();
  const pairKey = (mechanicId: string, evidenceId: string) => `${mechanicId}\u0000${evidenceId}`;

  bundle.concepts.forEach((concept, index) => {
    if (concepts.has(concept.id)) {
      issues.push(issue("ERROR_INVALID_REFERENCE", `concepts[${index}].id`, `duplicate concept id: ${concept.id}`));
    } else {
      concepts.set(concept.id, concept);
      conceptIds.add(concept.id);
    }
    concept.definition.evidence.forEach((evidence, evidenceIndex) => {
      const owner = evidenceOwners.get(evidence.id);
      if (owner) {
        issues.push(issue("ERROR_INVALID_REFERENCE", `concepts[${index}].definition.evidence[${evidenceIndex}].id`, `evidence id ${evidence.id} is ambiguous; already owned by concept ${owner}`));
      } else {
        evidenceOwners.set(evidence.id, concept.id);
      }
    });
  });

  bundle.mechanics.forEach((mechanic, index) => {
    if (mechanics.has(mechanic.id)) {
      issues.push(issue("ERROR_INVALID_REFERENCE", `mechanics[${index}].id`, `duplicate mechanic id: ${mechanic.id}`));
    } else {
      mechanics.set(mechanic.id, mechanic);
      mechanicIds.add(mechanic.id);
    }
  });

  bundle.capabilities.forEach((capability, index) => {
    const key = pairKey(capability.mechanic_id, capability.evidence_id);
    if (capabilityByPair.has(key)) {
      issues.push(issue("ERROR_INVALID_REFERENCE", `capabilities[${index}]`, `duplicate capability for mechanic ${capability.mechanic_id} and evidence ${capability.evidence_id}`));
    } else {
      capabilityByPair.set(key, capability);
    }
    if (!mechanicIds.has(capability.mechanic_id)) {
      issues.push(issue("ERROR_INVALID_REFERENCE", `capabilities[${index}].mechanic_id`, `unknown mechanic: ${capability.mechanic_id}`));
    }
    if (!evidenceOwners.has(capability.evidence_id)) {
      issues.push(issue("ERROR_INVALID_REFERENCE", `capabilities[${index}].evidence_id`, `unknown evidence: ${capability.evidence_id}`));
    }
  });

  // Validate references inside each Concept and remember all prerequisite edges.
  const prerequisiteGraph = new Map<string, readonly string[]>();
  bundle.concepts.forEach((concept, index) => {
    const base = `concepts[${index}]`;
    prerequisiteGraph.set(concept.id, concept.definition.prerequisites);

    concept.definition.suitable_mechanics.forEach((mechanicId, mechanicIndex) => {
      if (!mechanicIds.has(mechanicId)) {
        issues.push(issue("ERROR_INVALID_REFERENCE", `${base}.definition.suitable_mechanics[${mechanicIndex}]`, `unknown mechanic: ${mechanicId}`));
      }
    });

    concept.definition.required_mechanics.forEach((mechanicId, mechanicIndex) => {
      if (!mechanicIds.has(mechanicId) || !concept.definition.suitable_mechanics.includes(mechanicId)) {
        issues.push(issue("ERROR_REQUIRED_MECHANIC_UNSUPPORTED", `${base}.definition.required_mechanics[${mechanicIndex}]`, `required mechanic ${mechanicId} must exist and be suitable for this concept`));
      }
    });

    concept.definition.mechanic_coverage.forEach((requirement, requirementIndex) => {
      if (!mechanicIds.has(requirement.mechanic_id)) {
        issues.push(issue("ERROR_INVALID_REFERENCE", `${base}.definition.mechanic_coverage[${requirementIndex}].mechanic_id`, `unknown mechanic: ${requirement.mechanic_id}`));
      } else if (!concept.definition.suitable_mechanics.includes(requirement.mechanic_id)) {
        issues.push(issue("ERROR_REQUIRED_MECHANIC_UNSUPPORTED", `${base}.definition.mechanic_coverage[${requirementIndex}].mechanic_id`, `coverage mechanic ${requirement.mechanic_id} is not suitable for this concept`));
      }
    });

    concept.definition.prerequisites.forEach((prerequisiteId, prerequisiteIndex) => {
      if (!conceptIds.has(prerequisiteId)) {
        issues.push(issue("ERROR_INVALID_REFERENCE", `${base}.definition.prerequisites[${prerequisiteIndex}]`, `unknown prerequisite concept: ${prerequisiteId}`));
      }
    });
  });

  // Detect directed prerequisite cycles (including self-reference).
  const visiting = new Set<string>();
  const visited = new Set<string>();
  const cycleNodes = new Set<string>();
  const visit = (conceptId: string, stack: string[]): void => {
    if (visiting.has(conceptId)) {
      const cycleStart = stack.indexOf(conceptId);
      for (const node of stack.slice(Math.max(0, cycleStart))) cycleNodes.add(node);
      cycleNodes.add(conceptId);
      return;
    }
    if (visited.has(conceptId)) return;
    visiting.add(conceptId);
    const nextStack = [...stack, conceptId];
    for (const prerequisiteId of prerequisiteGraph.get(conceptId) ?? []) {
      if (prerequisiteGraph.has(prerequisiteId)) visit(prerequisiteId, nextStack);
    }
    visiting.delete(conceptId);
    visited.add(conceptId);
  };
  for (const conceptId of prerequisiteGraph.keys()) visit(conceptId, []);
  for (const conceptId of [...cycleNodes].sort()) {
    issues.push(issue("ERROR_PREREQUISITE_CYCLE", `concepts.${conceptId}.definition.prerequisites`, `prerequisite cycle includes concept ${conceptId}`));
  }

  // Every required Evidence must have at least one published Variant.
  // Draft and archived variants do not make a concept trainable.
  bundle.concepts.forEach((concept, conceptIndex) => {
    concept.definition.required_evidence.forEach((required, requiredIndex) => {
      const published = bundle.variants.some((variant) =>
        variant.status === "published" &&
        variant.concept_id === concept.id &&
        variant.target_evidence === required.evidence_id &&
        variant.target_level >= required.required_level,
      );
      if (!published) {
        issues.push(issue(
          "ERROR_CONTENT_MISSING",
          `concepts[${conceptIndex}].definition.required_evidence[${requiredIndex}]`,
          `no published Variant for required evidence ${required.evidence_id} in concept ${concept.id} at required level ${required.required_level} or higher`,
        ));
      }
    });

    concept.definition.required_mechanics.forEach((mechanicId, requiredIndex) => {
      const published = bundle.variants.some((variant) =>
        variant.status === "published" && variant.concept_id === concept.id && variant.mechanic_id === mechanicId,
      );
      if (!published) {
        issues.push(issue(
          "ERROR_CONTENT_MISSING",
          `concepts[${conceptIndex}].definition.required_mechanics[${requiredIndex}]`,
          `no published Variant for required mechanic ${mechanicId} in concept ${concept.id}`,
        ));
      }
    });
  });

  bundle.variants.forEach((variant, index) => {
    const base = `variants[${index}]`;
    if (variantIds.has(variant.id)) {
      issues.push(issue("ERROR_INVALID_REFERENCE", `${base}.id`, `duplicate variant id: ${variant.id}`));
    }
    variantIds.add(variant.id);

    const concept = concepts.get(variant.concept_id);
    if (!concept) {
      issues.push(issue("ERROR_INVALID_REFERENCE", `${base}.concept_id`, `unknown concept: ${variant.concept_id}`));
      return;
    }

    const evidence = concept.definition.evidence.find((item) => item.id === variant.target_evidence);
    if (!evidence) {
      issues.push(issue("ERROR_INVALID_REFERENCE", `${base}.target_evidence`, `evidence ${variant.target_evidence} does not belong to concept ${variant.concept_id}`));
      return;
    }
    if (!evidence.levels.some((level) => level.level === variant.target_level)) {
      issues.push(issue("ERROR_INVALID_TARGET_LEVEL", `${base}.target_level`, `target level ${variant.target_level} is not defined by evidence ${variant.target_evidence}`));
    }
    if (!mechanics.has(variant.mechanic_id)) {
      issues.push(issue("ERROR_INVALID_REFERENCE", `${base}.mechanic_id`, `unknown mechanic: ${variant.mechanic_id}`));
    } else if (!concept.definition.suitable_mechanics.includes(variant.mechanic_id)) {
      issues.push(issue("ERROR_REQUIRED_MECHANIC_UNSUPPORTED", `${base}.mechanic_id`, `mechanic ${variant.mechanic_id} is not suitable for concept ${variant.concept_id}`));
    }

    if (variant.status === "published") {
      const capability = capabilityByPair.get(pairKey(variant.mechanic_id, variant.target_evidence));
      if (!capability || capability.max_level < variant.target_level) {
        issues.push(issue(
          "ERROR_CAPABILITY_MISSING",
          `${base}.mechanic_id`,
          !capability
            ? `mechanic ${variant.mechanic_id} has no capability for evidence ${variant.target_evidence}`
            : `mechanic ${variant.mechanic_id} supports evidence ${variant.target_evidence} only through level ${capability.max_level}, below target ${variant.target_level}`,
        ));
      }
    }
  });

  return issues;
}

export function isContentBundleValid(bundle: ContentBundle): boolean {
  return validateContentBundle(bundle).length === 0;
}
