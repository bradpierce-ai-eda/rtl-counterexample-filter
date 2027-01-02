// Package sourceadmit checks the actual staged bytes of an independently
// reviewed, narrow source closure; it is not a SystemVerilog parser, HDL
// semantic review, simulator qualification, or sandbox.
package sourceadmit

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"path"
	"regexp"
	"strings"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
)

const maxFileBytes = 2 << 20
const maxTotalBytes = 16 << 20

var (
	nameRE    = regexp.MustCompile("^[a-zA-Z_][a-zA-Z0-9_]{0,127}$")
	literalRE = regexp.MustCompile("^[0-9][0-9_]*('[sS]?[bBoOdDhH][0-9a-fA-F_]+)?$")
	includeRE = regexp.MustCompile("^" + "`" + "include[ \t]+\"([a-zA-Z0-9_.\\/-]+)\"[ \t]*$")
	defineRE  = regexp.MustCompile("^" + "`" + "define[ \t]+([a-zA-Z_][a-zA-Z0-9_]*)[ \t]+([^ \t]+)[ \t]*$")
	macroRE   = regexp.MustCompile("`([a-zA-Z_][a-zA-Z0-9_]*)")
)

// CheckClosure traverses the actual literal includes from the ordered
// compilation unit, requiring all and only the declared closure and exact
// unambiguous resolution. Read must read the already stage-owned files
// (never reopen the original mutable names) with a bounded length.
// This intentionally rejects multiple units, typed overrides, conditionals,
// function macros and repeated includes until independently qualified.
func CheckClosure(ctx context.Context, c api.Context, read func(string, int64) ([]byte, error)) error {
	if read == nil || len(c.Units) != 1 || len(c.Parameters) != 0 || len(c.Files) < 1 || len(c.Files) > 64 || len(c.Includes) > 64 || len(c.IncludeDirs) > 64 || len(c.Defines) > 64 {
		return fmt.Errorf("source: unsupported narrow closure")
	}
	files := make(map[string]api.Source, len(c.Files))
	var total uint64
	for _, f := range c.Files {
		if !safePath(f.Path) || files[f.Path].Path != "" || f.Bytes > maxFileBytes || f.Bytes > maxTotalBytes-total {
			return fmt.Errorf("source: invalid file inventory")
		}
		files[f.Path] = f
		total += f.Bytes
	}
	dirs := map[string]bool{}
	for _, d := range c.IncludeDirs {
		if !safePath(d) || dirs[d] {
			return fmt.Errorf("source: invalid include directory")
		}
		dirs[d] = true
	}
	decl := map[[2]string]string{}
	for _, i := range c.Includes {
		key := [2]string{i.From, i.Literal}
		if files[i.From].Path == "" || files[i.Resolved].Path == "" || !safePath(i.Literal) || decl[key] != "" {
			return fmt.Errorf("source: invalid included identity")
		}
		decl[key] = i.Resolved
	}
	macros := map[string]string{}
	for _, d := range c.Defines {
		if !nameRE.MatchString(d.Name) || strings.HasPrefix(d.Name, "__rtlf_") || !literalRE.MatchString(d.Value) || macros[d.Name] != "" {
			return fmt.Errorf("source: unsupported command define")
		}
		macros[d.Name] = d.Value
	}
	visited := map[string]bool{}
	used := map[[2]string]bool{}
	var walk func(string) error
	walk = func(name string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		f, ok := files[name]
		if !ok || visited[name] {
			return fmt.Errorf("source: missing, cyclic or repeated source inclusion")
		}
		visited[name] = true
		b, err := read(name, int64(f.Bytes)+1)
		if err != nil {
			return err
		}
		if uint64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA256 {
			return fmt.Errorf("source: actual staged bytes differ")
		}
		text, err := stripComments(b)
		if err != nil {
			return err
		}
		for _, line := range strings.Split(text, "\n") {
			if err := ctx.Err(); err != nil {
				return err
			}
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			if m := includeRE.FindStringSubmatch(line); m != nil {
				literal := m[1]
				key := [2]string{name, literal}
				if !safePath(literal) || used[key] {
					return fmt.Errorf("source: invalid or repeated literal occurrence")
				}
				candidates := []string{path.Join(path.Dir(name), literal)}
				for _, d := range c.IncludeDirs {
					candidates = append(candidates, path.Join(d, literal))
				}
				seen := map[string]bool{}
				resolved := ""
				for _, candidate := range candidates {
					if seen[candidate] {
						continue
					}
					seen[candidate] = true
					if files[candidate].Path != "" {
						if resolved != "" {
							return fmt.Errorf("source: ambiguous actual include")
						}
						resolved = candidate
					}
				}
				if resolved == "" || decl[key] != resolved {
					return fmt.Errorf("source: actual literal include not in reviewed resolution")
				}
				used[key] = true
				if err := walk(resolved); err != nil {
					return err
				}
				continue
			}
			if m := defineRE.FindStringSubmatch(line); m != nil {
				if !nameRE.MatchString(m[1]) || strings.HasPrefix(m[1], "__rtlf_") || macros[m[1]] != "" || !literalRE.MatchString(m[2]) {
					return fmt.Errorf("source: unsupported object define")
				}
				macros[m[1]] = m[2]
				continue
			}
			if strings.ContainsAny(line, "\"$\\") || strings.Contains(line, "__rtlf_") {
				return fmt.Errorf("source: unsupported literal, escape, system name or reserved observer identity")
			}
			// Only references to already defined, numeric object macros.
			rest := macroRE.ReplaceAllStringFunc(line, func(m string) string {
				if _, ok := macros[m[1:]]; ok {
					return "0"
				}
				return m
			})
			if strings.ContainsRune(rest, '`') {
				return fmt.Errorf("source: unsupported directive or macro")
			}
		}
		return nil
	}
	if err := walk(c.Units[0]); err != nil {
		return err
	}
	if len(visited) != len(files) || len(used) != len(decl) {
		return fmt.Errorf("source: unobserved declared file or include")
	}
	return ctx.Err()
}

func safePath(p string) bool {
	if len(p) == 0 || len(p) > 512 {
		return false
	}
	for _, s := range strings.Split(p, "/") {
		if s == "" || s == "." || s == ".." || len(s) > 255 {
			return false
		}
		for _, r := range s {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' || r == '.') {
				return false
			}
		}
	}
	return true
}

// Preserve lines and distinguish comments inside the include literal. No
// escaped string syntax is admitted by the later narrow scanner.
func stripComments(raw []byte) (string, error) {
	// Reject continuation/escaped constructs even in comments, and lone
	// carriage returns that might alter frontend line interpretation.
	for i, c := range raw {
		if c == '\\' || c == '\r' && (i+1 == len(raw) || raw[i+1] != '\n') {
			return "", fmt.Errorf("source: unsupported continuation or line ending")
		}
	}
	var out bytes.Buffer
	block, quoted := false, false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c < 32 && c != '\n' && c != '\r' && c != '\t' || c > 126 {
			return "", fmt.Errorf("source: unsupported byte")
		}
		if block {
			if c == '*' && i+1 < len(raw) && raw[i+1] == '/' {
				i++
				block = false
				out.WriteByte(' ')
			} else if c == '\n' {
				out.WriteByte(c)
			}
			continue
		}
		if c == '"' {
			quoted = !quoted
			out.WriteByte(c)
			continue
		}
		if c == '\n' && quoted {
			return "", fmt.Errorf("source: unterminated quoted literal")
		}
		if !quoted && c == '/' && i+1 < len(raw) {
			switch raw[i+1] {
			case '/':
				for i+1 < len(raw) && raw[i+1] != '\n' {
					i++
				}
				out.WriteByte(' ')
				continue
			case '*':
				block = true
				i++
				out.WriteByte(' ')
				continue
			}
		}
		out.WriteByte(c)
	}
	if block || quoted {
		return "", fmt.Errorf("source: unterminated comment or literal")
	}
	return out.String(), nil
}
