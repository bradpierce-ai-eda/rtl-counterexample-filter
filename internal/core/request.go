package core

import (
	"fmt"
	"slices"
	"strings"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
)

// RequestIdentity is the independent normalized binding supplied by the
// consuming identity seam. No hash is inferred from a worker declaration.
// This lower check does not implement or qualify that identity seam.
type RequestIdentity struct {
	RunID, RequestID, CandidateID            string
	AttemptID, ComparisonHash                string
	ReferenceHash, CandidateHash             string
	ReferenceReviewHash, CandidateReviewHash string
}

// CheckedRequest owns a structurally consistent domain request. It is not a
// declaration of observed source trust, native eligibility or dispatch rights.
type CheckedRequest struct {
	request  api.Request
	identity RequestIdentity
	ports    map[string]api.Port
}

// OwnedRequest returns detached domain data for a consumer. A checked
// request does not grant source custody, replay or dispatch authorization.
func (r *CheckedRequest) OwnedRequest() api.Request { return ownRequest(r.request) }

// CheckRequest checks typed values after conversion. The caller must not
// mutate these values while checking; retained slices are owned copies.
// Actual source bytes, staged closure, independent reviewed identities and the
// trusted operator's explicit authority still require receiving-side checks.
func CheckRequest(req api.Request, expected RequestIdentity) (*CheckedRequest, error) {
	if !validID(req.RunID) || !validID(req.RequestID) || !validID(req.CandidateID) ||
		req.RunID != expected.RunID || req.RequestID != expected.RequestID || req.CandidateID != expected.CandidateID {
		return nil, fmt.Errorf("unsupported: request identity")
	}
	for _, digest := range []string{expected.AttemptID, expected.ComparisonHash, expected.ReferenceHash, expected.CandidateHash,
		expected.ReferenceReviewHash, expected.CandidateReviewHash} {
		if !validDigest(digest) {
			return nil, fmt.Errorf("unsupported: missing independent identity")
		}
	}
	if req.Budget.DeadlineMS < 1 || req.Budget.DeadlineMS > 30000 || req.Budget.Depth < 1 || req.Budget.Depth > 256 || req.Budget.Seed > 4294967295 {
		return nil, fmt.Errorf("unsupported: budget")
	}
	cmp := req.Comparison
	if cmp.Contract != api.ComparisonContract || (cmp.Authority != api.ExactReference && cmp.Authority != api.ReferenceOnly) ||
		cmp.Trust != "inspected_authorized" || cmp.Latency != 0 {
		return nil, fmt.Errorf("unsupported: comparison contract")
	}
	if err := validateContext(cmp.Reference); err != nil {
		return nil, fmt.Errorf("unsupported: reference context: %w", err)
	}
	if err := validateContext(cmp.Candidate); err != nil {
		return nil, fmt.Errorf("unsupported: candidate context: %w", err)
	}
	ports, err := validatePorts(cmp.Ports)
	if err != nil {
		return nil, fmt.Errorf("unsupported: %w", err)
	}
	if err := validateSchedule(cmp, ports); err != nil {
		return nil, fmt.Errorf("unsupported: %w", err)
	}
	if err := validateInspection(req.ReferenceReview, expected.ReferenceHash, cmp.Mode, cmp.Schedule, cmp.Ports, true); err != nil {
		return nil, fmt.Errorf("unsupported: reference inspection: %w", err)
	}
	if err := validateInspection(req.CandidateReview, expected.CandidateHash, cmp.Mode, cmp.Schedule, cmp.Ports, false); err != nil {
		return nil, fmt.Errorf("unsupported: candidate inspection: %w", err)
	}
	return &CheckedRequest{request: ownRequest(req), identity: expected, ports: ports}, nil
}

func validID(s string) bool {
	if len(s) < 1 || len(s) > 128 {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if !alpha(c) && !digit(c) && c != '_' && c != '-' {
			return false
		}
	}
	return true
}

func alpha(c byte) bool { return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' }
func digit(c byte) bool { return c >= '0' && c <= '9' }

func validDigest(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if !digit(c) && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func identifier(s string, maxLen int) bool {
	if len(s) < 1 || len(s) > maxLen || strings.HasPrefix(s, "__rtlf_") || (!alpha(s[0]) && s[0] != '_') {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !alpha(c) && !digit(c) && c != '_' && c != '$' {
			return false
		}
	}
	return true
}

func validName(s string) bool { return identifier(s, 128) }

func validHierarchy(path string) bool {
	if len(path) > 512 {
		return false
	}
	for _, component := range strings.Split(path, ".") {
		if !identifier(component, 512) {
			return false
		}
	}
	return true
}

// validSourcePath is a lexical closure check only. Native stagers must still
// enforce resolved path and no-link/alias guarantees on actual file handles.
func validSourcePath(path string) bool {
	if len(path) < 1 || len(path) > 512 {
		return false
	}
	for _, component := range strings.Split(path, "/") {
		if component == "" || component == "." || component == ".." {
			return false
		}
		for i := range len(component) {
			c := component[i]
			if !alpha(c) && !digit(c) && c != '_' && c != '-' && c != '.' {
				return false
			}
		}
	}
	return true
}

func validateContext(c api.Context) error {
	if c.Language != api.LanguageSubset || !validName(c.Top) || len(c.Files) < 1 || len(c.Files) > 64 ||
		len(c.Units) < 1 || len(c.Units) > 64 || len(c.IncludeDirs) > 64 || len(c.Defines) > 64 || len(c.Parameters) > 64 || len(c.Includes) > 64 {
		return fmt.Errorf("context shape")
	}
	files := make(map[string]bool, len(c.Files))
	var bytes uint64
	for _, f := range c.Files {
		if !validSourcePath(f.Path) || !validDigest(f.SHA256) || files[f.Path] || f.Bytes > 2<<20 {
			return fmt.Errorf("invalid or duplicate source")
		}
		files[f.Path] = true
		bytes += f.Bytes
		if bytes > 16<<20 {
			return fmt.Errorf("source closure exceeds cap")
		}
	}
	units := make(map[string]bool, len(c.Units))
	for _, unit := range c.Units {
		if !files[unit] || units[unit] {
			return fmt.Errorf("missing or duplicate compilation unit")
		}
		units[unit] = true
	}
	dirs := make(map[string]bool, len(c.IncludeDirs))
	for _, dir := range c.IncludeDirs {
		if !validSourcePath(dir) || dirs[dir] {
			return fmt.Errorf("invalid or duplicate include directory")
		}
		dirs[dir] = true
	}
	// A single literal occurrence may be used repeatedly, but its resolved
	// mapping per including file must be unique. Native preprocessing checks
	// the actual complete dependency closure and fixed literal constructs.
	includes := make(map[[2]string]bool, len(c.Includes))
	for _, inc := range c.Includes {
		key := [2]string{inc.From, inc.Literal}
		if !files[inc.From] || !files[inc.Resolved] || !validSourcePath(inc.Literal) || includes[key] {
			return fmt.Errorf("missing or ambiguous include resolution")
		}
		includes[key] = true
	}
	defines := make(map[string]bool, len(c.Defines))
	for _, d := range c.Defines {
		if !validName(d.Name) || defines[d.Name] || len(d.Value) > 256 {
			return fmt.Errorf("invalid or duplicate define")
		}
		for i := range len(d.Value) {
			// Prevent directive/newline injection, without purporting to parse
			// or approve HDL text. The explicit inspection is still required.
			if d.Value[i] < 0x20 || d.Value[i] > 0x7e || d.Value[i] == '`' {
				return fmt.Errorf("unsupported define text")
			}
		}
		defines[d.Name] = true
	}
	params := make(map[string]bool, len(c.Parameters))
	for _, p := range c.Parameters {
		if !validName(p.Name) || params[p.Name] || p.Value.Width() < 1 {
			return fmt.Errorf("invalid or duplicate typed parameter")
		}
		params[p.Name] = true
	}
	return nil
}

func validatePorts(input []api.Port) (map[string]api.Port, error) {
	if len(input) < 1 || len(input) > 128 {
		return nil, fmt.Errorf("invalid port count")
	}
	ports := make(map[string]api.Port, len(input))
	ref, cand := map[string]bool{}, map[string]bool{}
	hasInput, hasRequired := false, false
	for _, p := range input {
		if _, exists := ports[p.Name]; exists || ref[p.ReferenceName] || cand[p.CandidateName] ||
			!validName(p.Name) || !validName(p.ReferenceName) || !validName(p.CandidateName) ||
			p.Width < 1 || p.Width > api.MaxWidth || p.ReferenceRange.Width() != p.Width || p.CandidateRange.Width() != p.Width ||
			p.ReferenceRange.Signed() != p.CandidateRange.Signed() {
			return nil, fmt.Errorf("invalid, inconsistent or duplicate port")
		}
		switch p.Direction {
		case api.Input:
			hasInput = true
			if p.RequiredMask.Width() != 0 {
				return nil, fmt.Errorf("input mask")
			}
		case api.Output:
			if p.RequiredMask.Width() != p.Width {
				return nil, fmt.Errorf("missing or wrong output mask")
			}
			hasRequired = hasRequired || strings.Contains(p.RequiredMask.Bits(), "1")
		default:
			return nil, fmt.Errorf("unsupported port direction")
		}
		ports[p.Name] = p
		ref[p.ReferenceName], cand[p.CandidateName] = true, true
	}
	if !hasInput || !hasRequired {
		return nil, fmt.Errorf("no complete input or required output")
	}
	return ports, nil
}

func validateSchedule(cmp api.Comparison, ports map[string]api.Port) error {
	switch cmp.Mode {
	case api.Combinational:
		if cmp.Schedule != nil {
			return fmt.Errorf("clock or reset in comb mode")
		}
	case api.Sequential:
		s := cmp.Schedule
		if s == nil || s.Clock == s.Reset || s.ResetCycles < 1 || s.ResetCycles > 255 || s.FirstCheck < s.ResetCycles || s.FirstCheck > 255 {
			return fmt.Errorf("unsupported sequential schedule")
		}
		for _, name := range []string{s.Clock, s.Reset} {
			p := ports[name]
			if p.Direction != api.Input || p.Width != 1 {
				return fmt.Errorf("clock or reset not scalar input")
			}
		}
	default:
		return fmt.Errorf("unsupported comparison mode")
	}
	if cmp.ValidityScope != "unconditional" && cmp.ValidityScope != "data_only" || cmp.ValidityScope == "unconditional" && len(cmp.Valid) != 0 {
		return fmt.Errorf("unsupported validity scope")
	}
	if err := validatePredicates(cmp.Legal, ports, cmp.Schedule, true); err != nil {
		return err
	}
	return validatePredicates(cmp.Valid, ports, cmp.Schedule, false)
}

func validatePredicates(predicates []api.Predicate, ports map[string]api.Port, schedule *api.ResetSchedule, legal bool) error {
	if len(predicates) > 64 {
		return fmt.Errorf("predicate cap")
	}
	seen := make(map[api.Predicate]bool, len(predicates))
	for _, pred := range predicates {
		p := ports[pred.Port]
		if pred.Source != "exogenous_input" || pred.Sample != "current" || p.Direction != api.Input ||
			pred.Equals.Width() != p.Width || seen[pred] {
			return fmt.Errorf("unsupported or duplicate predicate")
		}
		if schedule != nil && (pred.Port == schedule.Clock || legal && pred.Port == schedule.Reset && pred.Equals.Bits() != "1") {
			return fmt.Errorf("predicate conflicts with prescribed clock/reset prefix")
		}
		seen[pred] = true
	}
	return nil
}

func ownRequest(in api.Request) api.Request {
	out := in
	out.Comparison.Reference = ownContext(in.Comparison.Reference)
	out.Comparison.Candidate = ownContext(in.Comparison.Candidate)
	out.Comparison.Ports = slices.Clone(in.Comparison.Ports)
	out.Comparison.Legal = slices.Clone(in.Comparison.Legal)
	out.Comparison.Valid = slices.Clone(in.Comparison.Valid)
	if in.Comparison.Schedule != nil {
		schedule := *in.Comparison.Schedule
		out.Comparison.Schedule = &schedule
	}
	out.ReferenceReview = ownInspection(in.ReferenceReview)
	out.CandidateReview = ownInspection(in.CandidateReview)
	return out
}

func ownContext(in api.Context) api.Context {
	in.Files = slices.Clone(in.Files)
	in.Units = slices.Clone(in.Units)
	in.IncludeDirs = slices.Clone(in.IncludeDirs)
	in.Defines = slices.Clone(in.Defines)
	in.Parameters = slices.Clone(in.Parameters)
	in.Includes = slices.Clone(in.Includes)
	return in
}

func ownInspection(in api.Inspection) api.Inspection {
	in.Signals = slices.Clone(in.Signals)
	for i := range in.Signals {
		in.Signals[i].Deps = slices.Clone(in.Signals[i].Deps)
	}
	return in
}
