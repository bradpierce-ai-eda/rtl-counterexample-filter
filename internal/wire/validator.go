package wire

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"

	"github.com/gowebpki/jcs"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	SchemaID     = "https://github.com/bradpierce-ai-eda/rtl-counterexample-filter/schema/v1"
	SchemaSHA256 = "15e54e98c9f4dcf94af9717343cf9dc0874e8550ee29f97edcea7662e8a8f970"
)

var (
	ErrSchemaSource = errors.New("missing or changed pinned v1 schema")
	ErrKind         = errors.New("unsupported or unexpected v1 kind/version")
	ErrSchema       = errors.New("record violates pinned v1 schema")
	ErrIdentity     = errors.New("invalid identity projection")
)

type offlineLoader struct{}

func (offlineLoader) Load(string) (any, error) {
	return nil, errors.New("external schema resolution disabled")
}

// Validator compiles exactly the bundled profile. Construct once and reuse;
// the compiled schema and supported-kind table are immutable.
type Validator struct {
	schemas map[string]*jsonschema.Schema
}

func NewValidator(schemaBytes []byte) (*Validator, error) {
	if len(schemaBytes) > MaxRecordBytes {
		return nil, ErrSchemaSource
	}
	// Verify and compile the same owned snapshot, independent of later
	// changes to the caller's slice.
	schemaBytes = bytes.Clone(schemaBytes)
	if byteDigest(schemaBytes) != SchemaSHA256 {
		return nil, ErrSchemaSource
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaBytes))
	if err != nil {
		return nil, ErrSchemaSource
	}
	compiler := jsonschema.NewCompiler()
	compiler.UseLoader(offlineLoader{})
	if err := compiler.AddResource(SchemaID, doc); err != nil {
		return nil, ErrSchemaSource
	}
	kinds := []string{"request", "batch", "result", "witness", "worker", "replay_observation", "export", "prep_descriptor", "mapping"}
	schemas := make(map[string]*jsonschema.Schema, len(kinds))
	for _, kind := range kinds {
		schema, err := compiler.Compile(SchemaID + "#/$defs/" + kind)
		if err != nil {
			return nil, ErrSchemaSource
		}
		schemas[kind] = schema
	}
	return &Validator{schemas: schemas}, nil
}

// Validate accepts only the caller's already selected receiving role. It
// returns no partially decoded value on lexical/schema/kind failure.
func (v *Validator) Validate(kind string, raw []byte) (Record, error) {
	if v == nil || v.schemas[kind] == nil {
		return Record{}, ErrKind
	}
	object, err := parseObject(raw)
	if err != nil {
		return Record{}, err
	}
	return v.validateOwned(kind, object)
}

// validateOwned checks a coordinator-constructed object whose private
// values are validated owned records and bounded generated scalars. Never
// call this on raw caller maps: all external input passes parseObject.
func (v *Validator) validateOwned(kind string, object map[string]any) (Record, error) {
	if v == nil || v.schemas[kind] == nil || object["kind"] != kind || object["schema_version"] != uint64(1) {
		return Record{}, ErrKind
	}
	if err := v.schemas[kind].Validate(object); err != nil {
		// Do not format the untrusted instance or potentially large error tree.
		return Record{}, ErrSchema
	}
	return Record{kind: kind, root: Value{object}}, nil
}

// Record holds an owned structural record, not validated semantic evidence.
type Record struct {
	kind string
	root Value
}

func (r Record) Kind() string { return r.kind }
func (r Record) Root() Value  { return r.root }

// JSON returns independent compact bytes of this structural record.
func (r Record) JSON() ([]byte, error) {
	if r.kind == "" {
		return nil, ErrKind
	}
	encoded, err := json.Marshal(r.root.value)
	if err != nil {
		return nil, ErrSchema
	}
	if len(encoded) > MaxRecordBytes {
		return nil, ErrLimit
	}
	return encoded, nil
}

// Value provides read-only traversal of the owned v1 data. The private
// implementation does not return mutable maps/slices or vendor types.
type Value struct {
	value any
}

func (v Value) Field(name string) (Value, bool) {
	object, ok := v.value.(map[string]any)
	if !ok {
		return Value{}, false
	}
	value, present := object[name]
	return Value{value}, present
}

func (v Value) At(index int) (Value, bool) {
	array, ok := v.value.([]any)
	if !ok || index < 0 || index >= len(array) {
		return Value{}, false
	}
	return Value{array[index]}, true
}

// Len returns the array length and whether this is an array.
func (v Value) Len() (int, bool) {
	array, ok := v.value.([]any)
	return len(array), ok
}

func (v Value) String() (string, bool) {
	s, ok := v.value.(string)
	return s, ok
}

func (v Value) Uint() (uint64, bool) {
	n, ok := v.value.(uint64)
	return n, ok
}

func (v Value) Bool() (bool, bool) {
	b, ok := v.value.(bool)
	return b, ok
}

// CanonicalHash hashes a normalized caller-supplied projection using
// H(tag, object). Lexical validity is checked here; domain normalization
// and correct projection selection belong to the consuming domain policy.
func CanonicalHash(tag string, normalized []byte) (string, error) {
	if _, err := parseObject(normalized); err != nil {
		return "", err
	}
	return canonicalHash(tag, normalized)
}

// CanonicalHash hashes the whole validated unchanged record. Use it only
// for identities whose reviewed projection is the entire record.
func (r Record) CanonicalHash(tag string) (string, error) {
	encoded, err := r.JSON()
	if err != nil {
		return "", err
	}
	return canonicalHash(tag, encoded)
}

func canonicalHash(tag string, encoded []byte) (string, error) {
	if len(tag) == 0 || len(tag) > 128 {
		return "", ErrIdentity
	}
	for i := range len(tag) {
		if tag[i] < 0x21 || tag[i] > 0x7e {
			return "", ErrIdentity
		}
	}
	canonical, err := jcs.Transform(encoded)
	if err != nil {
		return "", ErrIdentity
	}
	digest := sha256.New()
	_, _ = digest.Write([]byte(tag))
	_, _ = digest.Write([]byte{'\n'})
	_, _ = digest.Write(canonical)
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func byteDigest(raw []byte) string {
	digest := sha256.Sum256(raw)
	return hex.EncodeToString(digest[:])
}

// Binary checks the exact-width v1 binary value projection. Four-state
// observations use a separate representation; x/z cannot become input bits.
func (v Value) Binary() (width uint64, bits string, ok bool) {
	w, present := v.Field("width")
	if !present {
		return 0, "", false
	}
	width, valid := w.Uint()
	if !valid || width == 0 || width > 4096 {
		return 0, "", false
	}
	b, present := v.Field("bits")
	if !present {
		return 0, "", false
	}
	bits, valid = b.String()
	if !valid || uint64(len(bits)) != width {
		return 0, "", false
	}
	for i := range len(bits) {
		if bits[i] != '0' && bits[i] != '1' {
			return 0, "", false
		}
	}
	return width, bits, true
}
