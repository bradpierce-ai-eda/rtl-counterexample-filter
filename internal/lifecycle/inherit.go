package lifecycle

import (
	"encoding/base64"
	"errors"
	"os"
	"strconv"
	"strings"
)

// EnvName is reserved to root-controlled trusted participant launch. It is
// never accepted from an arbitrary profile environment or passed on to an
// executable that is not a participant.
const EnvName = "RTLFILTER_PRIVATE_LIFECYCLE_GATE"

// Env returns one environment assignment for trusted participant composition.
// It conveys identity only; an independent Open is mandatory.
func Env(b Binding) string {
	return EnvName + "=" + strconv.FormatUint(b.Device, 10) + ":" + strconv.FormatUint(b.Inode, 10) + ":" + base64.RawURLEncoding.EncodeToString([]byte(b.Path))
}

func parseBinding(s string) (Binding, error) {
	bad := errors.New("lifecycle: malformed inherited binding")
	// Bound environment decoding independently of untrusted input length.
	if len(s) > 8192 {
		return Binding{}, bad
	}
	parts := strings.Split(s, ":")
	if len(parts) != 3 {
		return Binding{}, bad
	}
	dev, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil || strconv.FormatUint(dev, 10) != parts[0] {
		return Binding{}, bad
	}
	ino, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil || ino == 0 || strconv.FormatUint(ino, 10) != parts[1] {
		return Binding{}, bad
	}
	path, err := base64.RawURLEncoding.Strict().DecodeString(parts[2])
	if err != nil || len(path) == 0 || len(path) > 4096 || strings.ContainsRune(string(path), '\x00') || base64.RawURLEncoding.EncodeToString(path) != parts[2] {
		return Binding{}, bad
	}
	return Binding{Path: string(path), Device: dev, Inode: ino}, nil
}

// OpenInherited returns nil,nil only when no assignment was supplied (legacy
// independent fixture). A configured trusted participant must require the
// expected marker at its composition boundary; a malformed one is an error,
// never an opt-out.
func OpenInherited() (*Gate, error) {
	s, present := os.LookupEnv(EnvName)
	if !present {
		return nil, nil
	}
	b, err := parseBinding(s)
	if err != nil {
		return nil, err
	}
	return Open(b)
}
