export const MIN_LEVEL = 0 as const;
export const MAX_LEVEL = 5 as const;

export const PROGRESSION_MODES = ["REINFORCE", "ADVANCE", "CHALLENGE"] as const;
export const EVIDENCE_STATUSES = ["unverified", "verified", "archived"] as const;
export const CLOSURE_STATUSES = ["open", "closed", "reopened"] as const;
export const COVERAGE_STATUSES = ["UNCOVERED", "DEVELOPING", "COVERED"] as const;
export const OBSERVATION_RESULTS = ["success", "failure"] as const;

export const MECHANIC_OPERATIONS = [
  "recognize",
  "recall",
  "localize",
  "procedure",
  "categorize",
  "react",
  "assemble",
  "discriminate",
  "imitate",
  "transform",
  "simulate",
] as const;

export const VALIDATOR_ERROR_CODES = [
  "ERROR_CAPABILITY_MISSING",
  "ERROR_CONTENT_MISSING",
  "ERROR_INVALID_REFERENCE",
  "ERROR_INVALID_TARGET_LEVEL",
  "ERROR_PREREQUISITE_CYCLE",
  "ERROR_REQUIRED_MECHANIC_UNSUPPORTED",
] as const;

export const DEFAULT_STABILITY_WINDOW = 3;
