package sourceadmit

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
)

func manifestFile(name, text string) api.Source {
	return api.Source{Path: name, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(text))), Bytes: uint64(len(text))}
}

func reviewedContext(contents map[string]string) api.Context {
	return api.Context{
		Top: "dut", Language: "systemverilog-2012-subset",
		Files: []api.Source{manifestFile("src/dut.sv", contents["src/dut.sv"]), manifestFile("inc/defs.vh", contents["inc/defs.vh"])},
		Units: []string{"src/dut.sv"}, IncludeDirs: []string{"inc"},
		Includes: []api.IncludeResolution{{From: "src/dut.sv", Literal: "defs.vh", Resolved: "inc/defs.vh"}},
	}
}

const topText = "`include \"defs.vh\"\n// ignored `include \"unused\"\nmodule dut(input logic a,output logic y); assign y = a & `VAL; endmodule\n"

func TestReviewedLiteralClosure(t *testing.T) {
	data := map[string]string{"src/dut.sv": topText, "inc/defs.vh": "`define VAL 1'b1\n"}
	ctx := reviewedContext(data)
	read := func(name string, max int64) ([]byte, error) {
		if int64(len(data[name])) > max {
			return nil, fmt.Errorf("bound")
		}
		return []byte(data[name]), nil
	}
	if err := CheckClosure(context.Background(), ctx, read); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		mutate func(*api.Context, map[string]string)
	}{
		{"forged_bytes", func(c *api.Context, d map[string]string) { d["inc/defs.vh"] = "`define VAL 1'b0\n" }},
		{"undeclared_actual_include", func(c *api.Context, d map[string]string) {
			d["src/dut.sv"] = strings.Replace(topText, "defs.vh", "extra.vh", 1)
			c.Files[0] = manifestFile("src/dut.sv", d["src/dut.sv"])
		}},
		{"unobserved_mapping", func(c *api.Context, d map[string]string) {
			d["src/dut.sv"] = "module dut; endmodule\n"
			c.Files[0] = manifestFile("src/dut.sv", d["src/dut.sv"])
		}},
		{"ambiguous", func(c *api.Context, d map[string]string) {
			d["src/defs.vh"] = d["inc/defs.vh"]
			c.Files = append(c.Files, manifestFile("src/defs.vh", d["src/defs.vh"]))
		}},
		{"conditional", func(c *api.Context, d map[string]string) {
			d["inc/defs.vh"] = "`ifdef X\n" + d["inc/defs.vh"] + "`endif\n"
			c.Files[1] = manifestFile("inc/defs.vh", d["inc/defs.vh"])
		}},
		{"nonliteral", func(c *api.Context, d map[string]string) {
			d["src/dut.sv"] = strings.Replace(topText, "\"defs.vh\"", "`PATH", 1)
			c.Files[0] = manifestFile("src/dut.sv", d["src/dut.sv"])
		}},
		{"cycle", func(c *api.Context, d map[string]string) {
			d["inc/defs.vh"] = "`include \"defs.vh\"\n"
			c.Files[1] = manifestFile("inc/defs.vh", d["inc/defs.vh"])
			c.Includes = append(c.Includes, api.IncludeResolution{From: "inc/defs.vh", Literal: "defs.vh", Resolved: "inc/defs.vh"})
		}},
		{"system_task", func(c *api.Context, d map[string]string) {
			d["src/dut.sv"] = topText + "initial $display(\"observation\");\n"
			c.Files[0] = manifestFile("src/dut.sv", d["src/dut.sv"])
		}},
		{"reserved_observer", func(c *api.Context, d map[string]string) {
			d["src/dut.sv"] = topText + "module __rtlf_tb; endmodule\n"
			c.Files[0] = manifestFile("src/dut.sv", d["src/dut.sv"])
		}},
		{"function_macro", func(c *api.Context, d map[string]string) {
			d["inc/defs.vh"] = "`define VAL(x) x\n"
			c.Files[1] = manifestFile("inc/defs.vh", d["inc/defs.vh"])
		}},
		{"extra_file", func(c *api.Context, d map[string]string) {
			c.Files = append(c.Files, manifestFile("unused.sv", "module unused; endmodule"))
		}},
		{"unreviewed_define", func(c *api.Context, d map[string]string) { c.Defines = []api.Define{{Name: "VAL", Value: "$finish"}} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := map[string]string{"src/dut.sv": topText, "inc/defs.vh": "`define VAL 1'b1\n"}
			c := reviewedContext(d)
			tc.mutate(&c, d)
			err := CheckClosure(context.Background(), c, func(name string, max int64) ([]byte, error) { return []byte(d[name]), nil })
			if err == nil {
				t.Fatal("unexpected closure admission")
			}
		})
	}
}
