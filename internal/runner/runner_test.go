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
