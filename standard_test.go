package standard

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

func model(t *testing.T, args ...string) []string {
	t.Helper()
	out, err := exec.Command("lean", append([]string{"-DwarningAsError=true", "--run", "pack/Standard.lean"}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("Lean: %v\n%s", err, out)
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n")
}

// specscore:verifies feature/local-match#ac:rules
func TestKernel(t *testing.T) {
	th := &starlark.Thread{Name: "standard"}
	th.SetMaxExecutionSteps(2000000)
	g, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	call := func(name string, args ...starlark.Value) starlark.Value {
		result, err := starlark.Call(th, g[name], args, nil)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	rows := model(t)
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
	econ := model(t, "economy")[3:]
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

// specscore:verifies feature/local-match#ac:intersections
func TestMap(t *testing.T) {
	th := &starlark.Thread{Name: "map"}
	g, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	rows := model(t, "map")[3:]
	if len(rows) != 5 {
		t.Fatal("wrong number of map records", len(rows))
	}
	for _, preset := range []string{"standard", "expansion"} {
		for _, combat := range []string{"on", "off"} {
			result, err := starlark.Call(th, g["start"], starlark.Tuple{starlark.String(preset), starlark.String(combat)}, nil)
			if err != nil {
				t.Fatal(err)
			}
			for i, key := range []string{"coords", "tiles", "edges", "sites", "roads"} {
				value, found, err := result.(*starlark.Dict).Get(starlark.String(key))
				if err != nil || !found {
					t.Fatal(key, err)
				}
				if key == "sites" {
					value = openingHomes(t, value.(*starlark.List))
				}
				if value.String() != rows[i] {
					t.Fatalf("%s/%s %s differs from Lean: %s vs %s", preset, combat, key, value, rows[i])
				}
			}
		}
	}

	checkGeometry(t, rows)
}

func openingHomes(t *testing.T, sites *starlark.List) *starlark.List {
	t.Helper()
	if sites.Len() != 54 {
		t.Fatal("wrong number of sites")
	}
	var homes []starlark.Value
	for j := range sites.Len() {
		site := sites.Index(j).(*starlark.List)
		switch site.String() {
		case "[0, 0, []]":
			continue
		case "[1, 1, []]", "[2, 1, []]":
			homes = append(homes, starlark.NewList([]starlark.Value{starlark.MakeInt(j), site.Index(0)}))
		default:
			t.Fatal("unexpected opening site", j, site)
		}
	}
	return starlark.NewList(homes)
}

func checkGeometry(t *testing.T, rows []string) {
	t.Helper()
	var coords, tiles, edges, homes, roads [][]int
	for i, data := range []*[][]int{&coords, &tiles, &edges, &homes, &roads} {
		if err := json.Unmarshal([]byte(rows[i]), data); err != nil {
			t.Fatal(err)
		}
	}
	if len(coords) != 54 || len(tiles) != 19 || len(edges) != 72 || len(homes) != 2 || len(roads) != 2 {
		t.Fatal("map size")
	}
	for i, p := range coords {
		if len(p) != 2 || (i > 0 && (p[1] < coords[i-1][1] || (p[1] == coords[i-1][1] && p[0] <= coords[i-1][0]))) {
			t.Fatal("unordered or duplicate vertex", i, p)
		}
		opposite := coords[53-i]
		if len(opposite) != 2 || p[0] != -opposite[0] || p[1] != -opposite[1] {
			t.Fatal("missing antipode", i)
		}
	}
	sides := map[[2]int]int{}
	for _, tile := range tiles {
		if len(tile) != 6 {
			t.Fatal("not a hexagon", tile)
		}
		seen := map[int]bool{}
		for j, a := range tile {
			if a < 0 || a >= len(coords) || seen[a] {
				t.Fatal("invalid corner", tile)
			}
			seen[a] = true
			b := tile[(j+1)%6]
			sides[[2]int{min(a, b), max(a, b)}]++
		}
	}
	if len(sides) != len(edges) {
		t.Fatal("tile sides", len(sides))
	}
	neighbors := make([][]int, len(coords))
	for i, e := range edges {
		if len(e) != 2 {
			t.Fatal("invalid edge", e)
		}
		a, b := e[0], e[1]
		count := sides[[2]int{a, b}]
		if a >= b || count < 1 || count > 2 || (i > 0 && (a < edges[i-1][0] || (a == edges[i-1][0] && b <= edges[i-1][1]))) {
			t.Fatal("invalid or duplicate edge", e)
		}
		dx, dy := coords[a][0]-coords[b][0], coords[a][1]-coords[b][1]
		if 3*dx*dx+dy*dy != 4 {
			t.Fatal("non-neighbor", e)
		}
		neighbors[a] = append(neighbors[a], b)
		neighbors[b] = append(neighbors[b], a)
	}
	reached := map[int]bool{0: true}
	queue := []int{0}
	degrees := map[int]int{}
	for len(queue) > 0 {
		a := queue[0]
		queue = queue[1:]
		degrees[len(neighbors[a])]++
		for _, b := range neighbors[a] {
			if !reached[b] {
				reached[b] = true
				queue = append(queue, b)
			}
		}
	}
	if len(reached) != 54 || degrees[2] != 18 || degrees[3] != 36 {
		t.Fatal("connectivity", degrees)
	}
	for i, r := range roads {
		if len(r) != 3 || len(homes[i]) != 2 || sides[[2]int{r[0], r[1]}] == 0 || r[2] != i+1 || homes[i][1] != i+1 || homes[i][0] != r[1-i] {
			t.Fatal("opening road", r, homes[i])
		}
	}
	if roads[0][0]+roads[1][1] != 53 || roads[0][1]+roads[1][0] != 53 {
		t.Fatal("asymmetric start", roads)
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
    if s["stock"] != [0,11,11] or s["roads"] != [[17,22,1],[31,36,2]]:
        fail("bad map")
    for turn in range(1,49):
        play(s,"roll",4,yes,None,None)
        actions = [m[0] for m in s["menu"]]
        if "recruit" in actions or "metropolis" in actions or "city" not in actions:
            fail("bad profile")
        play(s,"step",0,yes,None,None)
        if s["won"] != (3 if turn == 48 else 0):
            fail("bad end")
def upgrade():
    s = play(None, "start", ["standard","off"], yes, None, None)
    play(s,"roll",4,yes,None,None)
    play(s,"step",s["menu"].index(["city",22]),yes,None,None)
    if s["sites"][22] != [1,2,[]] or s["roads"][0] != [17,22,1]:
        fail("city must remain at the settlement's road intersection")
def build():
    s = play(None, "start", ["standard","off"], yes, None, None)
    play(s,"roll",4,yes,None,None)
    roads = [m for m in s["menu"] if m[0] == "road"]
    if roads != [["road",12,17],["road",16,22],["road",17,23],["road",22,28]]:
        fail("bad opening road choices")
    play(s,"step",s["menu"].index(roads[0]),yes,None,None)
    if s["stock"] != [0,10,11] or s["roads"] != [[17,22,1],[31,36,2],[12,17,1]]:
        fail("one action must build one road")
    for p in [2,1]:
        play(s,"roll",4,yes,None,None)
        for move in s["menu"]:
            if move[0] == "road" and sorted(move[1:]) == [12,17]:
                fail("duplicate road")
        play(s,"step",0,yes,None,None)
run()
upgrade()
build()
`
	_, err = starlark.ExecFileOptions(&syntax.FileOptions{}, th, "practice.star", fixture, starlark.StringDict{"play": g["play"]})
	if err != nil {
		t.Fatal(err)
	}
}
