// Package runner defines the consumer-facing, platform-neutral process boundary.
// A process report is an observation, never proof of a design mismatch.
package runner

import (
	"context"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

const (
	MaxExecutableBytes = 256 << 20
	MaxStagedBytes     = 64 << 20
	MaxStagedFiles     = 256
	MaxCaptureBytes    = 1 << 20 // each independent stream
	MaxGroupMembers    = 256
	MaxMonitorInterval = 100 * time.Millisecond
	CleanupAllowance   = 500 * time.Millisecond
	TerminationGrace   = 200 * time.Millisecond
)

// Profile is supplied only by trusted composition; untrusted requests select a
// previously registered profile, not a native command, arguments or environment.
type Profile struct {
	Executable       string
	ExecutableSHA256 string
	StagedInputs     []StagedInput
	Args             []string
	Environment      []string
	Directory        string
	CaptureBytes     int
	MonitorInterval  time.Duration
	MaxRSSBytes      uint64
}

// StagedInput binds one read-only direct-basename fixture input. Original
// hierarchy/source/dependency closure is still validated above this boundary.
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

func (s StagedInput) Validate() error {
	if len(s.Name) == 0 || len(s.Name) > 255 || s.Name == "." || s.Name == ".." ||
		strings.ContainsAny(s.Name, "/\\\x00") || s.Bytes < 0 || s.Bytes > MaxStagedBytes || !validDigest(s.SHA256) {
		return fmt.Errorf("runner: invalid staged input identity")
	}
	return nil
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
	if len(p.StagedInputs) > MaxStagedFiles {
		return fmt.Errorf("runner: staged file count exceeded")
	}
	stagedNames := make(map[string]bool, len(p.StagedInputs))
	var stagedBytes int64
	for _, s := range p.StagedInputs {
		if err := s.Validate(); err != nil {
			return err
		}
		if stagedNames[s.Name] || s.Bytes > MaxStagedBytes-stagedBytes {
			return fmt.Errorf("runner: staged input repeated or bound exceeded")
		}
		stagedNames[s.Name] = true
		stagedBytes += s.Bytes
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
	Known          bool
	PeakRSSBytes   uint64
	Samples        uint64
	UnknownSamples uint64
	LastError      string
	MaxInterval    time.Duration
	SamplingWall   time.Duration
	PeakMembers    int
	// Observation only; these numeric identities confer no signal authority.
	PeakMemberIDs []int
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
	Elapsed        time.Duration
}

func (r Report) Owned() Report {
	r.Stdout.Prefix = append([]byte(nil), r.Stdout.Prefix...)
	r.Stderr.Prefix = append([]byte(nil), r.Stderr.Prefix...)
	r.Monitoring.PeakMemberIDs = append([]int(nil), r.Monitoring.PeakMemberIDs...)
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
