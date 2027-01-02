package core

import (
	"fmt"
	"slices"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
)

type Operation string

const (
	Prepare Operation = "prepare"
	Search  Operation = "search"
	Replay  Operation = "replay"
)

// QualifiedCapability is an independently provisioned, current declaration
// and exact canonical hash from the consuming qualification mechanism. This
// typed check compares against it; it cannot certify a record provided by the
// worker itself. Actual qualification provenance remains a separate gate.
type QualifiedCapability struct {
	Declaration api.Capability
	Hash        string
}

// CheckCapability rejects changed declarations, identities and unsupported
// requested operations before dispatch could be considered. The caller must
// obtain the expected record and both canonical hashes independently through
// the qualified normalized identity and configuration seams, never trust a
// worker-provided hash as a substitute for those computations.
func (r *CheckedRequest) CheckCapability(received api.Capability, receivedHash string, expected QualifiedCapability, operation Operation) error {
	if r == nil || r.ports == nil || !validDigest(expected.Hash) || receivedHash != expected.Hash ||
		!sameCapability(received, expected.Declaration) {
		return fmt.Errorf("unsupported: current qualification or capability mismatch")
	}
	features, err := capabilityFeatures(received)
	if err != nil {
		return err
	}
	required := []string{"inspected_binary", "comb", "bounded_cleanup"}
	switch operation {
	case Prepare:
		required = append(required, "prep")
	case Search:
		required = append(required, "search", "separate_contexts", "full_prefix")
	case Replay:
		required = append(required, "replay", "separate_contexts", "full_prefix", "trusted_observer")
	default:
		return fmt.Errorf("unsupported: unknown operation")
	}
	if operation != Prepare && (len(r.request.Comparison.Legal) != 0 || len(r.request.Comparison.Valid) != 0) {
		required = append(required, "current_exogenous")
	}
	if r.request.Comparison.Mode == api.Sequential {
		if received.Scope != "comb_seq" {
			return fmt.Errorf("unsupported: sequential scope")
		}
		required = append(required, "seq_sync_reset")
	}
	for _, feature := range required {
		if !features[feature] {
			return fmt.Errorf("unsupported: missing required capability %s", feature)
		}
	}
	if operation != Prepare && r.request.Budget.Depth > received.MaxDepth {
		return fmt.Errorf("unsupported: trace depth")
	}
	// Port widths alone are not enough: declarations also bind typed
	// parameters and the complete admitted observation inventory.
	for _, port := range r.request.Comparison.Ports {
		if port.Width > received.MaxWidth {
			return fmt.Errorf("unsupported: port width")
		}
	}
	contexts := []api.Context{r.request.Comparison.Reference}
	reviews := []api.Inspection{r.request.ReferenceReview}
	if operation != Prepare {
		contexts = append(contexts, r.request.Comparison.Candidate)
		reviews = append(reviews, r.request.CandidateReview)
	}
	for _, context := range contexts {
		for _, parameter := range context.Parameters {
			if parameter.Value.Width() > received.MaxWidth {
				return fmt.Errorf("unsupported: parameter width")
			}
		}
	}
	for _, review := range reviews {
		for _, signal := range review.Signals {
			if signal.Width > received.MaxWidth {
				return fmt.Errorf("unsupported: inventory width")
			}
		}
	}
	return nil
}

func sameCapability(a, b api.Capability) bool {
	return a.Protocol == b.Protocol && a.Semantic == b.Semantic && a.AdapterBuild == b.AdapterBuild &&
		a.HostProfile == b.HostProfile && a.Scope == b.Scope && a.PrepFormat == b.PrepFormat &&
		a.MaxDepth == b.MaxDepth && a.MaxWidth == b.MaxWidth && a.ConfigurationHash == b.ConfigurationHash &&
		a.QualificationHash == b.QualificationHash && slices.Equal(a.ToolBuilds, b.ToolBuilds) && slices.Equal(a.Features, b.Features)
}

func capabilityFeatures(c api.Capability) (map[string]bool, error) {
	if c.Protocol != api.WorkerProtocol || c.Semantic != api.ComparisonContract || c.PrepFormat != api.PreparationFormat ||
		!validDigest(c.AdapterBuild) || !validDigest(c.ConfigurationHash) || !validDigest(c.QualificationHash) || !validID(c.HostProfile) ||
		(c.Scope != "comb" && c.Scope != "comb_seq") || c.MaxDepth < 1 || c.MaxDepth > 256 || c.MaxWidth < 1 || c.MaxWidth > api.MaxWidth ||
		len(c.ToolBuilds) < 1 || len(c.ToolBuilds) > 8 || len(c.Features) < 1 || len(c.Features) > 12 {
		return nil, fmt.Errorf("unsupported: capability declaration")
	}
	tools := make(map[string]bool, len(c.ToolBuilds))
	for _, t := range c.ToolBuilds {
		switch t.Tool {
		case "yosys", "abc", "sby", "iverilog", "vvp", "eqy", "go", "runtime":
		default:
			return nil, fmt.Errorf("unsupported: unknown tool identity")
		}
		if tools[t.Tool] || !validDigest(t.BuildHash) {
			return nil, fmt.Errorf("unsupported: duplicate or unbound tool")
		}
		tools[t.Tool] = true
	}
	features := make(map[string]bool, len(c.Features))
	for _, feature := range c.Features {
		switch feature {
		case "prep", "search", "replay", "inspected_binary", "separate_contexts", "comb", "seq_sync_reset", "current_exogenous", "full_prefix", "trusted_observer", "bounded_cleanup":
		default:
			return nil, fmt.Errorf("unsupported: unknown capability feature")
		}
		if features[feature] {
			return nil, fmt.Errorf("unsupported: duplicate capability feature")
		}
		features[feature] = true
	}
	return features, nil
}
