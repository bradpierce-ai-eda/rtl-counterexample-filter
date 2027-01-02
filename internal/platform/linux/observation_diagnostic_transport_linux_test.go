//go:build linux && (amd64 || arm64)

package linux

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Ordinary temporary files deliberately isolate the read-path accounting;
// no cgroup, delegation, child, control write or actual kernel pressure trial.
func TestVObservedBoundControlCountsActualCalls(t *testing.T) {
	path := t.TempDir()
	if err := os.WriteFile(filepath.Join(path, "value"), []byte("123\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "empty"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("value", filepath.Join(path, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "too-big"), []byte(strings.Repeat("x", maxControlRead+1)), 0600); err != nil {
		t.Fatal(err)
	}
	dir, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	scratch := make([]byte, maxControlRead+1)
	for _, tc := range []struct {
		name, want string
		fail       bool
		read, eof  uint32
	}{
		{"value", "123", false, 2, 1},
		{"empty", "", false, 1, 1},
		{"missing", "", true, 0, 0},
		{"link", "", true, 0, 0},
		{"../value", "", true, 0, 0},
		{"too-big", "", true, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			origin := time.Now()
			r := newVRecorder(origin)
			start := origin.Add(time.Millisecond)
			r.begin(start, vContextObserve, 0)
			got, e := readBoundControlObserved(dir, tc.name, scratch, r)
			baseline, plainErr := readBoundControl(dir, tc.name, scratch)
			if got != tc.want || got != baseline || (e != nil) != tc.fail || (plainErr != nil) != tc.fail {
				t.Fatalf("diagnostic changed control result: %q %v vs %q %v", got, e, baseline, plainErr)
			}
			// Synthetic rejection endpoint finalizes the partial single-stage record
			// without granting acceptance or fabricating a complete proof.
			r.reject(start.Add(time.Millisecond))
			v := r.rejected
			var fail uint32
			if tc.fail {
				fail = 1
			}
			readCountOK := v.Counts[vCountRead] == tc.read
			// A regular-file read may return partial data; oversized refusal
			// requires at least one read and no affirmative EOF.
			if tc.name == "too-big" {
				readCountOK = v.Counts[vCountRead] >= tc.read
			}
			if !r.hasRejected || v.Invalid || v.Counts[vCountBound] != 1 || !readCountOK || v.Counts[vCountEOF] != tc.eof || v.Counts[vCountError] != fail {
				t.Fatalf("operation counts do not reflect actual read/EOF/error calls: %+v", v)
			}
		})
	}
}

func TestVObservedBoundControlAddsNoAllocation(t *testing.T) {
	path := t.TempDir()
	if e := os.WriteFile(filepath.Join(path, "value"), []byte("123\n"), 0600); e != nil {
		t.Fatal(e)
	}
	dir, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer dir.Close()
	scratch := make([]byte, maxControlRead+1)
	origin := time.Now()
	r := newVRecorder(origin)
	start := origin.Add(time.Millisecond)
	r.begin(start, vContextObserve, 0)
	// The same established read, file and scratch, nil vs enabled recorder.
	// AllocsPerRun does one warmup in addition to 100 measured invocations.
	plain := testing.AllocsPerRun(100, func() {
		s, e := readBoundControl(dir, "value", scratch)
		if e != nil || s != "123" {
			panic("ordinary control read failed")
		}
	})
	observed := testing.AllocsPerRun(100, func() {
		s, e := readBoundControlObserved(dir, "value", scratch, r)
		if e != nil || s != "123" {
			panic("observed control read failed")
		}
	})
	if observed > plain {
		t.Fatalf("instrumented transport adds allocation: plain=%g observed=%g", plain, observed)
	}
	r.reject(start.Add(time.Millisecond))
	if v := r.rejected; v.Invalid || v.Counts[vCountBound] != 101 || v.Counts[vCountEOF] != 101 || v.Counts[vCountError] != 0 {
		t.Fatalf("instrumented measurement omitted actual reads: %+v", v)
	}
}
