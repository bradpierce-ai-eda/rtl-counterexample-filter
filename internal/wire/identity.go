package wire

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"sort"

	"github.com/gowebpki/jcs"
)

// RequestIdentities contains the exact structural projections. A match with
// reported identities still does not prove source custody or inspection truth.
type RequestIdentities struct {
	ReferenceContext, CandidateContext           string
	Comparison, ReferenceReview, CandidateReview string
	Attempt, InputSignature                      string
}

func object(record Record, kind string) (map[string]any, error) {
	if record.Kind() != kind {
		return nil, ErrKind
	}
	root, ok := record.Root().value.(map[string]any)
	if !ok {
		return nil, ErrIdentity
	}
	return root, nil
}

func hashObject(tag string, obj map[string]any) (string, error) {
	raw, err := json.Marshal(obj)
	if err != nil || len(raw) > MaxRecordBytes {
		return "", ErrIdentity
	}
	// Values here come from the strict lexical/schema reader. No second
	// lexical traversal or lossy numeric conversion is required.
	return canonicalHash(tag, raw)
}

// project copies only the named fields; it never modifies the owned source.
func project(obj map[string]any, fields ...string) (map[string]any, error) {
	out := make(map[string]any, len(fields))
	for _, field := range fields {
		v, present := obj[field]
		if !present {
			return nil, ErrIdentity
		}
		out[field] = v
	}
	return out, nil
}

func mapField(obj map[string]any, field string) (map[string]any, error) {
	value, ok := obj[field].(map[string]any)
	if !ok {
		return nil, ErrIdentity
	}
	return value, nil
}

// sortedObjects implements only explicitly set-like arrays. Preserve all
// ordered collections (including source files, defines, parameters and steps).
func sortedObjects(input any, field string) ([]any, error) {
	entries, ok := input.([]any)
	if !ok {
		return nil, ErrIdentity
	}
	result := slices.Clone(entries)
	names := make(map[string]bool, len(entries))
	for _, item := range entries {
		o, ok := item.(map[string]any)
		if !ok {
			return nil, ErrIdentity
		}
		name, ok := o[field].(string)
		if !ok || names[name] {
			return nil, ErrIdentity
		}
		names[name] = true
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].(map[string]any)[field].(string) < result[j].(map[string]any)[field].(string)
	})
	return result, nil
}

func sortedPredicates(input any) ([]any, error) {
	entries, ok := input.([]any)
	if !ok {
		return nil, ErrIdentity
	}
	type item struct {
		key   []byte
		value any
	}
	ordered := make([]item, 0, len(entries))
	for _, v := range entries {
		raw, err := json.Marshal(v)
		if err != nil {
			return nil, ErrIdentity
		}
		key, err := jcs.Transform(raw)
		if err != nil {
			return nil, ErrIdentity
		}
		ordered = append(ordered, item{key, v})
	}
	sort.Slice(ordered, func(i, j int) bool { return bytes.Compare(ordered[i].key, ordered[j].key) < 0 })
	result := make([]any, len(entries))
	for i, v := range ordered {
		if i > 0 && bytes.Equal(ordered[i-1].key, v.key) {
			return nil, ErrIdentity
		}
		result[i] = v.value
	}
	return result, nil
}

func sortedStrings(input any) ([]any, error) {
	entries, ok := input.([]any)
	if !ok {
		return nil, ErrIdentity
	}
	strings := make([]string, len(entries))
	for i, v := range entries {
		s, ok := v.(string)
		if !ok {
			return nil, ErrIdentity
		}
		strings[i] = s
	}
	slices.Sort(strings)
	result := make([]any, len(strings))
	for i, v := range strings {
		if i > 0 && strings[i-1] == v {
			return nil, ErrIdentity
		}
		result[i] = v
	}
	return result, nil
}

func normalizeComparison(cmp map[string]any) (map[string]any, error) {
	normalized := maps.Clone(cmp)
	ports, err := sortedObjects(cmp["ports"], "name")
	if err != nil {
		return nil, err
	}
	normalized["ports"] = ports
	for _, field := range []string{"legal", "valid"} {
		ordered, err := sortedPredicates(cmp[field])
		if err != nil {
			return nil, err
		}
		normalized[field] = ordered
	}
	return normalized, nil
}

func reviewHash(review map[string]any) (string, error) {
	signals, err := sortedObjects(review["signals"], "path")
	if err != nil {
		return "", err
	}
	// Work only on copies of records whose dependency order is normalized.
	for i, v := range signals {
		s := maps.Clone(v.(map[string]any))
		if deps, present := s["deps"]; present {
			ordered, err := sortedStrings(deps)
			if err != nil {
				return "", err
			}
			s["deps"] = ordered
		}
		signals[i] = s
	}
	normalized := maps.Clone(review)
	normalized["signals"] = signals
	return hashObject("rtlfilter.inspection/1", normalized)
}

func inputSignature(cmp map[string]any) (string, error) {
	signature, err := project(cmp, "contract", "mode", "legal", "latency")
	if err != nil {
		return "", err
	}
	if cmp["mode"] == "seq" {
		for _, field := range []string{"clock", "reset", "reset_cycles", "first_check"} {
			value, present := cmp[field]
			if !present {
				return "", ErrIdentity
			}
			signature[field] = value
		}
	}
	ports, ok := cmp["ports"].([]any)
	if !ok {
		return "", ErrIdentity
	}
	inputs := make([]any, 0)
	for _, entry := range ports {
		port := entry.(map[string]any)
		if port["direction"] != "input" {
			continue
		}
		input, err := project(port, "name", "width")
		if err != nil {
			return "", err
		}
		ref, err := mapField(port, "ref_range")
		if err != nil {
			return "", err
		}
		cand, err := mapField(port, "candidate_range")
		if err != nil {
			return "", err
		}
		signed, ok := ref["signed"].(bool)
		if !ok || cand["signed"] != signed {
			return "", ErrIdentity
		}
		input["signed"] = signed
		inputs = append(inputs, input)
	}
	signature["inputs"] = inputs
	return hashObject("rtlfilter.input/1", signature)
}

// RequestIdentity derives normative IDs only from the validated request, not
// from supplied claimed hashes. Source/semantic admission must also succeed.
func RequestIdentity(record Record) (RequestIdentities, error) {
	var ids RequestIdentities
	root, err := object(record, "request")
	if err != nil {
		return ids, err
	}
	cmp, err := mapField(root, "comparison")
	if err != nil {
		return ids, err
	}
	normalized, err := normalizeComparison(cmp)
	if err != nil {
		return ids, err
	}
	ref, err := mapField(cmp, "reference")
	if err != nil {
		return ids, err
	}
	cand, err := mapField(cmp, "candidate")
	if err != nil {
		return ids, err
	}
	reviewRef, err := mapField(root, "reference_review")
	if err != nil {
		return ids, err
	}
	reviewCand, err := mapField(root, "candidate_review")
	if err != nil {
		return ids, err
	}
	attempt, err := project(root, "run_id", "request_id", "candidate_id")
	if err != nil {
		return ids, err
	}
	attempt["attempt_no"] = uint64(1)
	for _, p := range []struct {
		tag    string
		object map[string]any
		dest   *string
	}{
		{"rtlfilter.context/1", ref, &ids.ReferenceContext},
		{"rtlfilter.context/1", cand, &ids.CandidateContext},
		{"rtlfilter.compare/1", normalized, &ids.Comparison},
		{"rtlfilter.attempt/1", attempt, &ids.Attempt},
	} {
		*p.dest, err = hashObject(p.tag, p.object)
		if err != nil {
			return RequestIdentities{}, err
		}
	}
	ids.ReferenceReview, err = reviewHash(reviewRef)
	if err != nil {
		return RequestIdentities{}, err
	}
	ids.CandidateReview, err = reviewHash(reviewCand)
	if err != nil {
		return RequestIdentities{}, err
	}
	ids.InputSignature, err = inputSignature(normalized)
	if err != nil {
		return RequestIdentities{}, err
	}
	return ids, nil
}

func normalizedSteps(input any) ([]any, error) {
	steps, ok := input.([]any)
	if !ok {
		return nil, ErrIdentity
	}
	out := make([]any, len(steps))
	for i, v := range steps {
		step, ok := v.(map[string]any)
		if !ok {
			return nil, ErrIdentity
		}
		bindings, err := sortedObjects(step["inputs"], "port")
		if err != nil {
			return nil, err
		}
		n := maps.Clone(step)
		n["inputs"] = bindings
		out[i] = n
	}
	return out, nil
}

// WitnessPrefixIdentity checks the exact projection, not legality of a prefix.
func WitnessPrefixIdentity(record Record) (string, error) {
	root, err := object(record, "witness")
	if err != nil {
		return "", err
	}
	steps, err := normalizedSteps(root["steps"])
	if err != nil {
		return "", err
	}
	return hashObject("rtlfilter.prefix/1", map[string]any{"comparison_hash": root["comparison_hash"], "steps": steps})
}

// WitnessSequenceIdentity uses a caller-derived compatible input signature.
// A matching bank sequence still requires fresh current independent replay.
func WitnessSequenceIdentity(record Record, inputSignature string) (string, error) {
	root, err := object(record, "witness")
	if err != nil {
		return "", err
	}
	if !validSHA(inputSignature) {
		return "", ErrIdentity
	}
	steps, err := normalizedSteps(root["steps"])
	if err != nil {
		return "", err
	}
	return hashObject("rtlfilter.sequence/1", map[string]any{"input_signature": inputSignature, "steps": steps})
}

func HelloCapabilityIdentity(record Record) (string, error) {
	root, err := object(record, "worker")
	if err != nil {
		return "", err
	}
	if root["message"] != "hello" {
		return "", ErrKind
	}
	capability, err := mapField(root, "capability")
	if err != nil {
		return "", err
	}
	return hashObject("rtlfilter.capability/1", capability)
}

func PreparationIdentity(record Record) (string, error) {
	root, err := object(record, "prep_descriptor")
	if err != nil {
		return "", err
	}
	return hashObject("rtlfilter.prep/1", root)
}

func validSHA(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, b := range []byte(s) {
		if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'f') {
			return false
		}
	}
	return true
}

// EvidenceIdentity binds actual artifact identities supplied by their verified
// owner. The hash alone neither verifies bytes nor proves SQL acknowledgment.
func EvidenceIdentity(attempt, comparison, capability, witness, replay string) (string, error) {
	for _, s := range []string{attempt, comparison, capability, witness, replay} {
		if !validSHA(s) {
			return "", ErrIdentity
		}
	}
	return hashObject("rtlfilter.evidence/1", map[string]any{"attempt_id": attempt, "comparison_hash": comparison, "capability_hash": capability, "witness_sha256": witness, "replay_sha256": replay})
}

// DecisionBody is the canonical immutable result intent, without observation
// of current readiness or the self-referential decision ID.
func DecisionBody(record Record) (string, error) {
	root, err := object(record, "result")
	if err != nil {
		return "", err
	}
	body := maps.Clone(root)
	delete(body, "result_id")
	delete(body, "ready_us")
	raw, err := json.Marshal(body)
	if err != nil || len(raw) > MaxRecordBytes {
		return "", ErrIdentity
	}
	canonical, err := jcs.Transform(raw)
	return string(canonical), err
}

func DecisionIdentity(record Record) (string, error) {
	body, err := DecisionBody(record)
	if err != nil {
		return "", err
	}
	return byteDigest(append([]byte("rtlfilter.result/1\n"), []byte(body)...)), nil
}
