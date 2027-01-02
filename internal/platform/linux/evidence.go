// Package linux provides a lower-component candidate for exclusive delegated
// cgroup-v2 workloads. Its accounting is kernel cgroup charge, not RSS.
// Application wiring and the independent admission/result authority are separate.
package linux

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	MaxWorkBytes     = 3 << 30
	MaxTasks         = 256
	MaxScopes        = 256
	MaxToolBytes     = 256 << 20
	CleanupAllowance = 500 * time.Millisecond
	TermGrace        = 200 * time.Millisecond
	KillVerify       = 200 * time.Millisecond
	MonitorInterval  = 100 * time.Millisecond
)

// cleanupCutoffs are fixed to the original cancellation clock. Neither a late
// KILL request nor promotion from scoped to aggregate stop renews verification.
func cleanupCutoffs(start time.Time) (grace, verify, overall time.Time) {
	return start.Add(TermGrace), start.Add(TermGrace + KillVerify), start.Add(CleanupAllowance)
}

// earliestTime treats zero as an absent clock, never as an elapsed deadline.
func earliestTime(clocks ...time.Time) (first time.Time) {
	for _, t := range clocks {
		if !t.IsZero() && (first.IsZero() || t.Before(first)) {
			first = t
		}
	}
	return first
}

// cleanupStart cannot grant a new interval after an earlier known cutoff,
// including a cutoff discovered after it elapsed or during promotion.
func cleanupStart(now, requested time.Time, clocks ...time.Time) time.Time {
	return earliestTime(append([]time.Time{now, requested}, clocks...)...)
}

type Ceiling struct {
	Bytes     uint64
	Unlimited bool
}

func ceiling(s string) (Ceiling, error) {
	s = strings.TrimSpace(s)
	if s == "max" {
		return Ceiling{Unlimited: true}, nil
	}
	v, err := uintText(s)
	return Ceiling{Bytes: v}, err
}

func uintText(s string) (uint64, error) {
	if s == "" || strings.IndexFunc(s, func(r rune) bool { return r < '0' || r > '9' }) != -1 {
		return 0, fmt.Errorf("invalid unsigned counter %q", s)
	}
	return strconv.ParseUint(s, 10, 64)
}

func pairs(s string, required ...string) (map[string]uint64, error) {
	m := make(map[string]uint64)
	for _, line := range strings.Split(strings.TrimSpace(s), "\n") {
		words := strings.Fields(line)
		if len(words) != 2 {
			return nil, fmt.Errorf("malformed counter record")
		}
		if _, duplicate := m[words[0]]; duplicate {
			return nil, fmt.Errorf("duplicate counter %q", words[0])
		}
		v, err := uintText(words[1])
		if err != nil {
			return nil, err
		}
		m[words[0]] = v
	}
	for _, name := range required {
		if _, ok := m[name]; !ok {
			return nil, fmt.Errorf("missing counter %q", name)
		}
	}
	return m, nil
}

func increase(before, after map[string]uint64) (bool, error) {
	if len(before) != len(after) {
		return false, fmt.Errorf("counter set changed")
	}
	changed := false
	for key, prior := range before {
		now, present := after[key]
		if !present || now < prior {
			return false, fmt.Errorf("counter reset or absent: %s", key)
		}
		changed = changed || now > prior
	}
	return changed, nil
}

type PressureLine struct {
	Avg10, Avg60, Avg300 float64
	TotalUS              uint64
}

type Pressure struct {
	Some, Full     PressureLine
	At             time.Time
	AvailableBytes uint64
}

func parsePSI(text string) (some, full PressureLine, err error) {
	known := map[string]PressureLine{}
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		parts := strings.Fields(line)
		if len(parts) != 5 || (parts[0] != "some" && parts[0] != "full") {
			return some, full, fmt.Errorf("malformed memory PSI record")
		}
		if _, dup := known[parts[0]]; dup {
			return some, full, fmt.Errorf("duplicate PSI line")
		}
		var p PressureLine
		for i, key := range []string{"avg10", "avg60", "avg300", "total"} {
			val, ok := strings.CutPrefix(parts[i+1], key+"=")
			if !ok {
				return some, full, fmt.Errorf("missing PSI field %s", key)
			}
			if i == 3 {
				p.TotalUS, err = uintText(val)
			} else {
				var v float64
				v, err = strconv.ParseFloat(val, 64)
				if err == nil && (math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 100) {
					err = fmt.Errorf("invalid PSI average")
				}
				switch i {
				case 0:
					p.Avg10 = v
				case 1:
					p.Avg60 = v
				case 2:
					p.Avg300 = v
				}
			}
			if err != nil {
				return some, full, err
			}
		}
		known[parts[0]] = p
	}
	if len(known) != 2 {
		return some, full, fmt.Errorf("missing PSI line")
	}
	return known["some"], known["full"], nil
}

func available(text string) (uint64, error) {
	found := false
	var out uint64
	for _, line := range strings.Split(text, "\n") {
		parts := strings.Fields(line)
		if len(parts) == 0 || parts[0] != "MemAvailable:" {
			continue
		}
		if found || len(parts) != 3 || parts[2] != "kB" {
			return 0, fmt.Errorf("malformed MemAvailable")
		}
		v, err := uintText(parts[1])
		if err != nil || v > math.MaxUint64/1024 {
			return 0, fmt.Errorf("invalid MemAvailable")
		}
		out, found = v*1024, true
	}
	if !found {
		return 0, fmt.Errorf("MemAvailable absent")
	}
	return out, nil
}

// Normal uses the reviewed initial host-visible Linux pressure screen; these
// values are not physical-fit ratings or macOS pressure equivalents.
func (p Pressure) Normal(previous Pressure, uncharged uint64) error {
	elapsed := p.At.Sub(previous.At)
	if previous.At.IsZero() || elapsed <= 0 || elapsed > MonitorInterval ||
		p.Some.TotalUS < previous.Some.TotalUS || p.Full.TotalUS < previous.Full.TotalUS {
		return fmt.Errorf("incomplete, stale or reset host PSI baseline")
	}
	if uncharged > math.MaxUint64-(1<<30) || p.AvailableBytes < uncharged+(1<<30) ||
		p.Some.Avg10 > 1 || p.Full.Avg10 > .1 ||
		float64(p.Some.TotalUS-previous.Some.TotalUS) > .05*float64(elapsed.Microseconds()) ||
		float64(p.Full.TotalUS-previous.Full.TotalUS) > .01*float64(elapsed.Microseconds()) {
		return fmt.Errorf("host memory pressure screen breached")
	}
	return nil
}

type Limits struct {
	MemoryMax, MemoryHigh, Tasks uint64
}

func (l Limits) valid(max uint64) bool {
	return l.MemoryMax > 0 && l.MemoryMax <= max && l.MemoryHigh > 0 &&
		l.MemoryHigh <= l.MemoryMax && l.Tasks > 0 && l.Tasks <= MaxTasks
}

type Counters struct {
	Current, Peak, Tasks, Swap                             uint64
	High, Max, TasksMax, SwapMax                           Ceiling
	Populated, OOMGroup                                    bool
	LocalMemory, LocalTasks, HierarchicalTasks, SwapEvents map[string]uint64
}
