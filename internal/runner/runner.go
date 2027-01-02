// Package runner defines the consumer-facing, platform-neutral process boundary.
// A process report is an observation, never proof of a design mismatch.
package runner

import (
	"context"
	"encoding/hex"
	"fmt"
	"path"
	"path/filepath"
	"strings"
	"time"
)

const (
	MaxExecutableBytes   = 256 << 20
	MaxStagedBytes       = 64 << 20
	MaxStagedFiles       = 256
	MaxStagedDirectories = 256
	MaxCaptureBytes      = 1 << 20 // each independent stream
	MaxGroupMembers      = 256
	MaxMonitorInterval   = 100 * time.Millisecond
	CleanupAllowance     = 500 * time.Millisecond
	TerminationGrace     = 200 * time.Millisecond
)

// Profile is supplied only by trusted composition; untrusted requests select a
// previously registered profile, not a native command, arguments or environment.
type Profile struct {
	Executable        string
	ExecutableSHA256  string
	StagedInputs      []StagedInput
	StagedDirectories []string // explicit reviewed directories (including empty include dirs)
	Args              []string
	Environment       []string
	Directory         string
	CaptureBytes      int
	MonitorInterval   time.Duration
	MaxRSSBytes       uint64
}

// StagedInput binds one read-only relative file in an exact private tree.
// Original source/dependency closure is still validated above this boundary.
type StagedInput struct {
	Name   string
	Bytes  int64
	SHA256 string
}

func validDigest(s string) bool {
	if len(s) != 64 || strings.ToLower(s) != s {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func validStagedPath(name string) bool {
	if len(name) == 0 || len(name) > 512 {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || part == "." || part == ".." || len(part) > 255 {
			return false
		}
		for i := range len(part) {
			c := part[i]
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
				c == '_' || c == '-' || c == '.') {
				return false
			}
		}
	}
	return true
}

func (s StagedInput) Validate() error {
	if !validStagedPath(s.Name) || s.Bytes < 0 || s.Bytes > MaxStagedBytes || !validDigest(s.SHA256) {
		return fmt.Errorf("runner: invalid staged input identity")
	}
	return nil
}

// StagedTree derives the exact bounded file and directory inventory including
// implied ancestors. Explicit directories may be ancestors or empty. A path
// cannot be both a file and a directory; duplicate declarations refuse.
func (p Profile) StagedTree() (map[string]StagedInput, map[string]bool, error) {
	if len(p.StagedInputs) > MaxStagedFiles || len(p.StagedDirectories) > MaxStagedDirectories {
		return nil, nil, fmt.Errorf("runner: staged path count exceeded")
	}
	files := make(map[string]StagedInput, len(p.StagedInputs))
	dirs := make(map[string]bool, len(p.StagedDirectories))
	var stagedBytes int64
	for _, s := range p.StagedInputs {
		if err := s.Validate(); err != nil {
			return nil, nil, err
		}
		if _, repeated := files[s.Name]; repeated || s.Bytes > MaxStagedBytes-stagedBytes {
			return nil, nil, fmt.Errorf("runner: staged input repeated or bound exceeded")
		}
		files[s.Name] = s
		stagedBytes += s.Bytes
	}
	addDirs := func(name string) error {
		for name != "." {
			if _, isFile := files[name]; isFile {
				return fmt.Errorf("runner: staged file/directory conflict")
			}
			dirs[name] = true
			if len(dirs) > MaxStagedDirectories {
				return fmt.Errorf("runner: staged directory bound exceeded")
			}
			name = path.Dir(name)
		}
		return nil
	}
	explicit := make(map[string]bool, len(p.StagedDirectories))
	for _, dir := range p.StagedDirectories {
		if !validStagedPath(dir) || explicit[dir] {
			return nil, nil, fmt.Errorf("runner: invalid or repeated explicit directory")
		}
		explicit[dir] = true
		if err := addDirs(dir); err != nil {
			return nil, nil, err
		}
	}
	for name := range files {
		if err := addDirs(path.Dir(name)); err != nil {
			return nil, nil, err
		}
	}
	return files, dirs, nil
}

// Validate checks the bounded transport. Filesystem/launch checks are native
// adapter responsibilities; trust and source closure admission are separate.
func (p Profile) Validate() error {
	absolute := func(s string) bool {
		return filepath.IsAbs(s) && filepath.Clean(s) == s && len(s) <= 4096 && !strings.ContainsRune(s, 0)
	}
	if !absolute(p.Executable) || !absolute(p.Directory) {
		return fmt.Errorf("runner: executable and directory must be bounded clean absolute paths")
	}
	if !validDigest(p.ExecutableSHA256) {
		return fmt.Errorf("runner: exact executable digest required")
	}
	if _, _, err := p.StagedTree(); err != nil {
		return err
	}
	if p.CaptureBytes <= 0 || p.CaptureBytes > MaxCaptureBytes {
		return fmt.Errorf("runner: invalid capture bound")
	}
	if p.MonitorInterval <= 0 || p.MonitorInterval > MaxMonitorInterval || p.MaxRSSBytes == 0 {
		return fmt.Errorf("runner: invalid observation or memory bound")
	}
	if len(p.Args) > 256 || len(p.Environment) > 64 {
		return fmt.Errorf("runner: too many argument or environment entries")
	}
	total := 0
	for _, s := range p.Args {
		if strings.ContainsRune(s, 0) {
			return fmt.Errorf("runner: NUL in argument")
		}
		if len(s) > (64<<10)-total {
			return fmt.Errorf("runner: argument/environment bound exceeded")
		}
		total += len(s)
	}
	seen := make(map[string]bool)
	for _, s := range p.Environment {
		key, _, ok := strings.Cut(s, "=")
		if !ok || !validEnvKey(key) || seen[key] || strings.ContainsRune(s, 0) {
			return fmt.Errorf("runner: invalid environment entry")
		}
		seen[key] = true
		if len(s) > (64<<10)-total {
			return fmt.Errorf("runner: argument/environment bound exceeded")
		}
		total += len(s)
	}
	return nil
}

func validEnvKey(key string) bool {
	if key == "" || strings.HasPrefix(key, "DYLD_") || strings.HasPrefix(key, "LD_") ||
		key == "BASH_ENV" || key == "ENV" {
		return false
	}
	for i, c := range key {
		if !(c == '_' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || i > 0 && c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}

// Owned returns detached immutable-at-the-seam command data.
func (p Profile) Owned() Profile {
	p.StagedInputs = append([]StagedInput{}, p.StagedInputs...)
	p.StagedDirectories = append([]string{}, p.StagedDirectories...)
	p.Args = append([]string{}, p.Args...)
	p.Environment = append([]string{}, p.Environment...)
	return p
}

type Cleanup string

const (
	// Unknown includes an in-progress lifecycle or incomplete native evidence.
	Unknown  Cleanup = "unresolved"
	Complete Cleanup = "complete"
)

type Stream struct {
	Prefix   []byte
	Bytes    uint64
	Overflow bool
	EOF      bool
}

type Monitoring struct {
	// RSS is a sampled approximate sum, not an enforced memory ceiling.
	Known        bool
	PeakRSSBytes uint64
	// Largest member and exact member IDs at the peak aggregate sample; not
	// independent maxima summed across time, and not a separate hard cap.
	PeakRSSLargestMemberBytes uint64
	PeakRSSMemberIDs          []int
	PeakRSSLiveMembers        int
	Samples                   uint64
	UnknownSamples            uint64
	// Exit snapshots are historical measured RSS, never current RSS or a
	// hard bound. Mixed charges include other positively measured members.
	ExitingSamples        uint64
	ZombieSamples         uint64
	PeakExitRSSBytes      uint64
	PeakExitMixedRSSBytes uint64
	// Positively measured subtotal from an incomplete group proof; not current aggregate.
	ObservedPartialRSSMax uint64
	MaxExitSnapshotAge    time.Duration
	// Monotonic fresh proofs/removals; events are timing hints only.
	MonotonicProofSamples   uint64
	MonotonicRemovedMembers uint64
	ExitEventSamples        uint64
	// Coordination counts are not native identity, RSS or cleanup evidence.
	LifecycleFenceHeldSamples, LifecycleFenceBusySamples, LifecycleFenceErrorSamples uint64
	LifecycleFenceRequired, LifecycleFenceRemoved                                    bool
	// ReconciledDisappearances counts one full replacement sample after an
	// eligible non-anchor disappearance. The discarded initial subtotal is
	// a sampled observed lower bound, not a complete group measurement.
	ReconciledDisappearances uint64
	// Additional bounded group enumerations in successful reconciliations
	// while an unobservable member was still listed.
	ReconciledMembershipWaits uint64
	ReconciledPartialRSSMax   uint64
	LastError                 string
	MaxInterval               time.Duration
	SamplingWall              time.Duration
	PeakMembers               int
	// Outer-owned direct-only lifecycle broker receipt. Combined RSS is
	// sampled group plus actual owning caller; partial charges are not a
	// measurement of current total RSS. Terminal samples require independent
	// exact-birth corroboration, not event/registry-only claims.
	BrokerOwned           bool
	BrokerUnsafe          bool
	BrokerFirstError      string
	BrokerSlots           int
	BrokerLaunched        uint64
	BrokerReaped          uint64
	BrokerTerminalSamples uint64
	BrokerPeakOwnerRSS    uint64
	BrokerPeakTotalRSS    uint64
	BrokerPeakPartialRSS  uint64
	// Observation only; these numeric identities confer no signal authority.
	PeakMemberIDs []int
}

// PressureMonitoring records required normalized host observations separately
// from process RSS and from cleanup. AllNormal can be true only when every
// required sampled observation was known and normal.
type PressureMonitoring struct {
	Required                                  bool
	Samples, UnknownSamples, NonNormalSamples uint64
	AllNormal                                 bool
	LastDiagnostic                            string
}

type Report struct {
	Done           bool
	Cleanup        Cleanup
	Reason         string
	SignalError    string
	ExitCode       int // -1 if not established
	RootPID        int // observation only
	Reaped         bool
	Stdout, Stderr Stream
	Monitoring     Monitoring
	Pressure       PressureMonitoring
	Elapsed        time.Duration
}

func (r Report) Owned() Report {
	r.Stdout.Prefix = append([]byte(nil), r.Stdout.Prefix...)
	r.Stderr.Prefix = append([]byte(nil), r.Stderr.Prefix...)
	r.Monitoring.PeakMemberIDs = append([]int(nil), r.Monitoring.PeakMemberIDs...)
	r.Monitoring.PeakRSSMemberIDs = append([]int(nil), r.Monitoring.PeakRSSMemberIDs...)
	return r
}

type Handle interface {
	// Wait returns an unresolved observation on independent cutoff. Cancel or
	// a subsequent Wait can collect cleanup; timeout never implies completion.
	Wait(context.Context) Report
	Cancel(context.Context) Report
}

type Runner interface {
	Start(context.Context, string) (Handle, error)
}
