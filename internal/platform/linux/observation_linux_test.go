//go:build linux && (amd64 || arm64)

package linux

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// Ordinary files exercise the bound transport independently. Actual cgroup
// controls are separately exercised by the unchanged delegated native matrix.
func TestBoundControlFreshReadAndRefusals(t *testing.T) {
	dirPath := t.TempDir()
	dir, err := os.Open(dirPath)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	scratch := make([]byte, maxControlRead+1)
	name := "control"
	path := filepath.Join(dirPath, name)
	write := func(raw string) {
		t.Helper()
		if e := os.WriteFile(path, []byte(raw), 0600); e != nil {
			t.Fatal(e)
		}
	}
	expect := func(want string) {
		t.Helper()
		got, e := readBoundControl(dir, name, scratch)
		if e != nil || got != want {
			t.Fatalf("fresh read length=%d want length=%d: %v", len(got), len(want), e)
		}
	}
	write("123456\n")
	expect("123456")
	write("7\n")
	expect("7") // not stale trailing bytes after a shorter fresh read
	write("")
	expect("") // actual EOF is a valid empty cgroup.procs representation
	write(strings.Repeat("x", maxControlRead))
	expect(strings.Repeat("x", maxControlRead))
	write(strings.Repeat("x", maxControlRead+1))
	if _, e := readBoundControl(dir, name, scratch); e == nil {
		t.Fatal("accepted oversized control")
	}
	if e := os.Remove(path); e != nil {
		t.Fatal(e)
	}
	if _, e := readBoundControl(dir, name, scratch); e == nil {
		t.Fatal("accepted deleted control")
	}
	if e := os.Symlink("/dev/null", path); e != nil {
		t.Fatal(e)
	}
	if _, e := readBoundControl(dir, name, scratch); e == nil {
		t.Fatal("followed symlink")
	}
	if e := os.Remove(path); e != nil {
		t.Fatal(e)
	}
	if e := syscall.Mkfifo(path, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := readBoundControl(dir, name, scratch); e == nil {
		t.Fatal("accepted FIFO")
	}
	if e := os.Remove(path); e != nil {
		t.Fatal(e)
	}
	if e := os.Mkdir(path, 0700); e != nil {
		t.Fatal(e)
	}
	if _, e := readBoundControl(dir, name, scratch); e == nil {
		t.Fatal("accepted directory")
	}
	for _, bad := range []string{"", ".", "..", "../control", "/control", "a/b", "a\x00b"} {
		if _, e := readBoundControl(dir, bad, scratch); e == nil {
			t.Fatalf("accepted bad component %q", bad)
		}
	}
	if _, e := readBoundControl(dir, name, scratch[:1]); e == nil {
		t.Fatal("accepted wrong-size scratch")
	}
}

func TestBoundDirectoryFreshRosterAndReplacement(t *testing.T) {
	base := t.TempDir()
	path := filepath.Join(base, "scope")
	if e := os.Mkdir(path, 0700); e != nil {
		t.Fatal(e)
	}
	root, e := os.OpenRoot(base)
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	dir, e := root.Open("scope")
	if e != nil {
		t.Fatal(e)
	}
	defer dir.Close()
	if e := same(root, "scope", dir); e != nil {
		t.Fatal(e)
	}
	children := func() int {
		t.Helper()
		es, e := entriesBound(dir)
		if e != nil {
			t.Fatal(e)
		}
		n := 0
		for _, entry := range es {
			if entry.IsDir() {
				n++
			}
		}
		return n
	}
	if n := children(); n != 0 {
		t.Fatalf("initial roster=%d", n)
	}
	if e := os.Mkdir(filepath.Join(path, "new"), 0700); e != nil {
		t.Fatal(e)
	}
	if n := children(); n != 1 {
		t.Fatalf("fresh roster=%d", n)
	}
	if e := os.Remove(filepath.Join(path, "new")); e != nil {
		t.Fatal(e)
	}
	if n := children(); n != 0 {
		t.Fatalf("cleared roster=%d", n)
	}
	if e := os.Rename(path, filepath.Join(base, "retired")); e != nil {
		t.Fatal(e)
	}
	if e := os.Mkdir(path, 0700); e != nil {
		t.Fatal(e)
	}
	if e := same(root, "scope", dir); e == nil {
		t.Fatal("replacement path accepted as the bound directory")
	}
}

func TestBoundCounterReaderRequiresEveryField(t *testing.T) {
	values := map[string]string{
		"memory.current": "12", "memory.peak": "20", "pids.current": "2", "memory.swap.current": "0",
		"memory.high": "100", "memory.max": "120", "pids.max": "10", "memory.swap.max": "0",
		"memory.events.local": "low 0\nhigh 2\nmax 0\noom 0\noom_kill 0\noom_group_kill 0",
		"pids.events.local":   "max 0", "pids.events": "max 1", "memory.swap.events": "high 0\nmax 0\nfail 0",
		"cgroup.events": "populated 1", "memory.oom.group": "1",
	}
	dirPath := t.TempDir()
	dir, e := os.Open(dirPath)
	if e != nil {
		t.Fatal(e)
	}
	defer dir.Close()
	for name, raw := range values {
		if e := os.WriteFile(filepath.Join(dirPath, name), []byte(raw), 0600); e != nil {
			t.Fatal(e)
		}
	}
	scratch := make([]byte, maxControlRead+1)
	reader := func(name string) (string, error) { return readBoundControl(dir, name, scratch) }
	c, e := countersFrom(reader)
	if e != nil || c.Current != 12 || c.Peak != 20 || c.Tasks != 2 || c.LocalMemory["high"] != 2 || c.HierarchicalTasks["max"] != 1 || !c.Populated || !c.OOMGroup {
		t.Fatalf("unexpected complete counters %+v %v", c, e)
	}
	for name, raw := range values {
		p := filepath.Join(dirPath, name)
		if e := os.Remove(p); e != nil {
			t.Fatal(e)
		}
		if _, e := countersFrom(reader); e == nil {
			t.Fatalf("accepted missing field %s", name)
		}
		if e := os.WriteFile(p, []byte("invalid"), 0600); e != nil {
			t.Fatal(e)
		}
		if _, e := countersFrom(reader); e == nil {
			t.Fatalf("accepted malformed field %s", name)
		}
		if e := os.WriteFile(p, []byte(raw), 0600); e != nil {
			t.Fatal(e)
		}
	}
}
