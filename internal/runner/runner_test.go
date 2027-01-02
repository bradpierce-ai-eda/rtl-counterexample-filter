package runner

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProfileBoundsAndOwnership(t *testing.T) {
	root := t.TempDir()
	good := Profile{
		Executable:       filepath.Join(root, "fixture"),
		ExecutableSHA256: strings.Repeat("a", 64),
		Directory:        root,
		Args:             []string{"fixed"},
		Environment:      []string{"LANG=C"},
		CaptureBytes:     4096,
		MonitorInterval:  50 * time.Millisecond,
		MaxRSSBytes:      1 << 30,
	}
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(*Profile){
		"path":     func(p *Profile) { p.Executable = "fixture" },
		"identity": func(p *Profile) { p.ExecutableSHA256 = "unreviewed" },
		"loader":   func(p *Profile) { p.Environment = []string{"DYLD_INSERT_LIBRARIES=bad"} },
		"traversal": func(p *Profile) {
			p.StagedInputs = []StagedInput{{Name: "../external", Bytes: 1, SHA256: strings.Repeat("a", 64)}}
		},
		"directory":     func(p *Profile) { p.Directory = "." },
		"arguments":     func(p *Profile) { p.Args = []string{"bad\x00"} },
		"duplicate env": func(p *Profile) { p.Environment = []string{"LANG=C", "LANG=en"} },
		"capture":       func(p *Profile) { p.CaptureBytes = MaxCaptureBytes + 1 },
		"interval":      func(p *Profile) { p.MonitorInterval = MaxMonitorInterval + 1 },
		"rss":           func(p *Profile) { p.MaxRSSBytes = 0 },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			p := good.Owned()
			change(&p)
			if p.Validate() == nil {
				t.Fatal("accepted invalid profile")
			}
		})
	}
	copy := good.Owned()
	copy.Args[0] = "changed"
	copy.Environment[0] = "LANG=en"
	if good.Args[0] != "fixed" || good.Environment[0] != "LANG=C" {
		t.Fatal("profile shares mutable slices")
	}
}

func TestExactNestedTreeBounds(t *testing.T) {
	input := func(path string) StagedInput {
		return StagedInput{Name: path, Bytes: 3, SHA256: strings.Repeat("a", 64)}
	}
	profile := Profile{StagedInputs: []StagedInput{input("src/top.txt"), input("headers/sub/dep.txt"), input("observer.txt")}, StagedDirectories: []string{"headers/sub", "empty"}}
	files, dirs, err := profile.StagedTree()
	if err != nil || len(files) != 3 || len(dirs) != 4 || !dirs["src"] || !dirs["headers"] || !dirs["headers/sub"] || !dirs["empty"] {
		t.Fatalf("unexpected exact tree: %v %v %v", files, dirs, err)
	}
	owned := profile.Owned()
	owned.StagedInputs[0].Name = "changed"
	owned.StagedDirectories[0] = "changed"
	if profile.StagedInputs[0].Name != "src/top.txt" || profile.StagedDirectories[0] != "headers/sub" {
		t.Fatal("mutable stage inventory alias")
	}
	for _, tc := range []struct {
		name   string
		mutate func(*Profile)
	}{
		{"file-ancestor-conflict", func(p *Profile) { p.StagedInputs = append(p.StagedInputs, input("src")) }},
		{"dir-file-conflict", func(p *Profile) { p.StagedDirectories = append(p.StagedDirectories, "observer.txt/sub") }},
		{"duplicate-file", func(p *Profile) { p.StagedInputs = append(p.StagedInputs, p.StagedInputs[0]) }},
		{"duplicate-dir", func(p *Profile) { p.StagedDirectories = append(p.StagedDirectories, "empty") }},
		{"slash-traversal", func(p *Profile) { p.StagedInputs[0].Name = "src/../top.txt" }},
		{"backslash", func(p *Profile) { p.StagedInputs[0].Name = "src\\top.txt" }},
		{"empty-component", func(p *Profile) { p.StagedDirectories[0] = "headers//sub" }},
		{"absolute", func(p *Profile) { p.StagedInputs[0].Name = "/src/top.txt" }},
		{"directory-bound", func(p *Profile) { p.StagedDirectories = []string{strings.Repeat("x/", 255) + "x", "y"} }},
		{"byte-bound", func(p *Profile) { p.StagedInputs[0].Bytes = MaxStagedBytes }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := profile.Owned()
			tc.mutate(&bad)
			if _, _, err := bad.StagedTree(); err == nil {
				t.Fatal("unsafe tree accepted")
			}
		})
	}
}
