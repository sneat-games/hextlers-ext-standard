package standard

import (
	"fmt"
	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
	"os/exec"
	"strings"
	"testing"
)

// specscore:verifies feature/local-match#ac:rules
func TestKernel(t *testing.T) {
	th := &starlark.Thread{Name: "standard"}
	th.SetMaxExecutionSteps(2000000)
	g, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	model := func(args ...string) []string {
		out, err := exec.Command("lean", append([]string{"-DwarningAsError=true", "--run", "pack/Standard.lean"}, args...)...).Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(string(out)), "\n")
	}
	call := func(name string, args ...starlark.Value) starlark.Value {
		result, err := starlark.Call(th, g[name], args, nil)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	rows := model()
	if len(rows) != 419 {
		t.Fatal(len(rows))
	}
	successes := 0
	for _, row := range rows[3:] {
		parts := strings.Split(row, "|")
		facts := strings.Fields(parts[0])
		var args starlark.Tuple
		for _, x := range facts[:5] {
			args = append(args, starlark.String(x))
		}
		decision := "spent"
		if facts[5] == "ready" {
			decision, _ = starlark.AsString(call("propose", args...))
		}
		if decision != parts[1] {
			t.Fatal(row, decision)
		}
		if decision == "allowed" {
			successes++
		}
	}
	if successes != 38 {
		t.Fatal(successes)
	}
	econ := model("economy")[3:]
	if len(econ) != 550 {
		t.Fatal(len(econ))
	}
	for i, row := range econ {
		var a, b, c, d int
		var k string
		var got starlark.Value
		switch {
		case i < 13:
			fmt.Sscan(row, &k, &c, &d)
			got, _, err = g["COST"].(*starlark.Dict).Get(starlark.String(k))
			if err != nil {
				t.Fatal(err)
			}
		case i < 307:
			fmt.Sscan(row, &a, &b, &c, &d)
			got = call("harvest", starlark.MakeInt(a), starlark.MakeInt(b))
		default:
			fmt.Sscan(row, &a, &b, &c, &d)
			got = call("winner", starlark.MakeInt(a), starlark.MakeInt(b), starlark.MakeInt(c))
			if got.String() != fmt.Sprint(d) {
				t.Fatal(row, got)
			}
			continue
		}
		if got.String() != fmt.Sprintf("[%d, %d]", c, d) {
			t.Fatal(row, got)
		}
	}
}

func TestPracticeMatch(t *testing.T) {
	th := &starlark.Thread{Name: "practice"}
	g, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	fixture := `
def yes(*args):
    return True
def run():
    s = play(None, "start", ["standard","off"], yes, None, None)
    if len(s["edges"]) != 42 or len(s["sites"]) != 19:
        fail("bad map")
    for turn in range(1,49):
        play(s,"roll",4,yes,None,None)
        actions = [m[0] for m in s["menu"]]
        if "recruit" in actions or "metropolis" in actions or "city" not in actions:
            fail("bad profile")
        play(s,"step",0,yes,None,None)
        if s["won"] != (3 if turn == 48 else 0):
            fail("bad end")
run()
`
	_, err = starlark.ExecFileOptions(&syntax.FileOptions{}, th, "practice.star", fixture, starlark.StringDict{"play": g["play"]})
	if err != nil {
		t.Fatal(err)
	}
}
