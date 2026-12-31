package standard

import (
	"fmt"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// modelCases calls check with the inputs of each Lean row. Its result must
// equal the answers in the remaining columns.
func modelCases(t *testing.T, mode, script string, inputs, count int) {
	t.Helper()
	names, err := classicCase(t, script)
	if err != nil {
		t.Fatal(err)
	}
	rows := model(t, mode)[3:]
	if len(rows) != count {
		t.Fatal(len(rows), count)
	}
	for i, row := range rows {
		part := strings.Split(row, "|")
		th := &starlark.Thread{Name: mode}
		got, err := starlark.EvalOptions(&syntax.FileOptions{}, th, "case", "check("+strings.Join(part[:inputs], ",")+")", names)
		if err != nil {
			t.Fatalf("%s row %d: %v", mode, i, err)
		}
		if want := strings.Join(part[inputs:], "|"); strings.Trim(got.String(), `"`) != want {
			t.Fatalf("%s row %d: %s, want %s\n%s", mode, i, got, want, row)
		}
	}
}

// specscore:verifies feature/local-match#ac:building
func TestBuildingModel(t *testing.T) {
	modelCases(t, "building", `
base = classic_start("standard",3,["intro",0,-1])
def nobody(s,ask):
    return []
def check(corners,roads,lost,left,combat):
    s = dict(base)
    s["sites"] = [[owner,level,[[10*v+k,1] for k in range(knights)]] for v,(owner,level,knights) in enumerate(corners)]
    s["roads"],s["lostCities"],s["stock"],s["combat"],s["p"] = roads,lost,[0,left,0,0],"on" if combat else "off",1
    moves = candidates(s,yes,nobody)
    return "|".join([str([m[1] for m in moves if m[0] == kind]) for kind in ("settle","city")] +
                    [str([m[1:] for m in moves if m[0] == "road"])])
`, 5, 600)
}

// specscore:verifies feature/local-match#ac:points
func TestPointsModel(t *testing.T) {
	modelCases(t, "points", `
base = {"expansion":classic_start("expansion",3,["intro",0,-1]),"standard":classic_start("standard",3,["intro",0,-1])}
def check(expansion,sites,extras,route,army):
    s = dict(base["expansion" if expansion else "standard"])
    s["sites"],s["roads"],s["score"] = [[p,n,[]] for p,n in sites],[],[0]*4
    s["route"] = dict(s["route"],holder=route)
    if not expansion:
        s["development"] = dict(s["development"],army=[3 if army and p == army else 0 for p in range(4)],leader=0)
    def provider(state,op,arg):
        if op != "score":
            fail("unexpected operation",op)
        state["score"] = [n+extras[p-1] if n else 0 for p,n in enumerate(state["score"])]
    refresh_scores(s,{"progress":provider},route_networks(s))
    return str(s["score"][1:])
`, 5, 600)
}

// specscore:verifies feature/local-match#ac:classic-island
func TestIntroductoryHomesModel(t *testing.T) {
	classicRows(t, "introductory-homes", `
rows = ["%s %s" % (INTRO_HOMES[p-1],classic_start("standard",n,["intro",1,-1])["bank"][p])
    for n in [2,3,4] for p in range(1,n+1)]
`, 9)
}

// specscore:verifies feature/local-match#ac:turn-winner
func TestNobodyLeftToWin(t *testing.T) {
	refuses(t, `turn_winner([0,0,0],10,1)`, "no surviving seat")
	for goal, script := range map[int]string{13: `turn_winner([0,12,13],13,1)`, 4: `turn_winner([0,4,30],4,1)`} {
		names, err := classicCase(t, "won = "+script)
		if err != nil || names["won"].String() != map[int]string{13: "0", 4: "1"}[goal] {
			t.Fatal(fmt.Sprint(goal, names), err)
		}
	}
}
