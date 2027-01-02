package core

import (
	"fmt"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
)

// The retained review inventory is a declaration, not a parsed HDL module.
// Check its internal consistency and exact independently supplied context,
// but leave actual source/driver/alias/dependency corroboration to the
// consuming qualified source and elaboration mechanisms.
func validateInspection(review api.Inspection, context string, mode api.Mode, schedule *api.ResetSchedule, ports []api.Port, reference bool) error {
	if review.Profile != api.InspectionProfile || !validID(review.Inspector) || review.ContextHash != context || review.Mode != mode || len(review.Signals) > 128 {
		return fmt.Errorf("review identity/profile/inventory")
	}
	switch review.Rights {
	case "original", "authorized_redistributable", "authorized_local":
	default:
		return fmt.Errorf("unknown source rights")
	}
	inputs, outputs := map[string]api.PackedRange{}, map[string]api.PackedRange{}
	clock := ""
	for _, p := range ports {
		name, portRange := sidePort(p, reference)
		if p.Direction == api.Input {
			inputs[name] = portRange
		} else {
			outputs[name] = portRange
		}
		if schedule != nil && p.Name == schedule.Clock {
			clock = name
		}
	}
	signals := make(map[string]api.Signal, len(review.Signals))
	for _, s := range review.Signals {
		if !validHierarchy(s.Path) || !validID(s.Driver) || s.Width < 1 || s.Width != s.Range.Width() || len(s.Deps) > 128 || inputs[s.Path].Width() != 0 {
			return fmt.Errorf("invalid inventory signal")
		}
		if _, exists := signals[s.Path]; exists {
			return fmt.Errorf("duplicate inventory path/driver")
		}
		if out, exists := outputs[s.Path]; exists && out != s.Range {
			return fmt.Errorf("output alias range mismatch")
		}
		switch s.Role {
		case api.StateSignal:
			if mode != api.Sequential || s.Reset.Width() != s.Width {
				return fmt.Errorf("state inventory lacks prescribed literal reset")
			}
		case api.CombSignal:
			if s.Reset.Width() != 0 {
				return fmt.Errorf("comb signal with reset literal")
			}
		default:
			return fmt.Errorf("unsupported inventory role")
		}
		signals[s.Path] = s
	}
	for _, s := range signals {
		seen := make(map[string]bool, len(s.Deps))
		for _, dep := range s.Deps {
			_, input := inputs[dep]
			_, inventory := signals[dep]
			if !validHierarchy(dep) || seen[dep] || dep == clock || !input && !inventory {
				return fmt.Errorf("missing, duplicate or unsupported dependency")
			}
			seen[dep] = true
		}
	}
	// Clocked state is an old-state boundary, not a combinational edge.
	// Thus q -> comb -> q can describe next-state logic, while comb -> comb
	// feedback (including through another inventoried combinational signal)
	// is refused regardless of any binary output seen in a simulation.
	const (
		visiting = 1
		done     = 2
	)
	state := make(map[string]uint8, len(signals))
	var visit func(string) bool
	visit = func(path string) bool {
		s, exists := signals[path]
		if !exists || s.Role == api.StateSignal {
			return true
		}
		switch state[path] {
		case visiting:
			return false
		case done:
			return true
		}
		state[path] = visiting
		for _, dep := range s.Deps {
			if !visit(dep) {
				return false
			}
		}
		state[path] = done
		return true
	}
	for path := range signals {
		if !visit(path) {
			return fmt.Errorf("combinational dependency cycle")
		}
	}
	return nil
}

func sidePort(p api.Port, reference bool) (string, api.PackedRange) {
	if reference {
		return p.ReferenceName, p.ReferenceRange
	}
	return p.CandidateName, p.CandidateRange
}
