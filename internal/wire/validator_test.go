package wire

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
)

type fixtureCatalog struct {
	Accept []json.RawMessage `json:"structural_accept"`
	Reject []struct {
		Case  string          `json:"case"`
		Value json.RawMessage `json:"value"`
	} `json:"structural_reject"`
	Raw []string `json:"lexical_reject_raw"`
	Hex []string `json:"lexical_reject_hex"`
}

func fixtures(t testing.TB) ([]byte, fixtureCatalog, map[string]json.RawMessage) {
	t.Helper()
	schema, err := os.ReadFile("../../docs/schema-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := os.ReadFile("../../docs/examples-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	if byteDigest(catalog) != "275ce837193fcee83d9b51c48ddc3f8c6c4f49260cf85e5ffbfb59165a4262f5" {
		t.Fatal("changed normative example catalog")
	}
	var examples fixtureCatalog
	if err := json.Unmarshal(catalog, &examples); err != nil {
		t.Fatal(err)
	}
	var identity struct {
		Vectors map[string]json.RawMessage `json:"identity_vectors"`
	}
	if err := json.Unmarshal(catalog, &identity); err != nil {
		t.Fatal(err)
	}
	return schema, examples, identity.Vectors
}

func validatorFor(t testing.TB, schema []byte) *Validator {
	t.Helper()
	validator, err := NewValidator(schema)
	if err != nil {
		t.Fatal(err)
	}
	return validator
}

func kindOf(t testing.TB, raw []byte) string {
	t.Helper()
	var envelope struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatal(err)
	}
	return envelope.Kind
}

func TestFrozenSchemaCatalog(t *testing.T) {
	schema, examples, _ := fixtures(t)
	v := validatorFor(t, schema)
	for index, example := range examples.Accept {
		kind := kindOf(t, example)
		t.Run(fmt.Sprintf("accept-%02d-%s", index, kind), func(t *testing.T) {
			record, err := v.Validate(kind, example)
			if err != nil || record.Kind() != kind {
				t.Fatalf("expected accepted %s, got %s %v", kind, record.Kind(), err)
			}
		})
	}
	for _, example := range examples.Reject {
		t.Run("reject-"+example.Case, func(t *testing.T) {
			if record, err := v.Validate(kindOf(t, example.Value), example.Value); err == nil || record.Kind() != "" {
				t.Fatal("published reject accepted or partially published")
			}
		})
	}
	for index, raw := range examples.Raw {
		t.Run(fmt.Sprintf("raw-%02d", index), func(t *testing.T) {
			if object, err := parseObject([]byte(raw)); err == nil || object != nil {
				t.Fatal("published lexical reject accepted")
			}
		})
	}
	for index, encoded := range examples.Hex {
		t.Run(fmt.Sprintf("hex-%02d", index), func(t *testing.T) {
			raw, err := hex.DecodeString(encoded)
			if err != nil {
				t.Fatal(err)
			}
			if object, err := parseObject(raw); err == nil || object != nil {
				t.Fatal("published hex reject accepted")
			}
		})
	}
}

func TestLexicalProfile(t *testing.T) {
	rejected := []string{
		"", "[]", "true", "{", `{} {}`, `{}x`, `{/*comment*/}`, `{"x":1,}`,
		`{"a":{"x":0,"\u0078":1}}`, `{"\uD83D\uDE00":0,"😀":1}`,
		`{"x":"\udc00"}`, `{"x":"\ud800\u0061"}`, `{"x":"\ud800\\udc00"}`,
		`{"x":"\ud800"}`, `{"x":"\uZZZZ"}`, `{"x":"\uABC"}`, `{"x":null}`,
		`{"x":-1}`, `{"x":-0}`, `{"x":01}`, `{"x":1e0}`, `{"x":1.00}`,
		`{"x":1.0000000000000000000001}`, `{"x":9007199254740992}`,
		`{"x":18446744073709551616}`, `{"x":[null]}`,
	}
	for i, raw := range rejected {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			if value, err := parseObject([]byte(raw)); err == nil || value != nil {
				t.Fatalf("accepted %q", raw)
			}
		})
	}
	object, err := parseObject([]byte(`{"x":"\ud83d\ude00","escaped":"\\ud800","n":9007199254740991,"zero":0,"flag":false,"array":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if object["x"] != "😀" || object["escaped"] != `\ud800` || object["flag"] != false || object["zero"] != uint64(0) || object["n"] != uint64(9007199254740991) {
		t.Fatal("decoded expected scalar differs")
	}
	got, err := json.Marshal(object["array"])
	if err != nil || string(got) != "[]" {
		t.Fatalf("empty array changed: %s %v", got, err)
	}
}

func TestLexicalLimits(t *testing.T) {
	depth := func(n int) []byte {
		return []byte(`{"x":` + strings.Repeat("[", n-1) + "0" + strings.Repeat("]", n-1) + "}")
	}
	if _, err := parseObject(depth(MaxDepth)); err != nil {
		t.Fatal("valid maximum depth", err)
	}
	for _, raw := range [][]byte{
		depth(MaxDepth + 1),
		[]byte(`{"x":"` + strings.Repeat("0", MaxRecordBytes) + `"}`),
		[]byte(`{"x":[` + strings.Repeat("0,", 40000) + "0]}"),
	} {
		if value, err := parseObject(raw); !errors.Is(err, ErrLimit) || value != nil {
			t.Fatal("expected limit failure")
		}
	}
}

func TestRolePinAndOwnership(t *testing.T) {
	schema, examples, _ := fixtures(t)
	v := validatorFor(t, schema)
	for _, changed := range [][]byte{nil, bytes.TrimSpace(schema), bytes.Replace(schema, []byte("2020-12"), []byte("2019-09"), 1)} {
		if _, err := NewValidator(changed); !errors.Is(err, ErrSchemaSource) {
			t.Fatal("changed schema accepted")
		}
	}
	record, err := v.Validate("request", examples.Accept[0])
	if err != nil {
		t.Fatal(err)
	}
	requestID, present := record.Root().Field("request_id")
	if got, ok := requestID.String(); !present || !ok || got != "T2_request" {
		t.Fatal("independent expected owned request ID differs")
	}
	raw := bytes.Clone(examples.Accept[0])
	record, err = v.Validate("request", raw)
	if err != nil {
		t.Fatal(err)
	}
	clear(raw)
	if wrong, err := v.Validate("result", examples.Accept[0]); !errors.Is(err, ErrKind) || wrong.Kind() != "" {
		t.Fatal("role mismatch")
	}
	for _, changed := range [][]byte{
		bytes.Replace(examples.Accept[0], []byte(`"request_id"`), []byte(`"Request_id"`), 1),
		bytes.Replace(examples.Accept[0], []byte(`"run_id"`), []byte(`"runId"`), 1),
	} {
		if _, err := v.Validate("request", changed); !errors.Is(err, ErrSchema) {
			t.Fatalf("case/schema mismatch: %v", err)
		}
	}
	if failed, err := v.Validate("request", []byte(`{"kind":"request"`)); err == nil || failed.Kind() != "" {
		t.Fatal("partial decode published")
	}
	got, _ := record.Root().Field("request_id")
	if s, ok := got.String(); !ok || s != "T2_request" {
		t.Fatal("owned record mutated")
	}
	encoded, err := record.JSON()
	if err != nil {
		t.Fatal(err)
	}
	clear(encoded)
	if again, err := record.JSON(); err != nil || !bytes.Contains(again, []byte(`"T2_request"`)) {
		t.Fatal("returned JSON aliases record")
	}
}

func TestConcurrentSchemaUse(t *testing.T) {
	schema, examples, _ := fixtures(t)
	v := validatorFor(t, schema)
	kinds := make([]string, len(examples.Accept))
	for index, raw := range examples.Accept {
		kinds[index] = kindOf(t, raw)
	}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for offset := range 10 {
				index := (i + offset) % len(examples.Accept)
				raw := examples.Accept[index]
				kind := kinds[index]
				r, err := v.Validate(kind, raw)
				if err != nil || r.Kind() != kind {
					t.Errorf("concurrent validation %d: %v", index, err)
				}
			}
		}()
	}
	wg.Wait()
}

func TestExactBinaryValue(t *testing.T) {
	for _, width := range []int{1, 5, 64, 65, 4096} {
		bits := "1"
		if width > 1 {
			bits = "0" + strings.Repeat("1", width-1)
		}
		object, err := parseObject([]byte(fmt.Sprintf(`{"bits":"%s","width":%d}`, bits, width)))
		if err != nil {
			t.Fatal(err)
		}
		w, got, ok := (Value{object}).Binary()
		if !ok || w != uint64(width) || got != bits {
			t.Fatalf("exact binary %d", width)
		}
	}
	for _, raw := range []string{
		`{"width":0,"bits":""}`, `{"width":2,"bits":"0"}`,
		`{"width":1,"bits":"01"}`, `{"width":1,"bits":"x"}`,
		`{"width":1,"bits":"z"}`, `{"width":3,"bits":"0x1"}`,
		`{"width":1,"bits":1}`, `{"width":4097,"bits":"` + strings.Repeat("1", 4097) + `"}`,
	} {
		object, err := parseObject([]byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		if _, _, ok := (Value{object}).Binary(); ok {
			t.Fatalf("accepted invalid binary value: %.80s", raw)
		}
	}
}

func TestCanonicalIdentityVectors(t *testing.T) {
	schema, examples, vectors := fixtures(t)
	v := validatorFor(t, schema)
	prep, err := v.Validate("prep_descriptor", examples.Accept[9])
	if err != nil {
		t.Fatal(err)
	}
	assert := func(tag, vector string, projection []byte) {
		t.Helper()
		var want string
		if err := json.Unmarshal(vectors[vector], &want); err != nil {
			t.Fatal(err)
		}
		got, err := CanonicalHash(tag, projection)
		if err != nil || got != want {
			t.Fatalf("identity %s: got %s, want %s: %v", vector, got, want, err)
		}
	}
	assert("rtlfilter.prep/1", "prep_key", examples.Accept[9])
	assert("rtlfilter.attempt/1", "attempt_id", []byte(`{"run_id":"example_T2","request_id":"T2_request","candidate_id":"T2_candidate","attempt_no":1}`))
	var request struct {
		Comparison struct {
			Reference json.RawMessage `json:"reference"`
		} `json:"comparison"`
	}
	if err := json.Unmarshal(examples.Accept[0], &request); err != nil {
		t.Fatal(err)
	}
	assert("rtlfilter.context/1", "context_hash", request.Comparison.Reference)
	got, err := prep.CanonicalHash("rtlfilter.prep/1")
	if err != nil || got != strings.Trim(string(vectors["prep_key"]), "\"") {
		t.Fatalf("owned canonical hash mismatch: %s %v", got, err)
	}
	// Independent expected canonical byte string; UTF-16 ordering places
	// supplementary U+1F600 before BMP U+E000, unlike UTF-8 byte ordering.
	const canonical = "{\"a\":\"/\",\"array\":[1,0],\"😀\":1,\"\uE000\":2}"
	const tag = "rtlfilter.test/1"
	first := []byte(`{"\ue000":2,"array":[1,0],"\ud83d\ude00":1,"a":"\/"}`)
	second := []byte(`{ "😀" : 1, "a" : "/", "array" : [1, 0], "" : 2 }`)
	want := byteDigest([]byte(tag + "\n" + canonical))
	for _, raw := range [][]byte{first, second} {
		got, err := CanonicalHash(tag, raw)
		if err != nil || got != want {
			t.Fatalf("canonical projection: %s %v", got, err)
		}
	}
	changed, err := CanonicalHash(tag, []byte(`{"a":"/","array":[0,1],"😀":1,"":2}`))
	if err != nil || changed == want {
		t.Fatal("meaningful array order erased")
	}
	if byteDigest(first) == byteDigest(second) {
		t.Fatal("different raw artifact bytes share digest")
	}
	if _, err := CanonicalHash(tag, []byte(`{"n":9007199254740992}`)); err == nil {
		t.Fatal("rounded integer before JCS")
	}
}

// Diagnostic cost observations only. The synthetic records are not actual
// worker load or physical-profile resource evidence.
func BenchmarkValidate(b *testing.B) {
	schema, examples, _ := fixtures(b)
	v := validatorFor(b, schema)
	raw := examples.Accept[0]
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := v.Validate("request", raw); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCanonicalPrep(b *testing.B) {
	schema, examples, _ := fixtures(b)
	v := validatorFor(b, schema)
	r, err := v.Validate("prep_descriptor", examples.Accept[9])
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := r.CanonicalHash("rtlfilter.prep/1"); err != nil {
			b.Fatal(err)
		}
	}
}
