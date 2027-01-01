package adapterapi

// These portable domain values are construction inputs to the consuming core.
// They are not a JSON decoder, claims of qualification, or public results.
// Slices belong to their caller until an owning validation boundary copies them.

const (
	ComparisonContract = "rtlfilter.compare/1"
	WorkerProtocol     = "rtlfilter.worker/1"
	InspectionProfile  = "inspected-binary/1"
	PreparationFormat  = "yosys-rtlil/1"
	LanguageSubset     = "systemverilog-2012-subset"
)

type Mode string

const (
	Combinational Mode = "comb"
	Sequential    Mode = "seq"
)

type Authority string

const (
	ExactReference Authority = "exact_reference"
	ReferenceOnly  Authority = "reference_only"
)

type Direction string

const (
	Input  Direction = "input"
	Output Direction = "output"
)

type Source struct {
	Path   string
	SHA256 string
	Bytes  uint64
}

type IncludeResolution struct {
	From, Literal, Resolved string
}

type Define struct {
	Name, Value string
}

type Parameter struct {
	Name   string
	Signed bool
	Value  BinaryValue
}

type Context struct {
	Top, Language string
	Files         []Source
	Units         []string
	IncludeDirs   []string
	Defines       []Define
	Parameters    []Parameter
	Includes      []IncludeResolution
}

type Port struct {
	Name, ReferenceName, CandidateName string
	Direction                          Direction
	ReferenceRange, CandidateRange     PackedRange
	Width                              int
	// No mask for an input; output masks have the exact declared width.
	RequiredMask BinaryValue
}

type Predicate struct {
	Source, Sample, Port string
	Equals               BinaryValue
}

type ResetSchedule struct {
	Clock, Reset            string
	ResetCycles, FirstCheck int
}

type Comparison struct {
	Contract             string
	Authority            Authority
	Reference, Candidate Context
	Ports                []Port
	Mode                 Mode
	// Nil for combinational, explicitly present for sequential comparisons.
	Schedule      *ResetSchedule
	Latency       int
	Legal, Valid  []Predicate
	Trust         string
	ValidityScope string
}

type SignalRole string

const (
	StateSignal SignalRole = "state"
	CombSignal  SignalRole = "comb"
)

type Signal struct {
	Path   string
	Role   SignalRole
	Width  int
	Range  PackedRange
	Driver string
	Deps   []string
	// State signals require a literal reset value of the exact width.
	Reset BinaryValue
}

type Inspection struct {
	Profile, Inspector, Rights, ContextHash string
	Mode                                    Mode
	Signals                                 []Signal
}

type Budget struct {
	DeadlineMS uint64
	Depth      int
	Seed       uint64
}

type Request struct {
	RunID, RequestID, CandidateID    string
	Comparison                       Comparison
	ReferenceReview, CandidateReview Inspection
	Budget                           Budget
}

type Binding struct {
	Port  string
	Value BinaryValue
}

type Step struct {
	Index  int
	Inputs []Binding
}

type Event string

const (
	CombSettled       Event = "comb_settled"
	PostRisingSettled Event = "post_rising_settled"
)

type Target struct {
	Step   int
	Event  Event
	Output string
	Bit    int
}

type ObservedBinding struct {
	Path  string
	Value ObservedValue
}

type Sample struct {
	Index                    int
	Event                    Event
	SimNS                    int
	Inputs, Outputs, Signals []ObservedBinding
}

type ObservationSide struct {
	ContextHash, ReviewHash, ObserverHash string
	InvocationID, SimulatorBuild          string
	Completion                            string
	ExitCode                              *int
	Samples                               []Sample
}

type ReplayObservation struct {
	RunID, RequestID, AttemptID                string
	ComparisonHash, CapabilityHash, PrefixHash string
	Target                                     Target
	Reference, Candidate                       ObservationSide
}

type ToolBuild struct {
	Tool, BuildHash string
}

type Capability struct {
	Protocol, Semantic, AdapterBuild     string
	ToolBuilds                           []ToolBuild
	HostProfile, Scope, PrepFormat       string
	MaxDepth, MaxWidth                   int
	ConfigurationHash, QualificationHash string
	Features                             []string
}
