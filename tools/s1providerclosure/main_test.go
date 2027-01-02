//go:build linux || darwin

package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func create(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) receipt {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	parent := filepath.Join(base, "parent")
	root := filepath.Join(parent, "scope")
	if err = os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	id := func(path string) identity {
		info, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		a, err := dirIdentity(info)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	create(t, filepath.Join(root, "cgroup.events"), "populated 0\nfrozen 0\n")
	return receipt{root, id(parent), id(root)}
}

func noFSCheck(*os.Root) error { return nil } // deterministic fixture only

func removeScope(t *testing.T, r receipt) {
	t.Helper()
	if err := os.Remove(filepath.Join(r.path, "cgroup.events")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(r.path); err != nil {
		t.Fatal(err)
	}
}

func TestProviderClosureStrictReceipt(t *testing.T) {
	unit := "rtlfilter-s1p2-12-1-ordinary-4-positive.scope"
	path := "/sys/fs/cgroup/user.slice/app.slice/" + unit
	good := path + "\n8 100\n8 101\n"
	r, err := parseReceipt([]byte(good), unit)
	if err != nil || r.path != path || r.parent.ino != 100 || r.root.ino != 101 {
		t.Fatalf("wrong receipt: %+v %v", r, err)
	}
	for _, s := range []string{path + "\n", good + "extra", path + "\n8 100\n9 101\n", path + "\n8 100\n8 100\n", path + "\n8 -1\n8 101\n", "/sys/fs/cgroup/" + unit + "\n8 100\n8 101\n", "/tmp/" + unit + "\n8 100\n8 101\n", "/sys/fs/cgroup/app.slice/../" + unit + "\n8 100\n8 101\n", path + "\n8 0\n8 101\n"} {
		if _, err := parseReceipt([]byte(s), unit); err == nil {
			t.Fatalf("accepted invalid receipt %q", s)
		}
	}
	if _, err := parseReceipt([]byte(good), unit+".other.scope"); err == nil {
		t.Fatal("accepted wrong unit")
	}
}

func TestProviderClosureEvents(t *testing.T) {
	for _, s := range []string{"populated 0\n", "populated 0\nfrozen 0\n", "frozen 1\npopulated 0\n"} {
		if empty, err := emptyEvents([]byte(s)); !empty || err != nil {
			t.Fatalf("valid empty %q: %v", s, err)
		}
	}
	if empty, err := emptyEvents([]byte("populated 1\nfrozen 0\n")); empty || err != nil {
		t.Fatalf("valid populated: %t %v", empty, err)
	}
	for _, s := range []string{"", "populated 0", "populated 0\r\n", "populated  0\n", "frozen 0\n", "populated 0\npopulated 0\n", "populated 2\n", "populated 0\nfrozen 2\n", "populated 0\nnewkey 0\n", "populated 0\n\n", "populated 0 extra\n"} {
		if empty, err := emptyEvents([]byte(s)); empty || err == nil {
			t.Fatalf("accepted malformed %q", s)
		}
	}
}

func TestProviderClosureActualFiles(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*testing.T, receipt)
		want string
	}{
		{"empty", func(t *testing.T, r receipt) {}, "empty"},
		{"already-absent", removeScope, "absent"},
		{"missing-events-still-present", func(t *testing.T, r receipt) {
			if err := os.Remove(filepath.Join(r.path, "cgroup.events")); err != nil {
				t.Fatal(err)
			}
		}, ""},
		{"nonempty", func(t *testing.T, r receipt) { create(t, filepath.Join(r.path, "cgroup.events"), "populated 1\n") }, ""},
		{"malformed", func(t *testing.T, r receipt) { create(t, filepath.Join(r.path, "cgroup.events"), "populated 0\nbad\n") }, ""},
		{"symlink-control", func(t *testing.T, r receipt) {
			f := filepath.Join(r.path, "cgroup.events")
			if err := os.Rename(f, f+".renamed"); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("cgroup.events.renamed", f); err != nil {
				t.Fatal(err)
			}
		}, ""},
		{"replaced-root", func(t *testing.T, r receipt) {
			if err := os.Rename(r.path, r.path+".old"); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(r.path, 0700); err != nil {
				t.Fatal(err)
			}
			create(t, filepath.Join(r.path, "cgroup.events"), "populated 0\n")
		}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := fixture(t)
			tc.edit(t, r)
			reads := 0
			got, err := prove(r, noFSCheck, func(root *os.Root) ([]byte, error) { reads++; return readEvents(root) })
			if got != tc.want || (err == nil) != (tc.want != "") || reads > 1 {
				t.Fatalf("got %q err=%v reads=%d, want %q", got, err, reads, tc.want)
			}
			if tc.name == "already-absent" && reads != 0 {
				t.Fatal("attempted read of absent root")
			}
		})
	}
}

func TestProviderClosureTransition(t *testing.T) {
	for _, tc := range []struct {
		name string
		read func(*testing.T, receipt) ([]byte, error)
		want string
	}{
		{"events-ENOENT-exact-root-absent", func(t *testing.T, r receipt) ([]byte, error) {
			removeScope(t, r)
			return nil, &os.PathError{Op: "open", Path: "cgroup.events", Err: fs.ErrNotExist}
		}, "absent"},
		{"events-denied-even-if-absent", func(t *testing.T, r receipt) ([]byte, error) {
			removeScope(t, r)
			return nil, &os.PathError{Op: "read", Path: "cgroup.events", Err: fs.ErrPermission}
		}, ""},
		{"nonempty-even-if-absent", func(t *testing.T, r receipt) ([]byte, error) { removeScope(t, r); return []byte("populated 1\n"), nil }, ""},
		{"malformed-even-if-absent", func(t *testing.T, r receipt) ([]byte, error) {
			removeScope(t, r)
			return []byte("populated 0\nbad\n"), nil
		}, ""},
		{"ENOENT-parent-replaced", func(t *testing.T, r receipt) ([]byte, error) {
			removeScope(t, r)
			dir := filepath.Dir(r.path)
			if err := os.Rename(dir, dir+".old"); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			return nil, fs.ErrNotExist
		}, ""},
		{"empty-root-replaced", func(t *testing.T, r receipt) ([]byte, error) {
			if err := os.Rename(r.path, r.path+".old"); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(r.path, 0700); err != nil {
				t.Fatal(err)
			}
			return []byte("populated 0\n"), nil
		}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := fixture(t)
			reads := 0
			got, err := prove(r, noFSCheck, func(*os.Root) ([]byte, error) { reads++; return tc.read(t, r) })
			if got != tc.want || (err == nil) != (tc.want != "") || reads != 1 {
				t.Fatalf("got %q err=%v reads=%d want %q", got, err, reads, tc.want)
			}
		})
	}
}

func TestProviderClosureUnknownFilesystem(t *testing.T) {
	r := fixture(t)
	got, err := prove(r, func(*os.Root) error { return fs.ErrPermission }, func(*os.Root) ([]byte, error) {
		t.Fatal("attempted events read despite unknown filesystem")
		return nil, errors.New("unreachable")
	})
	if got != "" || err == nil {
		t.Fatal("unknown filesystem accepted")
	}
}
