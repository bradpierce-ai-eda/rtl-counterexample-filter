package lifecycle

import (
	"strings"
	"testing"
)

func TestCanonicalInheritedBindingCodec(t *testing.T) {
	b := Binding{Path: "/private/x/lifecycle-gate", Device: 42, Inode: 17}
	assign := Env(b)
	if !strings.HasPrefix(assign, EnvName+"=") {
		t.Fatal("bad assignment", assign)
	}
	s := strings.TrimPrefix(assign, EnvName+"=")
	if got, err := parseBinding(s); err != nil || got != b {
		t.Fatalf("binding roundtrip %+v %v", got, err)
	}
	for _, bad := range []string{"", "1:2:", "01:2:QQ", "1:02:QQ", "1:0:QQ", "1:-2:QQ", "1:2:QQ==", "1:2:AA", "1:2:QQ:x", strings.Repeat("x", 8193)} {
		if _, err := parseBinding(bad); err == nil {
			t.Fatal("accepted malformed marker", bad)
		}
	}
	t.Setenv(EnvName, "")
	if g, err := OpenInherited(); g != nil || err == nil {
		t.Fatal("empty marker isn't absent", err)
	}
}
