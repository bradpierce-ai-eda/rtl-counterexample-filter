//go:build linux && (amd64 || arm64)

package linux

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/resourceguard"
)

const mountPath = "/sys/fs/cgroup"
const maxControlRead = 64 << 10

type Config struct {
	DelegatedRoot string
	Work          Limits
	Profile       FixtureProfile
}
type Role uint8

const (
	Coordinator Role = iota + 1
	Slot
	Worker
	Tool
)

type Domain struct {
	mu       sync.Mutex
	guard    *resourceguard.Guard
	profile  FixtureProfile
	pressure Pressure
	uPolicy  UPressurePolicy
	uLast    UPressureVerdict
	// Qualification-only bounded trace, nil outside the native receiving harness.
	uTrace []UPressureVerdict
	// Qualification-only V recorder, independent of U authority.
	vTrace                *vRecorder
	outer                 OuterEvidence
	domainPeak, outerPeak uint64
	ancestorCurrent       map[string]Counters
	faultAt               time.Time
	cleaning              bool
	ancestors             map[string]Counters
	root, mount           *os.Root
	rel                   string
	rootFD                *os.File
	supervisorFD          *os.File
	ancestorFDs           map[string]*os.File
	controlScratch        [maxControlRead + 1]byte
	scopes                map[string]*Scope
	work                  *Scope
	unsafe                error
}
type Scope struct {
	killFD                *os.File
	killUsed              bool
	d                     *Domain
	path                  string
	role                  Role
	limits                Limits
	fd                    *os.File
	baseline              Counters
	interior, cancelled   bool
	reserved, held, fault bool
	localFaultAt          time.Time
	cutoff                time.Time // immutable launch lease, may only tighten
	child                 *Child
}

func read(r *os.Root, p string) (string, error) {
	f, e := r.Open(p)
	if e != nil {
		return "", e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, maxControlRead+1))
	if e != nil {
		return "", e
	}
	if len(b) > maxControlRead {
		return "", fmt.Errorf("oversized control %s", p)
	}
	return strings.TrimSpace(string(b)), nil
}
func write(r *os.Root, p, s string) error {
	f, e := r.OpenFile(p, os.O_WRONLY, 0)
	if e != nil {
		return e
	}
	n, e := io.WriteString(f, s)
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if n != len(s) {
		return io.ErrShortWrite
	}
	return closeErr
}
func numerical(r *os.Root, p string) (uint64, error) {
	s, e := read(r, p)
	if e != nil {
		return 0, e
	}
	return uintText(s)
}
func controlCeiling(r *os.Root, p string) (Ceiling, error) {
	s, e := read(r, p)
	if e != nil {
		return Ceiling{}, e
	}
	return ceiling(s)
}
func counters(r *os.Root, p string) (Counters, error) {
	return countersFrom(func(name string) (string, error) { return read(r, filepath.Join(p, name)) })
}
func countersFrom(readControl func(string) (string, error)) (c Counters, e error) {
	numerical := func(name string) (uint64, error) {
		raw, e := readControl(name)
		if e != nil {
			return 0, e
		}
		return uintText(raw)
	}
	controlCeiling := func(name string) (Ceiling, error) {
		raw, e := readControl(name)
		if e != nil {
			return Ceiling{}, e
		}
		return ceiling(raw)
	}
	for _, a := range []struct {
		name string
		v    *uint64
	}{{"memory.current", &c.Current}, {"memory.peak", &c.Peak}, {"pids.current", &c.Tasks}, {"memory.swap.current", &c.Swap}} {
		if *a.v, e = numerical(a.name); e != nil {
			return c, e
		}
	}
	for _, a := range []struct {
		name string
		v    *Ceiling
	}{{"memory.high", &c.High}, {"memory.max", &c.Max}, {"pids.max", &c.TasksMax}, {"memory.swap.max", &c.SwapMax}} {
		if *a.v, e = controlCeiling(a.name); e != nil {
			return c, e
		}
	}
	for _, a := range []struct {
		name string
		keys []string
		v    *map[string]uint64
	}{
		{"memory.events.local", []string{"low", "high", "max", "oom", "oom_kill", "oom_group_kill"}, &c.LocalMemory},
		{"pids.events.local", []string{"max"}, &c.LocalTasks}, {"pids.events", []string{"max"}, &c.HierarchicalTasks},
		{"memory.swap.events", []string{"high", "max", "fail"}, &c.SwapEvents},
	} {
		raw, err := readControl(a.name)
		if err != nil {
			return c, err
		}
		if *a.v, e = pairs(raw, a.keys...); e != nil {
			return c, e
		}
	}
	raw, e := readControl("cgroup.events")
	if e != nil {
		return c, e
	}
	ev, e := pairs(raw, "populated")
	if e != nil || ev["populated"] > 1 {
		return c, fmt.Errorf("invalid populated: %v", e)
	}
	c.Populated = ev["populated"] == 1
	group, e := numerical("memory.oom.group")
	if e != nil || group > 1 {
		return c, fmt.Errorf("invalid OOM group: %v", e)
	}
	c.OOMGroup = group == 1
	return c, nil
}
func pidList(r *os.Root, p string) ([]int, error) {
	return pidListFrom(func(name string) (string, error) { return read(r, filepath.Join(p, name)) })
}
func pidListFrom(readControl func(string) (string, error)) ([]int, error) {
	raw, e := readControl("cgroup.procs")
	if e != nil {
		return nil, e
	}
	fields := strings.Fields(raw)
	if len(fields) > MaxTasks {
		return nil, fmt.Errorf("too many processes")
	}
	out := make([]int, 0, len(fields))
	seen := map[int]bool{}
	for _, s := range fields {
		n, e := uintText(s)
		if e != nil || n == 0 || n > 1<<31-1 || seen[int(n)] {
			return nil, fmt.Errorf("invalid process membership")
		}
		seen[int(n)] = true
		out = append(out, int(n))
	}
	return out, nil
}
func same(r *os.Root, p string, f *os.File) error {
	if r == nil || f == nil {
		return fmt.Errorf("missing bound directory")
	}
	a, e := r.Lstat(p)
	if e != nil {
		return e
	}
	b, e := f.Stat()
	if e != nil {
		return e
	}
	if !a.IsDir() || !os.SameFile(a, b) {
		return fmt.Errorf("domain identity changed")
	}
	return nil
}
func checkFS(f *os.File) error {
	var st syscall.Statfs_t
	if e := syscall.Fstatfs(int(f.Fd()), &st); e != nil {
		return e
	}
	if st.Type != 0x63677270 {
		return fmt.Errorf("not cgroup2")
	}
	return nil
}
func controllerSet(raw string) bool {
	memory, pids := false, false
	for _, v := range strings.Fields(raw) {
		memory = memory || v == "memory"
		pids = pids || v == "pids"
	}
	return memory && pids
}
func processPath(pid int) (string, error) {
	raw, e := os.ReadFile(fmt.Sprintf("/proc/%d/cgroup", pid))
	if e != nil {
		return "", e
	}
	path, ok := strings.CutPrefix(strings.TrimSpace(string(raw)), "0::/")
	if !ok || strings.Contains(path, "\n") || filepath.Clean("/"+path) != "/"+path {
		return "", fmt.Errorf("not exact unified membership")
	}
	return path, nil
}

// Open accepts only a fresh provider-delegated exclusive D already containing
// the caller in D/supervisor. No ancestor writes, migration, fallback or sudo.
func Open(c Config) (*Domain, error) {
	if c.Profile.ID == "" || c.Profile.HeadroomBytes == 0 || !time.Now().Before(c.Profile.Cutoff) || !c.Work.valid(MaxWorkBytes) || filepath.Clean(c.DelegatedRoot) != c.DelegatedRoot || !strings.HasPrefix(c.DelegatedRoot, mountPath+"/") {
		return nil, fmt.Errorf("NOT_RUN: invalid delegated root or limits")
	}
	actual, e := filepath.EvalSymlinks(c.DelegatedRoot)
	if e != nil || actual != c.DelegatedRoot {
		return nil, fmt.Errorf("NOT_RUN: noncanonical/unavailable root")
	}
	rel := strings.TrimPrefix(actual, mountPath+"/")
	own, e := processPath(os.Getpid())
	if e != nil || own != filepath.Join(rel, "supervisor") {
		return nil, fmt.Errorf("NOT_RUN: caller not in exact delegated supervisor leaf")
	}
	root, e := os.OpenRoot(actual)
	if e != nil {
		return nil, e
	}
	d := &Domain{root: root, rel: rel, scopes: map[string]*Scope{}, ancestors: map[string]Counters{}}
	success := false
	defer func() {
		if !success {
			d.closeObservationSources()
			if d.rootFD != nil {
				d.rootFD.Close()
			}
			if d.mount != nil {
				d.mount.Close()
			}
			root.Close()
		}
	}()
	if d.mount, e = os.OpenRoot(mountPath); e != nil {
		return nil, e
	}
	if d.rootFD, e = root.Open("."); e != nil {
		return nil, e
	}
	if e = checkFS(d.rootFD); e != nil {
		return nil, e
	}
	if e = same(d.mount, rel, d.rootFD); e != nil {
		return nil, e
	}
	entries, e := os.ReadDir(actual)
	if e != nil {
		return nil, e
	}
	children := 0
	for _, entry := range entries {
		if entry.IsDir() {
			children++
			if entry.Name() != "supervisor" {
				return nil, fmt.Errorf("NOT_RUN: unexpected delegated child")
			}
		}
	}
	if children != 1 {
		return nil, fmt.Errorf("NOT_RUN: root not exclusive")
	}
	pids, e := pidList(root, ".")
	if e != nil || len(pids) != 0 {
		return nil, fmt.Errorf("NOT_RUN: root not empty")
	}
	pids, e = pidList(root, "supervisor")
	if e != nil || len(pids) != 1 || pids[0] != os.Getpid() {
		return nil, fmt.Errorf("NOT_RUN: supervisor not exclusive")
	}
	for _, file := range []string{"cgroup.controllers", "cgroup.subtree_control"} {
		raw, e := read(root, file)
		if e != nil || !controllerSet(raw) {
			return nil, fmt.Errorf("NOT_RUN: memory/pids delegation absent: %s", file)
		}
	}
	kind, e := read(root, "cgroup.type")
	if e != nil || kind != "domain" {
		return nil, fmt.Errorf("NOT_RUN: provider not a domain")
	}
	if _, e = counters(root, "."); e != nil {
		return nil, fmt.Errorf("NOT_RUN: required counters: %w", e)
	}
	if e = d.bindObservationSources(); e != nil {
		return nil, fmt.Errorf("NOT_RUN: observation source binding: %w", e)
	}
	if e = d.checkAncestors(c.Work); e != nil {
		return nil, fmt.Errorf("NOT_RUN: ancestor limits: %w", e)
	}
	for p := d.rel; p != "."; p = filepath.Dir(p) {
		a, e := d.countersBound(d.ancestorFDs[p])
		if e == nil {
			e = same(d.mount, p, d.ancestorFDs[p])
		}
		if e != nil {
			return nil, fmt.Errorf("NOT_RUN: ancestor accounting: %w", e)
		}
		d.ancestors[p] = a
	}
	if d.work, e = d.create("work", 0, c.Work, true); e != nil {
		return nil, fmt.Errorf("NOT_RUN: fresh work controls: %w", e)
	}
	if e = d.initAdmission(c); e != nil {
		d.work.fd.Close()
		d.work.killFD.Close()
		return nil, e
	}
	success = true
	return d, nil
}
func (d *Domain) checkAncestors(l Limits) error {
	for p := d.rel; p != "."; p = filepath.Dir(p) {
		f := d.ancestorFDs[p]
		if e := same(d.mount, p, f); e != nil {
			return e
		}
		readControl := d.boundReader(f)
		raw, e := readControl("memory.current")
		if e != nil {
			return e
		}
		mem, e := uintText(raw)
		if e != nil {
			return e
		}
		raw, e = readControl("pids.current")
		if e != nil {
			return e
		}
		tasks, e := uintText(raw)
		if e != nil {
			return e
		}
		for _, v := range []struct {
			name               string
			current, requested uint64
		}{{"memory.max", mem, l.MemoryMax}, {"memory.high", mem, l.MemoryMax}, {"pids.max", tasks, l.Tasks}} {
			raw, e := readControl(v.name)
			if e != nil {
				return e
			}
			c, e := ceiling(raw)
			if e != nil {
				return e
			}
			if !c.Unlimited && (v.current > c.Bytes || v.requested > c.Bytes-v.current) {
				return fmt.Errorf("insufficient ancestor %s", v.name)
			}
		}
		if e := same(d.mount, p, f); e != nil {
			return e
		}
	}
	return nil
}
func exactLimits(c Counters, l Limits, group bool) bool {
	return c.Max == (Ceiling{Bytes: l.MemoryMax}) && c.High == (Ceiling{Bytes: l.MemoryHigh}) && c.TasksMax == (Ceiling{Bytes: l.Tasks}) && c.SwapMax == (Ceiling{}) && c.Swap == 0 && c.OOMGroup == group
}
func (d *Domain) create(path string, role Role, l Limits, interior bool) (*Scope, error) {
	if e := d.root.Mkdir(path, 0700); e != nil {
		return nil, e
	}
	fd, e := d.root.Open(path)
	if e != nil {
		return nil, e
	}
	keep := false
	defer func() {
		if !keep {
			fd.Close()
		}
	}()
	if e = checkFS(fd); e != nil {
		return nil, e
	}
	if e = same(d.root, path, fd); e != nil {
		return nil, e
	}
	group := "0"
	if role == Slot || role == Tool {
		group = "1"
	}
	for _, v := range []struct{ name, value string }{{"memory.max", fmt.Sprint(l.MemoryMax)}, {"memory.high", fmt.Sprint(l.MemoryHigh)}, {"memory.swap.max", "0"}, {"pids.max", fmt.Sprint(l.Tasks)}, {"memory.oom.group", group}} {
		if e = write(d.root, filepath.Join(path, v.name), v.value); e != nil {
			return nil, e
		}
	}
	if interior {
		if e = write(d.root, filepath.Join(path, "cgroup.subtree_control"), "+memory +pids"); e != nil {
			return nil, e
		}
	}
	kind, e := read(d.root, filepath.Join(path, "cgroup.type"))
	if e != nil || kind != "domain" {
		return nil, fmt.Errorf("not domain")
	}
	kill, e := d.root.OpenFile(filepath.Join(path, "cgroup.kill"), os.O_WRONLY, 0)
	if e != nil {
		return nil, e
	}
	defer func() {
		if !keep {
			kill.Close()
		}
	}()
	c, e := d.countersBound(fd)
	if e == nil {
		e = same(d.root, path, fd)
	}
	if e != nil {
		return nil, e
	}
	if !exactLimits(c, l, group == "1") || c.Populated || c.Tasks != 0 {
		return nil, fmt.Errorf("fresh control read-back mismatch")
	}
	s := &Scope{d: d, path: path, role: role, limits: l, fd: fd, killFD: kill, baseline: c, interior: interior}
	d.scopes[path] = s
	keep = true
	return s, nil
}
func (d *Domain) fail(e error) error {
	return d.failAt(e, time.Now())
}
func (d *Domain) failAt(e error, known time.Time) error {
	// No aggregate promotion during an outstanding pressure incident gets a
	// new cancellation clock. Scope-only cancellation retains its own clock.
	if d.uLast.Embargo {
		known = earliestTime(known, d.uLast.IncidentStart)
	}
	d.faultAt = cleanupStart(time.Now(), known, d.faultAt, d.profile.Cutoff)
	if d.unsafe == nil {
		d.unsafe = e
		if d.guard != nil {
			d.guard.Fail(e.Error())
		}
	}
	return e
}
func validName(name string) bool {
	if len(name) == 0 || len(name) > 64 {
		return false
	}
	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
			return false
		}
	}
	return true
}

// NewScope retains a leaf commitment before payload birth. Serialize native
// admission, scope mutation and launch under the same outer lock. Never reuse names.
func (d *Domain) NewScope(parent *Scope, name string, role Role, l Limits) (*Scope, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if e := d.embargoRefusalLocked(); e != nil {
		return nil, e
	}
	if d.unsafe != nil || d.cleaning || len(d.scopes) >= MaxScopes || !validName(name) {
		return nil, fmt.Errorf("scope creation frozen")
	}
	if parent == nil {
		parent = d.work
	}
	if parent.d != d || d.scopes[parent.path] != parent || !parent.interior || parent.cancelled || !l.valid(parent.limits.MemoryMax) || l.Tasks > parent.limits.Tasks {
		return nil, fmt.Errorf("invalid parent/profile")
	}
	if parent == d.work && role != Coordinator && role != Slot || parent != d.work && (parent.role != Slot || role != Worker && role != Tool) || role == Tool && l.MemoryMax > MaxToolBytes {
		return nil, fmt.Errorf("invalid role/topology")
	}
	path := filepath.Join(parent.path, name)
	if d.scopes[path] != nil {
		return nil, fmt.Errorf("scope names cannot be reused")
	}
	if _, e := d.observeLocked(vContextReserve); e != nil {
		return nil, e
	}
	commits := d.commitments()
	tasks := d.launchCommitments()
	if role != Slot {
		if parent != d.work {
			localBytes, localTasks := l.MemoryMax, l.Tasks
			for _, sibling := range d.scopes {
				if sibling.reserved && filepath.Dir(sibling.path) == parent.path {
					localBytes += sibling.limits.MemoryMax
					localTasks += sibling.limits.Tasks
				}
			}
			if localBytes > parent.limits.MemoryMax || localTasks > parent.limits.Tasks {
				return nil, fmt.Errorf("slot commitment envelope exceeded")
			}
		}
		commits[path] = l.MemoryMax
		tasks += l.Tasks
	}
	reserved, e := committedBytes(commits, 0)
	if e != nil || reserved > d.work.limits.MemoryMax || tasks > d.work.limits.Tasks {
		return nil, fmt.Errorf("work commitment envelope exceeded")
	}
	if e = d.admit(commits, tasks); e != nil {
		return nil, e
	}
	if e := same(d.root, parent.path, parent.fd); e != nil {
		return nil, d.fail(e)
	}
	s, e := d.create(filepath.Join(parent.path, name), role, l, role == Slot)
	if e != nil {
		return nil, d.fail(e)
	}
	s.reserved = role != Slot
	return s, nil
}

type ScopeEvidence struct {
	Path       string
	Role       Role
	Counters   Counters
	LocalEvent bool
	// Controller events since scope creation, not PSI stall duration.
	// Both operands come from the already-bound scope baseline and read.
	LocalHigh LocalHighEvidence
	PIDs      []int
}
type LocalHighEvidence struct {
	Prior, Current uint64
	Known          bool
}
type Evidence struct {
	Started, Finished time.Time
	Stage             string
	// Native reads and source-identity rechecks all succeeded. This is
	// not a successful resource proof or a host-normal authorization.
	NativeComplete                             bool
	NativeElapsed, OuterElapsed, PolicyElapsed time.Duration
	AncestorCount                              int
	Inclusive                                  Counters
	Scopes                                     []ScopeEvidence
	Pressure                                   Pressure
	PSIReadStart, PSIReadEnd                   time.Time
	U                                          UPressureVerdict
	Outer                                      OuterEvidence
	BudgetBytes                                uint64
	Guard                                      resourceguard.State
}

func hostPressure() (p Pressure, psiStart, psiEnd time.Time, e error) {
	psiStart = time.Now()
	raw, e := os.ReadFile("/proc/pressure/memory")
	psiEnd = time.Now()
	if e != nil {
		return p, psiStart, psiEnd, e
	}
	p.Some, p.Full, e = parsePSI(string(raw))
	if e != nil {
		return p, psiStart, psiEnd, e
	}
	raw, e = os.ReadFile("/proc/meminfo")
	if e != nil {
		return p, psiStart, psiEnd, e
	}
	p.AvailableBytes, e = available(string(raw))
	p.At = time.Now()
	return p, psiStart, psiEnd, e
}

// observeNative produces factual hierarchical charge and local fault signals.
// Inclusive is the D counter (supervisor and retired charges included); do not
// sum it with scopes. Missing/changed sources latch aggregate unsafe.
func (d *Domain) Observe() (Evidence, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.observeLocked(vContextObserve)
}
func (d *Domain) observeNative(ctx vContext) (out Evidence, err error) {
	out.Started = time.Now()
	d.vTrace.begin(out.Started, ctx, len(d.uTrace))
	defer func() {
		out.Finished = time.Now()
		out.NativeElapsed = out.Finished.Sub(out.Started)
		if err == nil {
			d.vTrace.phase(vPhaseOuter, out.Finished)
		}
		if err != nil {
			if d.vTrace != nil && d.vTrace.v2Enabled && !d.vTrace.v2FaultAt.IsZero() {
				// Earliest diagnostic/source refusal before any additional
				// pin-unwind work. Keep the actual elapsed endpoint above.
				d.failAt(err, d.vTrace.v2FaultAt)
			} else {
				d.fail(err)
			}
		}
	}()
	out.Stage = "provider identity"
	if d.unsafe != nil {
		return out, d.unsafe
	}
	if err = d.observeSame(d.mount, d.rel, d.rootFD); err != nil {
		return out, err
	}
	own, e := d.observeProcessPath(os.Getpid())
	if e != nil || own != filepath.Join(d.rel, "supervisor") {
		return out, fmt.Errorf("supervisor ownership changed")
	}
	if d.vTrace != nil {
		d.vTrace.phase(vPhaseRoster, time.Now())
	}
	out.Stage = "provider/supervisor roster"
	if e := d.observeSame(d.root, "supervisor", d.supervisorFD); e != nil {
		return out, e
	}
	pids, e := d.observePIDs(d.rootFD)
	if e != nil || len(pids) != 0 {
		return out, fmt.Errorf("unowned root members")
	}
	pids, e = d.observePIDs(d.supervisorFD)
	if e != nil || len(pids) != 1 || pids[0] != os.Getpid() {
		return out, fmt.Errorf("unowned supervisor members")
	}
	for _, source := range []struct {
		path string
		dir  *os.File
	}{{".", d.rootFD}, {"supervisor", d.supervisorFD}} {
		path := source.path
		entries, e := d.observeEntries(source.dir)
		if e != nil {
			return out, e
		}
		for _, entry := range entries {
			if entry.IsDir() && (path != "." || (entry.Name() != "work" && entry.Name() != "supervisor")) {
				return out, fmt.Errorf("unowned delegated domain")
			}
		}
	}
	if d.vTrace != nil {
		d.vTrace.phase(vPhaseInclusive, time.Now())
	}
	out.Stage = "provider counters"
	if out.Inclusive, err = d.countersBound(d.rootFD); err != nil {
		return out, err
	}
	if d.vTrace != nil {
		d.vTrace.phase(vPhaseAncestors, time.Now())
	}
	out.Stage = "ancestor counters"
	d.ancestorCurrent = map[string]Counters{}
	for path, prior := range d.ancestors {
		d.vTrace.count(vCountAncestor, 1)
		c := out.Inclusive
		if path != d.rel {
			var e error
			if e = d.observeSame(d.mount, path, d.ancestorFDs[path]); e != nil {
				return out, e
			}
			c, e = d.countersBound(d.ancestorFDs[path])
			if e != nil {
				return out, e
			}
		}
		d.ancestorCurrent[path] = c
		out.AncestorCount++
		if c.Max != prior.Max || c.High != prior.High || c.TasksMax != prior.TasksMax || c.SwapMax != prior.SwapMax || c.OOMGroup != prior.OOMGroup ||
			(!c.Max.Unlimited && c.Current > c.Max.Bytes) || (!c.High.Unlimited && c.Current > c.High.Bytes) || (!c.TasksMax.Unlimited && c.Tasks > c.TasksMax.Bytes) ||
			(!c.SwapMax.Unlimited && c.Swap > c.SwapMax.Bytes) || c.Peak < prior.Peak {
			return out, fmt.Errorf("ancestor controller/charge changed unsafely: %s", path)
		}
		for _, pair := range [][2]map[string]uint64{{prior.LocalMemory, c.LocalMemory}, {prior.LocalTasks, c.LocalTasks}, {prior.SwapEvents, c.SwapEvents}} {
			changed, e := increase(pair[0], pair[1])
			if e != nil {
				return out, e
			}
			if changed {
				return out, fmt.Errorf("ancestor local event: %s", path)
			}
		}
	}
	if d.vTrace != nil {
		d.vTrace.phase(vPhaseScopes, time.Now())
	}
	out.Stage = "scope topology/counters/membership"
	if d.vTrace != nil && d.vTrace.v2Enabled {
		// Qualification only. Both pin/clock overhead and any early-refusal
		// unlock stay inside the existing complete native proof. The defer
		// runs before the outer refusal/elapsed stamp; after a normal scope
		// end it is an idempotent no-op.
		defer func() {
			if err != nil && d.vTrace.current.V2.Flags&v2Pin != 0 && d.vTrace.current.V2.Flags&v2Unlocked == 0 {
				d.vTrace.noteV2Fault()
			}
			v2ScopeAbort(d.vTrace)
		}()
		if err = v2ScopeBegin(d.vTrace); err != nil {
			return out, err
		}
	}
	for path, s := range d.scopes {
		d.vTrace.count(vCountScope, 1)
		if d.vTrace != nil {
			d.vTrace.scopeBegin(uint16(len(out.Scopes)+1), uint8(s.role), time.Now())
		}
		if err = d.observeSame(d.root, path, s.fd); err != nil {
			return out, err
		}
		entries, e := d.observeEntries(s.fd)
		if e != nil {
			return out, e
		}
		for _, entry := range entries {
			if entry.IsDir() && d.scopes[filepath.Join(path, entry.Name())] == nil {
				return out, fmt.Errorf("unexpected cgroup descendant")
			}
		}
		c, e := d.countersBound(s.fd)
		if e != nil {
			return out, e
		}
		if !exactLimits(c, s.limits, s.role == Slot || s.role == Tool) || c.Peak < s.baseline.Peak || c.Peak < c.Current {
			return out, fmt.Errorf("scope limits changed: %s", path)
		}
		pids, e := d.observePIDs(s.fd)
		if e != nil {
			return out, e
		}
		if len(pids) > 0 && (s.interior || s.child == nil) {
			return out, fmt.Errorf("unowned process membership: %s", path)
		}
		if s.child != nil {
			if s.child.captureOverflow.Load() {
				return out, fmt.Errorf("live capture limit exceeded: %s", s.path)
			}
			d.vTrace.count(vCountMembership, 1)
			if e = s.child.checkMembership(pids); e != nil {
				d.vTrace.count(vCountError, 1)
				return out, e
			}
		}
		event := false
		for _, pair := range [][2]map[string]uint64{{s.baseline.LocalMemory, c.LocalMemory}, {s.baseline.LocalTasks, c.LocalTasks}, {s.baseline.SwapEvents, c.SwapEvents}} {
			changed, e := increase(pair[0], pair[1])
			if e != nil {
				return out, e
			}
			event = event || changed
		}
		priorHigh, priorKnown := s.baseline.LocalMemory["high"]
		currentHigh, currentKnown := c.LocalMemory["high"]
		out.Scopes = append(out.Scopes, ScopeEvidence{Path: path, Role: s.role, Counters: c, LocalEvent: event || c.Current > s.limits.MemoryMax || c.Peak > s.limits.MemoryMax || c.Tasks > s.limits.Tasks,
			LocalHigh: LocalHighEvidence{Prior: priorHigh, Current: currentHigh, Known: priorKnown && currentKnown && currentHigh >= priorHigh}, PIDs: pids})
		if d.vTrace != nil {
			d.vTrace.scopeEnd(time.Now())
		}
	}
	if d.vTrace != nil && d.vTrace.v2Enabled {
		if err = v2ScopeEnd(d.vTrace); err != nil {
			return out, err
		}
	}
	if d.vTrace != nil {
		d.vTrace.phase(vPhaseHost, time.Now())
	}
	out.Stage = "host pressure"
	out.Pressure, out.PSIReadStart, out.PSIReadEnd, err = hostPressure()
	d.vTrace.psi(out.PSIReadStart, out.PSIReadEnd)
	if err != nil {
		d.vTrace.count(vCountError, 1)
	}
	if err != nil {
		// The snapshot did not finish the source recheck. Do not claim
		// either absence or presence of a localized event from partial data.
		return out, newHostPressureDiagnostic(err, out, len(d.scopes), true)
	}
	if d.vTrace != nil {
		d.vTrace.phase(vPhaseRecheck, time.Now())
	}
	out.Stage = "source identity recheck"
	if err = d.observeSame(d.mount, d.rel, d.rootFD); err != nil {
		return out, err
	}
	if err = d.observeSame(d.root, "supervisor", d.supervisorFD); err != nil {
		return out, err
	}
	for path, f := range d.ancestorFDs {
		if path != d.rel {
			if err = d.observeSame(d.mount, path, f); err != nil {
				return out, err
			}
		}
	}
	for path, s := range d.scopes {
		if err = d.observeSame(d.root, path, s.fd); err != nil {
			return out, err
		}
	}
	out.NativeComplete = true
	return out, nil
}
