package compat

import (
	"sort"
)

// Validate runs the deterministic, collect-all compatibility validation on the
// given input.
//
// It returns a report describing every issue found (never partial), plus an
// *IncompatibleError when the report is invalid. When the report is valid the
// error is nil.
//
// Validate is pure and side-effect free: it writes no state, executes no
// external commands, and does not mutate the supplied input or any global
// system state. It never inspects compositor or environment names.
//
// Validation stages (collect-all, deterministic):
//
//  1. Normalize   — sort/de-duplicate tokens and slot maps per component.
//  2. Duplicates  — reject a component selected more than once.
//  3. Sanity      — require non-empty names and reject unknown declared tokens.
//  4. Self-meta   — reject a component that both provides and conflicts on the
//     same token (declaration inconsistency; not a runtime self-conflict).
//  5. Requirements— each required token must be provided by the effective set
//     (self-provision allowed; planned tokens and rpm_payload are irrelevant
//     to satisfaction).
//  6. Conflicts   — for each ordered pair of distinct components, incompatible
//     if either declares a conflict token the other provides (single-sided
//     declaration, derived symmetric detection, one issue per pair).
//  7. Slots       — name-exclusive slot collisions across distinct components.
//
// Issue ordering is stable (see sortIssuesForStableOutput).
func Validate(in Input) (*CompatibilityReport, *IncompatibleError) {
	selected, installed := normalize(in)
	effective := append(append([]normalizedComponent(nil), selected...), installed...)

	var issues []CompatibilityIssue

	issues = append(issues, stageDuplicates(selected)...)
	issues = append(issues, stageSanity(effective)...)
	issues = append(issues, stageSelfMeta(effective)...)
	issues = append(issues, stageRequirements(effective)...)
	issues = append(issues, stageConflicts(effective)...)
	issues = append(issues, stageSlots(effective)...)

	issues = sortIssuesForStableOutput(issues)

	report := &CompatibilityReport{
		Valid:  len(issues) == 0,
		Issues: issues,
	}

	var incompatibleErr *IncompatibleError
	if !report.Valid {
		incompatibleErr = &IncompatibleError{Report: report}
	}
	return report, incompatibleErr
}

// stageDuplicates reports any component selected more than once.
func stageDuplicates(selected []normalizedComponent) []CompatibilityIssue {
	counts := make(map[string]int)
	for _, c := range selected {
		counts[c.Name]++
	}
	var issues []CompatibilityIssue
	for _, c := range selected {
		if counts[c.Name] > 1 {
			issues = append(issues, CompatibilityIssue{
				Code:      CodeDuplicateSelection,
				Severity:  SeverityError,
				Component: c.Name,
				Message:   "component selected more than once",
			})
			counts[c.Name] = 0 // emit once per name
		}
	}
	return issues
}

// stageSanity reports components with empty names and unknown declared tokens.
func stageSanity(effective []normalizedComponent) []CompatibilityIssue {
	var issues []CompatibilityIssue
	for _, c := range effective {
		if c.Name == "" {
			issues = append(issues, CompatibilityIssue{
				Code:     CodeUnknownToken, // reuse: generic malformed component
				Severity: SeverityError,
				Message:  "component has an empty name",
			})
			continue
		}
		allTokens := append([]string(nil), c.provides...)
		allTokens = append(allTokens, c.requires...)
		allTokens = append(allTokens, c.conflicts...)
		for _, t := range allTokens {
			if !KnownToken(t) {
				issues = append(issues, CompatibilityIssue{
					Code:      CodeUnknownToken,
					Severity:  SeverityError,
					Component: c.Name,
					Token:     t,
					Message:   "declares token not present in the central registry",
				})
			}
		}
	}
	return issues
}

// stageSelfMeta reports a component that both provides and conflicts on the
// same token. This is a declaration-level inconsistency only; it never produces
// a runtime self-conflict (see stageConflicts).
func stageSelfMeta(effective []normalizedComponent) []CompatibilityIssue {
	var issues []CompatibilityIssue
	for _, c := range effective {
		for _, t := range c.provides {
			if contains(c.conflicts, t) {
				issues = append(issues, CompatibilityIssue{
					Code:      CodeSelfConflict,
					Severity:  SeverityError,
					Component: c.Name,
					Token:     t,
					Message:   "component both provides and conflicts on the same token",
				})
			}
		}
	}
	return issues
}

// stageRequirements checks that every required token is provided by at least
// one component in the effective set. Self-provision is allowed: a component's
// own provides may satisfy its own requires.
func stageRequirements(effective []normalizedComponent) []CompatibilityIssue {
	provided := make(map[string]bool)
	for _, c := range effective {
		for _, t := range c.provides {
			provided[t] = true
		}
	}
	var issues []CompatibilityIssue
	for _, c := range effective {
		for _, t := range c.requires {
			if !provided[t] {
				issues = append(issues, CompatibilityIssue{
					Code:      CodeUnsatisfiedRequirement,
					Severity:  SeverityError,
					Component: c.Name,
					Token:     t,
					Message:   "required token is not provided by any component in the effective set",
				})
			}
		}
	}
	return issues
}

// stageConflicts derives incompatible pairs. Conflicts are single-sided in the
// manifest: if component A declares it conflicts with token T, then any OTHER
// component that provides T forms an incompatible pair {A, B}, detected
// symmetrically without requiring B to declare the reverse. Each pair yields
// exactly one issue, and a component's own provides never conflicts with its
// own conflicts declaration.
func stageConflicts(effective []normalizedComponent) []CompatibilityIssue {
	var issues []CompatibilityIssue

	providesByToken := make(map[string][]normalizedComponent)
	for _, c := range effective {
		for _, t := range c.provides {
			providesByToken[t] = append(providesByToken[t], c)
		}
	}

	for _, a := range effective {
		for _, t := range a.conflicts {
			for _, b := range providesByToken[t] {
				if a.Name == b.Name {
					continue // distinct components only; no self-conflict
				}
				issues = append(issues, CompatibilityIssue{
					Code:      CodeConflict,
					Severity:  SeverityError,
					Component: a.Name,
					Other:     b.Name,
					Token:     t,
					Message:   "components are incompatible via a declared conflict",
				})
			}
		}
	}
	return issues
}

// stageSlots detects name-exclusive slot collisions: two distinct components
// occupying the same slot name are incompatible regardless of slot value.
func stageSlots(effective []normalizedComponent) []CompatibilityIssue {
	occupy := make(map[string][]normalizedComponent)
	for _, c := range effective {
		for k := range c.Slots {
			occupy[k] = append(occupy[k], c)
		}
	}

	var issues []CompatibilityIssue
	for slot, holders := range occupy {
		if len(holders) < 2 {
			continue
		}
		// Report one issue per <slot, holder> pair so the collision is fully
		// described without duplication, and consistently for 2+ holders.
		for i := 0; i < len(holders); i++ {
			for j := i + 1; j < len(holders); j++ {
				issues = append(issues, CompatibilityIssue{
					Code:      CodeSlotCollision,
					Severity:  SeverityError,
					Component: holders[i].Name,
					Other:     holders[j].Name,
					Slot:      slot,
					SlotValue: holders[i].Slots[slot],
					Message:   "two components occupy the same exclusive slot",
				})
			}
		}
	}
	return issues
}

// sortIssuesForStableOutput orders issues deterministically so that identical
// inputs always produce identical output, independent of map iteration order.
func sortIssuesForStableOutput(issues []CompatibilityIssue) []CompatibilityIssue {
	out := make([]CompatibilityIssue, len(issues))
	copy(out, issues)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		if a.Component != b.Component {
			return a.Component < b.Component
		}
		if a.Other != b.Other {
			return a.Other < b.Other
		}
		if a.Token != b.Token {
			return a.Token < b.Token
		}
		if a.Slot != b.Slot {
			return a.Slot < b.Slot
		}
		if a.SlotValue != b.SlotValue {
			return a.SlotValue < b.SlotValue
		}
		return a.Message < b.Message
	})
	return out
}

func contains(hay []string, needle string) bool {
	for _, s := range hay {
		if s == needle {
			return true
		}
	}
	return false
}
