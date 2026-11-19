package mastery

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

var (
	ErrInvalidConcept     = errors.New("invalid Concept definition")
	ErrInvalidState       = errors.New("invalid ConceptState")
	ErrInvalidObservation = errors.New("invalid EvidenceObservation")
)

func parseDateTime(value, field string) (time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return time.Time{}, fmt.Errorf("%s is required", field)
	}
	// The contract requires an ISO date-time with an explicit timezone.
	t, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s must be a valid ISO date-time: %w", field, err)
	}
	return t, nil
}

func validatePolicy(policy SufficiencyPolicy) error {
	if policy.Window < 1 {
		return errors.New("sufficiency window must be a positive integer")
	}
	if policy.MinSuccesses < 1 || policy.MinSuccesses > policy.Window {
		return errors.New("min_successes must be between 1 and window")
	}
	return nil
}

func validateConcept(concept Concept) error {
	if strings.TrimSpace(concept.ID) == "" {
		return fmt.Errorf("%w: concept id is required", ErrInvalidConcept)
	}
	if len(concept.Definition.Evidence) == 0 || len(concept.Definition.RequiredEvidence) == 0 {
		return fmt.Errorf("%w: at least one Evidence and required Evidence are required", ErrInvalidConcept)
	}
	seen := make(map[string]bool, len(concept.Definition.Evidence))
	for _, evidence := range concept.Definition.Evidence {
		if strings.TrimSpace(evidence.ID) == "" || seen[evidence.ID] {
			return fmt.Errorf("%w: Evidence IDs must be non-empty and unique", ErrInvalidConcept)
		}
		seen[evidence.ID] = true
		if err := validatePolicy(evidence.Sufficiency); err != nil {
			return fmt.Errorf("%w: Evidence %s: %v", ErrInvalidConcept, evidence.ID, err)
		}
	}
	seenRequired := make(map[string]bool, len(concept.Definition.RequiredEvidence))
	for _, required := range concept.Definition.RequiredEvidence {
		if !seen[required.EvidenceID] || seenRequired[required.EvidenceID] {
			return fmt.Errorf("%w: required Evidence %q is unknown or duplicated", ErrInvalidConcept, required.EvidenceID)
		}
		if required.RequiredLevel < 1 || required.RequiredLevel > MaxLevel || required.RequiredStabilityChecks < 0 {
			return fmt.Errorf("%w: invalid closure requirement for Evidence %s", ErrInvalidConcept, required.EvidenceID)
		}
		seenRequired[required.EvidenceID] = true
	}
	return nil
}

func chronological(items []EvidenceObservation) []EvidenceObservation {
	out := append([]EvidenceObservation(nil), items...)
	sort.SliceStable(out, func(i, j int) bool {
		a, _ := parseDateTime(out[i].CreatedAt, "created_at")
		b, _ := parseDateTime(out[j].CreatedAt, "created_at")
		return a.Before(b)
	})
	return out
}

// isEvidenceSufficient evaluates the latest N observations of every outcome.
// Failed observations occupy a slot and may evict an older success.
func isEvidenceSufficient(observations []EvidenceObservation, policy SufficiencyPolicy, level int) (bool, error) {
	if err := validatePolicy(policy); err != nil {
		return false, err
	}
	if level < 1 || level > MaxLevel {
		return false, errors.New("level must be from 1 through 5")
	}
	ordered := chronological(observations)
	if len(ordered) > policy.Window {
		ordered = ordered[len(ordered)-policy.Window:]
	}
	successes := 0
	for _, observation := range ordered {
		if observation.ObservedLevel >= level {
			successes++
		}
	}
	return successes >= policy.MinSuccesses, nil
}

// calculateEvidenceLevel applies cumulative sufficiency: every level 1..L
// must independently satisfy the configured rolling-window policy.
func calculateEvidenceLevel(observations []EvidenceObservation, policy SufficiencyPolicy) (int, error) {
	if err := validatePolicy(policy); err != nil {
		return 0, err
	}
	result := 0
	for candidate := 1; candidate <= MaxLevel; candidate++ {
		all := true
		for lower := 1; lower <= candidate; lower++ {
			ok, err := isEvidenceSufficient(observations, policy, lower)
			if err != nil {
				return 0, err
			}
			if !ok {
				all = false
				break
			}
		}
		if !all {
			break
		}
		result = candidate
	}
	return result, nil
}

// appendIndependentObservation appends only when variant_id is not already in
// the current window, then retains its latest windowSize independent entries.
func appendIndependentObservation(current []EvidenceObservation, next EvidenceObservation, windowSize int) ([]EvidenceObservation, error) {
	if windowSize < 1 {
		return nil, errors.New("windowSize must be a positive integer")
	}
	for _, item := range current {
		if item.VariantID == next.VariantID {
			return append([]EvidenceObservation(nil), current...), nil
		}
	}
	out := append(append([]EvidenceObservation(nil), current...), next)
	if len(out) > windowSize {
		out = out[len(out)-windowSize:]
	}
	return out, nil
}

// isEvidenceStable rebuilds the independent rolling window in chronological
// order. A repeated variant is ignored while it remains represented.
func isEvidenceStable(observations []EvidenceObservation, level, windowSize int) (bool, error) {
	if level < 0 || level > MaxLevel {
		return false, errors.New("level must be from 0 through 5")
	}
	if windowSize < 1 {
		return false, errors.New("windowSize must be a positive integer")
	}
	window := make([]EvidenceObservation, 0, windowSize)
	for _, observation := range chronological(observations) {
		duplicate := false
		for _, item := range window {
			if item.VariantID == observation.VariantID {
				duplicate = true
				break
			}
		}
		if duplicate {
			continue
		}
		window = append(window, observation)
		if len(window) > windowSize {
			window = window[1:]
		}
	}
	if len(window) != windowSize {
		return false, nil
	}
	for _, item := range window {
		if item.ObservedLevel < level {
			return false, nil
		}
	}
	return true, nil
}

func createEvidenceState(conceptID, evidenceID, now string) EvidenceState {
	return EvidenceState{ConceptID: conceptID, EvidenceID: evidenceID, Status: "unverified", Level: 0,
		Observations: []EvidenceObservation{}, ArchivedObservations: []EvidenceObservation{},
		StabilityObservations: []EvidenceObservation{}, UpdatedAt: now}
}

// CreateInitialConceptState creates one unverified EvidenceState for each
// Evidence in the definition. It does not create mechanic states.
func CreateInitialConceptState(concept Concept, now string) (ConceptState, error) {
	if err := validateConcept(concept); err != nil {
		return ConceptState{}, err
	}
	if _, err := parseDateTime(now, "now"); err != nil {
		return ConceptState{}, err
	}
	states := make([]EvidenceState, 0, len(concept.Definition.Evidence))
	for _, evidence := range concept.Definition.Evidence {
		states = append(states, createEvidenceState(concept.ID, evidence.ID, now))
	}
	return ConceptState{ConceptID: concept.ID, Level: 0, ClosureStatus: "open", EvidenceStates: states, UpdatedAt: now}, nil
}

func evidenceDefinition(concept Concept, evidenceID string) (EvidenceDefinition, bool) {
	for _, definition := range concept.Definition.Evidence {
		if definition.ID == evidenceID {
			return definition, true
		}
	}
	return EvidenceDefinition{}, false
}

func recalculateConceptLevel(concept Concept, states []EvidenceState) int {
	if len(concept.Definition.RequiredEvidence) == 0 {
		return 0
	}
	byID := make(map[string]EvidenceState, len(states))
	for _, state := range states {
		byID[state.EvidenceID] = state
	}
	level := MaxLevel
	for _, required := range concept.Definition.RequiredEvidence {
		state, ok := byID[required.EvidenceID]
		if !ok || state.Status != "verified" {
			return 0
		}
		if state.Level < level {
			level = state.Level
		}
	}
	return level
}

func validateObservation(concept Concept, observation EvidenceObservation) error {
	if strings.TrimSpace(observation.ID) == "" || strings.TrimSpace(observation.VariantID) == "" || strings.TrimSpace(observation.AttemptID) == "" {
		return fmt.Errorf("%w: observation, variant and attempt IDs are required", ErrInvalidObservation)
	}
	if observation.ConceptID != concept.ID {
		return fmt.Errorf("%w: observation belongs to another Concept", ErrInvalidObservation)
	}
	if _, ok := evidenceDefinition(concept, observation.EvidenceID); !ok {
		return fmt.Errorf("%w: unknown Evidence %q", ErrInvalidObservation, observation.EvidenceID)
	}
	if observation.TargetLevel < 1 || observation.TargetLevel > MaxLevel || observation.ObservedLevel < 0 || observation.ObservedLevel > MaxLevel {
		return fmt.Errorf("%w: levels are outside the allowed range", ErrInvalidObservation)
	}
	if observation.Success && observation.ObservedLevel != observation.TargetLevel {
		return fmt.Errorf("%w: successful observation must equal target_level", ErrInvalidObservation)
	}
	if !observation.Success && observation.ObservedLevel != 0 {
		return fmt.Errorf("%w: failed observation must have observed_level 0", ErrInvalidObservation)
	}
	if _, err := parseDateTime(observation.CreatedAt, "observation.created_at"); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidObservation, err)
	}
	return nil
}

// ApplyConceptEvidenceObservation applies one accepted, valid observation and
// recalculates the owning Concept. The input state is never mutated.
func ApplyConceptEvidenceObservation(concept Concept, state ConceptState, observation EvidenceObservation, stabilityWindowSize int) (ConceptState, error) {
	if err := validateConcept(concept); err != nil {
		return ConceptState{}, err
	}
	if state.ConceptID != concept.ID || observation.ConceptID != concept.ID {
		return ConceptState{}, fmt.Errorf("%w: Concept IDs do not match", ErrInvalidState)
	}
	if stabilityWindowSize < 1 {
		return ConceptState{}, errors.New("stabilityWindowSize must be a positive integer")
	}
	if err := validateObservation(concept, observation); err != nil {
		return ConceptState{}, err
	}
	definition, _ := evidenceDefinition(concept, observation.EvidenceID)
	states := append([]EvidenceState(nil), state.EvidenceStates...)
	index := -1
	for i := range states {
		if states[i].EvidenceID == observation.EvidenceID {
			index = i
			break
		}
	}
	if index < 0 {
		return ConceptState{}, fmt.Errorf("%w: state is missing Evidence %q", ErrInvalidState, observation.EvidenceID)
	}
	current := states[index]
	if current.Status == "archived" {
		return ConceptState{}, fmt.Errorf("%w: archived Evidence cannot accept observations", ErrInvalidState)
	}
	observations := chronological(append(append([]EvidenceObservation(nil), current.Observations...), observation))
	stability, err := appendIndependentObservation(current.StabilityObservations, observation, stabilityWindowSize)
	if err != nil {
		return ConceptState{}, err
	}
	level, err := calculateEvidenceLevel(observations, definition.Sufficiency)
	if err != nil {
		return ConceptState{}, err
	}
	verified := current.Status == "verified"
	if !verified {
		verified, err = isEvidenceSufficient(observations, definition.Sufficiency, 1)
		if err != nil {
			return ConceptState{}, err
		}
	}
	current.Status = "unverified"
	if verified {
		current.Status = "verified"
	}
	current.Level = level
	current.Observations = observations
	current.StabilityObservations = stability
	current.UpdatedAt = observation.CreatedAt
	states[index] = current
	result := state
	result.EvidenceStates = states
	result.Level = recalculateConceptLevel(concept, states)
	result.UpdatedAt = observation.CreatedAt
	return result, nil
}

// ReopenConceptEvidence archives active observations and resets both rolling
// windows. Archived observations remain audit-only and never affect mastery.
func ReopenConceptEvidence(concept Concept, state ConceptState, evidenceID, now string) (ConceptState, error) {
	if err := validateConcept(concept); err != nil {
		return ConceptState{}, err
	}
	if _, err := parseDateTime(now, "now"); err != nil {
		return ConceptState{}, err
	}
	if state.ConceptID != concept.ID {
		return ConceptState{}, fmt.Errorf("%w: state belongs to another Concept", ErrInvalidState)
	}
	if _, ok := evidenceDefinition(concept, evidenceID); !ok {
		return ConceptState{}, fmt.Errorf("%w: unknown Evidence %q", ErrInvalidState, evidenceID)
	}
	states := append([]EvidenceState(nil), state.EvidenceStates...)
	index := -1
	for i := range states {
		if states[i].EvidenceID == evidenceID {
			index = i
			break
		}
	}
	if index < 0 {
		return ConceptState{}, fmt.Errorf("%w: state is missing Evidence %q", ErrInvalidState, evidenceID)
	}
	current := states[index]
	current.Status = "unverified"
	current.Level = 0
	current.ArchivedObservations = append(append([]EvidenceObservation(nil), current.ArchivedObservations...), current.Observations...)
	current.Observations = []EvidenceObservation{}
	current.StabilityObservations = []EvidenceObservation{}
	current.UpdatedAt = now
	states[index] = current
	result := state
	result.EvidenceStates = states
	result.Level = recalculateConceptLevel(concept, states)
	result.ClosureStatus = "reopened"
	result.UpdatedAt = now
	return result, nil
}
