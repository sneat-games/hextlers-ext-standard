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
	if len(rows) != 899 {
		t.Fatal(len(rows))
	}
	successes := 0
	for _, row := range rows[3:] {
		parts := strings.Split(row, "|")
		facts := strings.Fields(parts[0])
		var args starlark.Tuple
		for _, x := range facts[:6] {
			args = append(args, starlark.String(x))
		}
		decision := "spent"
		if facts[6] == "ready" {
			decision, _ = starlark.AsString(call("propose", args...))
		}
		if decision != parts[1] {
			t.Fatal(row, decision)
		}
		if decision == "allowed" {
			successes++
		}
	}
	if successes != 80 {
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
			got = call("winner", starlark.MakeInt(a), starlark.NewList([]starlark.Value{starlark.MakeInt(0), starlark.MakeInt(b), starlark.MakeInt(c)}), starlark.MakeInt(10))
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

// specscore:verifies feature/local-match#ac:production
func TestProduction(t *testing.T) {
	const fixture = mockCity + `
def bits(n):
    return [(n // f) % 2 for f in (1,2,4,8)]

def yes(*args):
    return True
def noop(*args):
    pass
def overlay(s):
    s["farms"] = [0]*19
    return {}
def farm_bonus(s,i):
    seat = s["farms"][i]
    if seat:
        s["bank"][seat][s["terrain"][i][0]] += 1
def no_offers(s):
    return []
def guilds(s,i):
    for v in s["tiles"][i]:
        seat,level,_ = s["sites"][v]
        if level >= 2:
            guild = s["guilds"][i]
            if guild == -1:
                s["bank"][seat][s["terrain"][i][0]] += 1
            else:
                s["goods"][seat][guild] += 1
def shared(mode,tile):
    farm = {"id":"farm","setup":overlay,"produce":farm_bonus,"permit":yes,
            "offers":no_offers,"apply":noop}
    city = provider()
    city["produce"] = guilds
    s = play(None,"start",[mode,"off",2,"place"],yes,None,None,[farm],city)
    s["opening"],s["score"] = 0,[0,3 if mode == "standard" else 5,2]
    # Seat one has two homes plus one farm beside a brick or wood tile.
    corners = s["tiles"][tile]
    s["farms"][tile] = 1
    s["sites"][corners[0]] = [1,2,[]]
    s["sites"][corners[2]] = [1,1 if mode == "standard" else 3,[]]
    s["sites"][corners[4]] = [2,2,[]]
    if mode == "standard":
        play(s,"roll",[5,6],yes,None,None,[farm],city)
        if s["bank"] != [[],[2,3,5,0,1,1],[1,1,3,0,1,1]]:
            fail("wrong city, settlement or farm income")
    elif tile == 4:
        s["guilds"][4] = -1
        play(s,"roll",[5,6,6],yes,None,None,[farm],city)
        if s["bank"] != [[],[2,3,6,0,1,1],[1,1,3,0,1,1]] or s["goods"] != [[],[0]*3,[0]*3]:
            fail("wrong resource-only city production")
    else:
        play(s,"roll",[2,6,6],yes,None,None,[farm],city)
        if s["bank"] != [[],[6,2,1,0,1,1],[2,1,1,0,1,1]] or s["goods"] != [[],[2,0,0],[1,0,0]]:
            fail("wrong per-building resources, farm bonus or commodity income")

def run():
    s = start("standard","off")
    out = [str(base_terrain())]
    # Isolate one tile, including knight-only corners for both seats.
    s["terrain"] = [[2,1]]
    s["tiles"] = [list(range(6))]
    for n in [2,3,4]:
        for mask in range(729):
            s["sites"] = []
            for i,factor in enumerate([1,3,9,27,81,243]):
                home = (mask // factor) % 3
                if home:
                    s["sites"].append([1+(i+home-1)%n,1+i%3,[]])
                elif i % 2:
                    s["sites"].append([1+i%n,0,[[i,1]]])
                else:
                    s["sites"].append([0,0,[]])
            for die in [1,2]:
                for mode in ["fixture","standard","expansion"]:
                    s["bank"] = [[]]+[[0]*(4 if mode == "fixture" else 6) for _ in range(n)]
                    s["die"] = die
                    if mode != "fixture":
                        s["opening"],s["mode"] = 0,mode
                    produce(s,[])
                    out.append("%d %d %d %s %s" % (n,mask,die,mode,[bank[2] for bank in s["bank"][1:]]))
                    if mode != "fixture":
                        s.pop("opening")
    for bank in range(16):
        for price in range(16):
            verdict = "true" if affordable(bits(bank),bits(price)) else "false"
            out.append("%d %d %s" % (bank,price,verdict))
    return out
shared("standard",4)
shared("expansion",4)
shared("expansion",0)
rows = run()
`
	compareFixture(t, "production", fixture, 1+3*2*3*729+16*16)
}

func compareFixture(t *testing.T, mode, fixture string, count int) {
	t.Helper()
	th := &starlark.Thread{Name: mode}
	th.SetMaxExecutionSteps(8000000)
	g, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, mode+".star", fixture, g)
	if err != nil {
		t.Fatal(err)
	}
	rows := got["rows"].(*starlark.List)
	want := model(t, mode)[3:]
	if len(want) != count || len(want) != rows.Len() {
		t.Fatal(len(want), rows.Len())
	}
	for i, expected := range want {
		if row, _ := starlark.AsString(rows.Index(i)); row != expected {
			t.Fatalf("%s row %d: %s vs %s", mode, i, row, expected)
		}
	}
}

// Exercise the callback contract with substitute prices and output.
// The host tests the separately versioned Farm and Iron World providers.
// specscore:verifies feature/local-match#ac:extras
func TestExtras(t *testing.T) {
	th := &starlark.Thread{Name: "extras"}
	g, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	const fixture = `
def yes(*args):
    return True
def noop(*args):
    pass
def farm_setup(s):
    s["cost"]["farm"] = [2,0,2,0]
    s["bank"][1][2] = 2
    s["paid"] = []
    return {7:2}
def iron_setup(s):
    s["cost"]["city"][3] = 2
    s["bank"][1][3] = 1
    return {3:3}
def bonus(s,i):
    s["paid"].append(i)
    if i == 7:
        s["bank"][2][s["terrain"][i][0]] += 3
def offers(s):
    return [["farm",7],["farm",8],["farm",9]]
def permit_farm(s,m):
    return m != ["farm",8]
def permit_iron(s,m):
    return m != ["farm",9]
def apply_farm(s,m):
    if m != ["farm",7] or "built" in s:
        fail("bad callback")
    s["built"] = m[1]
def offer_none(s):
    return []
def extra(id,setup):
    return {"id":id,"setup":setup,"produce":noop,"offers":offer_none,"permit":yes,"apply":noop}
def begin(extras):
    return play(None,"start",["standard","off"],yes,None,None,extras)
def check():
    if propose("expansion","on","on","unknown","clear","funded") != "disabled":
        fail("unknown kind")
    farm = extra("farm",farm_setup)
    farm.update({"produce":bonus, "offers":offers, "permit":permit_farm, "apply":apply_farm})
    iron = extra("iron-world",iron_setup)
    iron["permit"] = permit_iron
    extras = [farm,iron]
    s = begin(extras)
    if s["terrain"][7] != [2,2] or s["terrain"][3] != [3,4]:
        fail("bad overlay")
    play(s,"roll",2,yes,None,None,extras)
    if s["paid"] != [1,7,11,17] or s["bank"] != [[],[3,2,3,1],[1,2,3,0]]:
        fail("wrong production",s["paid"],s["bank"])
    if [m for m in s["menu"] if m[0] == "farm"] != [["farm",7]]:
        fail("provider veto ignored")
    play(s,"step",s["menu"].index(["farm",7]),yes,None,None,extras)
    if s["built"] != 7 or s["bank"][1] != [1,2,1,1] or s["turn"] != 2:
        fail("wrong debit or transition")
    for n in [0,1,2]:
        s = begin([iron])
        s["bank"][1][3] = n
        play(s,"roll",5,yes,None,None,[iron])
        if (["city",22] in s["menu"]) != (n == 2):
            fail("wrong iron budget")
        if n == 2:
            play(s,"step",s["menu"].index(["city",22]),yes,None,None,[iron])
            if s["bank"][1] != [1,0,0,0] or s["sites"][22] != [1,2,[]]:
                fail("wrong upgrade price")
    s = begin([farm])
    if not s["farm"] or s["iron"]:
        fail("wrong flags")
    s = begin([])
    if "farm" in s or "iron" in s or "terrain" in s or s["cost"]["city"] != [1,3] or s["bank"][1] != [1,1]:
        fail("leaked extension state")
def malformed(s):
    s["cost"]["city"] = [1,3]
    return {}
def negative(s):
    s["bank"][1][2] = -1
    return {}
def not_bool(s,m):
    return 1
def stale_permit():
    ext = extra("farm",farm_setup)
    ext["offers"] = offers
    s = begin([ext])
    play(s,"roll",4,yes,None,None,[ext])
    ext["permit"] = permit_farm
    play(s,"step",s["menu"].index(["farm",8]),yes,None,None,[ext])
def wrong_road():
    s = play(None,"start",["standard","off",3,"place"],yes,None,None)
    play(s,"step",0,yes,None,None)
    s["menu"][0] = ["road",0,3]
    play(s,"step",0,yes,None,None)
def wrong_opening(op,index):
    s = play(None,"start",["standard","off",2,"place"],yes,None,None)
    play(s,op,index,yes,None,None)
def invalid_permit():
    ext = extra("iron-world",iron_setup)
    ext["permit"] = not_bool
    play(begin([ext]),"roll",4,yes,None,None,[ext])
`
	for _, tc := range []struct{ script, want string }{
		{"check()", ""},
		{`begin([extra("farm",farm_setup),extra("iron-world",farm_setup)])`, "overlapping terrain"},
		{`begin([extra("iron-world",malformed)])`, "invalid resource vector"},
		{`begin([extra("iron-world",negative)])`, "invalid resource vector"},
		{`begin([extra("farm",farm_setup)]*2)`, "bad extras"},
		{`play(begin([extra("farm",farm_setup)]),"roll",1,yes,None,None)`, "changed extras"},
		{"wrong_road()", "stale or invalid placement"},
		{`wrong_opening("step",-1)`, "stale or invalid placement"},
		{`wrong_opening("step",54)`, "stale or invalid placement"},
		{`wrong_opening("roll",1)`, "placement required"},
		{"invalid_permit()", "invalid permit"},
		{"stale_permit()", "stale or invalid choice"},
		{`play(None,"start",["standard","off",1],yes,None,None)`, "bad seat count"},
		{`play(None,"start",["standard","off",5],yes,None,None)`, "bad seat count"},
		{`play(None,"start",["standard","off","4"],yes,None,None)`, "bad seat count"},
		{`play(None,"start",["standard","off",4,1],yes,None,None)`, "bad start"},
	} {
		_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "extras.star", fixture+tc.script, g)
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Fatalf("%s: %v", tc.script, err)
		}
	}
}

// specscore:verifies feature/local-match#ac:roster
func TestRoster(t *testing.T) {
	const fixture = `
def yes(*args):
    return True
def run():
    out = []
    for n,limit in [(2,16),(3,64),(4,256)]:
        s = play(None,"start",["standard","off",n],yes,None,None)
        homes = [[i,owner] for i,(owner,base,_) in enumerate(s["sites"]) if base]
        out.append(str(sorted(homes,key=by_owner)))
        out.append(str(s["roads"]))
        if s["stock"] != [0]+[11]*n or s["lost"] != [0]*(n+1) or s["score"] != [0]+[1]*n:
            fail("bad opening supply or scores")
        for a,b,owner in s["roads"]:
            if [a,b] not in s["edges"] or owner not in [s["sites"][a][0],s["sites"][b][0]]:
                fail("bad road")
        for mask in range(1,limit):
            scores = [0]+[[0,1,5,10][(mask//f)%4] for f in [1,4,16,64][:n]]
            after = [next_seat(scores,p) for p in range(1,n+1)]
            removed = eliminated(s["score"],scores)
            out.append("%s %d %d %s %s" % (scores[1:],winner(24*n-1,scores,10),winner(24*n,scores,10),after,removed))
        for turn in range(1,24*n+1):
            p = 1+(turn-1)%n
            if s["p"] != p or s["turn"] != turn:
                fail("seat skipped")
            play(s,"roll",4,yes,None,None)
            if [m[1] for m in s["menu"] if m[0] == "city"] != [[22,31,14,39][p-1]]:
                fail("opponent upgrade")
            play(s,"step",0,yes,None,None)
            if s["won"] != (n+1 if turn == 24*n else 0):
                fail("wrong action cap")
    return out
def by_owner(home):
    return home[1]
def removal():
    for n in [3,4]:
        s = start("expansion","on",n)
        s["farm"] = True
        s["farms"] = [2,1]+[0]*17
        s["sites"][31] = [0,0,[]]
        s["sites"][36] = [2,0,[[4,1]]]
        apply_move(s,["wait"],None,[])
        if s["won"] or s["p"] != 3 or s["lost"][2] != 1 or s["stock"][2] != 11:
            fail("elimination or road refund")
        if s["sites"][36] != [0,0,[]] or s["farms"][:2] != [0,1] or len(s["roads"]) != n-1:
            fail("uncleared property")
        if any([owner == 2 for a,b,owner in s["roads"]]):
            fail("retained road")
        s["p"] = n
        apply_move(s,["wait"],None,[])
        if s["p"] != 1 or s["lost"][2] != 1:
            fail("turn order or repeated loss")
        for home in [22,31,14,39][:n-1]:
            s["sites"][home] = [0,0,[]]
        s["p"] = n
        apply_move(s,["wait"],None,[])
        if s["won"] != n:
            fail("last survivor")
    if winner(72,[0,5,3,3],10) != 1 or winner(72,[0,5,5,3],10) != 4:
        fail("only highest ties draw")
    if winner(5,[0,1,3,10],10) != 3 or winner(7,[0,2,2,1,13],13) != 4:
        fail("first to selected goal")
    s = start("standard","off",4)
    s["sites"][17] = [3,0,[[9,1]]]
    if ["road",12,17] in candidates(s,yes,None) or ["settle",17] in candidates(s,yes,None):
        fail("growth through third player")
rows = run()
removal()
`
	compareFixture(t, "roster", fixture, 6+15+63+255)
}

// A test provider with deliberately different rewards from the actual pack.
// The host verifies the independently pinned city implementation.
const mockCity = `
def init_city(s):
    if "goods" in s:
        fail("duplicate city setup")
    s["goods"] = [[]]+[[0,0,0] for _ in s["score"][1:]]
    s["levels"] = [[]]+[[0,0,0] for _ in s["score"][1:]]
    s["guilds"] = [0]*19
    s["walls"] = [0]*len(s["sites"])
    s["paid"] = []
    s["events"] = []
def city_event(s,red,event):
    s["events"].append([red,event,len(s["paid"])])
    seat = s["p"] if event == 1 else next_seat(s["score"],s["p"])
    if event in (1,2) and s["cards"][seat] == 0:
        s["cards"][seat] = 1
        s["awards"].append(seat)
def city_income(s,i):
    s["paid"].append(i)
    s["goods"][s["p"]][0] += 1
def city_offers(s):
    return [["improve",j,1] for j in range(3)]
def city_permit(s,m):
    return m[0] != "metropolis" and m != ["improve",2,1]
def city_apply(s,m):
    p,j = s["p"],m[1]
    s["goods"][p][j] -= m[2]
    s["levels"][p][j] += 1
    s["bank"][p][0] += 9
def city_limit(s,p):
    return 7 + 2 * len([owner for owner in s["walls"] if owner == p])
def reconcile(s):
    for i,(owner,base,_) in enumerate(s["sites"]):
        if s["walls"][i] != owner or base < 2:
            s["walls"][i] = 0
def provider():
    return {"setup":init_city,"produce":city_income,"offers":city_offers,
            "limit":city_limit,"reconcile":reconcile,
            "permit":city_permit,"apply":city_apply,"event":city_event}
def centre_iron(s):
    return {9:3}
`

// specscore:verifies feature/local-match#ac:placement
// specscore:verifies feature/local-match#ac:spacing
func TestPlacement(t *testing.T) {
	const fixture = mockCity + `
def yes(*args):
    return True
def setup(s):
    # A deliberately unaffordable upgrade must not affect starting pieces.
    s["cost"]["city"][3] = 100
    return centre_iron(s)
def check_opening(mode,n,extras,last):
    city = provider()
    s = play(None,"start",[mode,"off",n,"place"],yes,None,None,extras,city)
    if s["roads"] or any(s["score"]) or s["stock"] != [0]+[15]*n:
        fail("occupied island")
    out = []
    expected = [bank[:] for bank in s["bank"]]
    for i in range(1,4*n+1):
        p,choices = s["p"],s["menu"]
        if s["opening"] != i or s["die"] or s["won"] or s["turn"] != 1:
            fail("wrong placement state")
        index = len(choices)-1 if last else 0
        selected = choices[index]
        if i == 1:
            first = selected[1]
        kind = choices[0][0]
        if any([m[0] != kind for m in choices]):
            fail("unexpected action")
        if kind == "road":
            options = [m[1:] for m in choices]
            if any([s["openingSite"] not in edge for edge in options]):
                fail("unrelated edge")
            if i > 2*n:
                for j,tile in enumerate(s["tiles"]):
                    if s["openingSite"] in tile and s["terrain"][j][0] >= 0:
                        expected[p][s["terrain"][j][0]] += 1
        else:
            options = [m[1] for m in choices]
            if s["openingSite"] != -1:
                fail("unfinished road")
        before = s["bank"][p][:]
        play(s,"step",index,yes,None,None,extras,city)
        grant = [amount-before[k] for k,amount in enumerate(s["bank"][p])]
        out.append("%d %d %s %s %d %s" % (i,p,kind,options,s["stock"][p],grant))
        if kind == "road":
            if s["roads"][-1] != selected[1:]+[p]:
                fail("wrong chosen road")
        elif s["sites"][selected[1]][:2] != [p,2 if kind == "city" else 1]:
            fail("wrong chosen site")
        if s["bank"] != expected:
            fail("wrong grant or unexpected payment")
    if s["opening"] or s["p"] != 1 or s["menu"] or s["turn"] != 1 or s["openingSite"] != -1:
        fail("unfinished setup")
    if len(s["roads"]) != 2*n or s["stock"] != [0]+[13]*n or s["score"] != [0]+[3 if mode=="expansion" else 2]*n:
        fail("wrong stock or scores")
    for p in range(1,n+1):
        if len([r for r in s["roads"] if r[2] == p]) != 2:
            fail("wrong road owner")
        if sorted([base for owner,base,_ in s["sites"] if owner == p]) != [1,2 if mode=="expansion" else 1]:
            fail("wrong starting homes")
    if mode == "expansion":
        if s["paid"] or any([any(row) for row in s["goods"]]):
            fail("city income during opening")
    elif "goods" in s:
        fail("city setup in Standard")
    if not extras:
        # Roll a pip touching seat one's first home and verify the tile credit.
        die = [s["terrain"][j][1] for j,tile in enumerate(s["tiles"]) if first in tile and s["terrain"][j][0] >= 0][0]
        white = min(6,die-1)
        expected[1][0] += 1 + int(white <= 3)
        expected[1][1] += 1 + int(white > 3)
        for j,tile in enumerate(s["tiles"]):
            resource,pip = s["terrain"][j]
            if pip == die:
                for v in tile:
                    owner,level,_ = s["sites"][v]
                    if level:
                        expected[owner][resource] += 1
        faces = [white,die-white] + ([6] if mode == "expansion" else [])
        play(s,"roll",faces,yes,None,None,extras,city)
        if s["bank"] != expected:
            fail("ordinary tiles did not produce")
    return out
def run():
    out = []
    for extras in [[],[{"id":"iron-world","setup":setup}]]:
        # Isolate the second-home grant at every intersection.
        base = play(None,"start",["standard","off",2,"place"],yes,None,None,extras)
        for v in range(len(base["sites"])):
            s = dict(base)
            s["opening"],s["p"],s["sites"],s["score"] = 5,2,base["sites"][:],base["score"][:]
            s["stock"],s["roads"] = base["stock"][:],[]
            s["bank"] = [[],[0]*6,[0]*6]
            place(s,["settle",v])
            if any(s["bank"][2]):
                fail("grant before second road")
            place(s,s["menu"][0])
            out.append(str(s["bank"][2]))
        for n in [2,3,4]:
            for mode in ["standard","expansion"]:
                for last in [False,True]:
                    out.extend(check_opening(mode,n,extras,last))
    s = start("standard","off")
    if ["settle",17] in candidates(s,yes,None):
        fail("settlement next to home")
    s["roads"].append([12,17,1])
    if ["settle",12] not in candidates(s,yes,None):
        fail("two edges apart must be legal")
    s["sites"][8] = [2,1,[]]
    if ["settle",12] in candidates(s,yes,None):
        fail("settlement next to opponent")
    return out
rows = run()
`
	compareFixture(t, "placement", fixture, 2*54+2*2*2*4*(2+3+4))
}

// specscore:verifies feature/local-match#ac:city-economy
func TestCity(t *testing.T) {
	const fixture = mockCity + `
def yes(*args):
    return True
def noop(*args):
    pass
def overlay(s):
    return {}
def none(s):
    return []
def extra(id,permit):
    return {"id":id,"setup":centre_iron if id=="iron-world" else overlay,"produce":noop,"offers":none,"permit":permit,"apply":noop}
def allow_farm(s,m):
    return m != ["improve",1,1]
def allow_iron(s,m):
    return m != ["improve",0,1] or s["ironOK"]
def allow_city(s,m):
    return m != ["improve",0,1] or s["cityOK"]
def allow_resource(s,m):
    return m != ["improve",0,1] or s["farmOK"]
def text(b):
    return "true" if b else "false"
def gates():
    rows = []
    for mode in ["standard","expansion"]:
        for placed in [False,True]:
            rows.append(text(uses_city(mode,placed)))
    for kind in ["improve","metropolis"]:
        for track in range(4):
            for level in range(7):
                rows.append(text(improvement([kind,track,level])))
    s = start("expansion","off")
    city = provider()
    city["permit"] = allow_city
    extras = [extra("farm",allow_resource),extra("iron-world",allow_iron)]
    for offered in [False,True]:
        city["offers"] = city_offers if offered else none
        for c in [False,True]:
            for f in [False,True]:
                for i in [False,True]:
                    s.update({"cityOK":c,"farmOK":f,"ironOK":i})
                    moves = menu(s,yes,None,extras,city)
                    rows.append(text(["improve",0,1] in moves))
    return rows
def opened(n,extras,city):
    s = play(None,"start",["expansion","off",n,"place"],yes,None,None,extras,city)
    for _ in range(4*n):
        play(s,"step",1,yes,None,None,extras,city)
    if s["paid"]:
        fail("premature production")
    return s
def check():
    city = provider()
    if "goods" in play(None,"start",["expansion","off"],yes,None,None,[],city):
        fail("used city provider for fixture")
    for n in [2,3,4]:
        for extras in [[],[extra("farm",allow_farm),extra("iron-world",yes)]]:
            s = opened(n,extras,city)
            s["bank"][1][1] += 1
            play(s,"roll",[4,1,6],yes,None,None,extras,city)
            tiles = [i for i,t in enumerate(s["terrain"]) if t[1] == 5]
            if s["paid"] != tiles or s["goods"][1] != [len(tiles),0,0]:
                fail("wrong production calls")
            if ["improve",2,1] in s["menu"] or (extras and ["improve",1,1] in s["menu"]):
                fail("veto ignored")
            # At least one metropolis would be affordable without the city veto.
            if not affordable(s["bank"][1],[2,4,0,0,0,0]):
                fail("fixture cannot test metropolis veto")
            if any([m[0] == "metropolis" for m in s["menu"]]):
                fail("ordinary action ignored veto")
            supplies = s["bank"][1][:]
            supplies[0] += 9
            play(s,"step",s["menu"].index(["improve",0,1]),yes,None,None,extras,city)
            if s["levels"][1] != [1,0,0] or s["goods"][1] != [len(tiles)-1,0,0] or s["bank"][1] != supplies:
                fail("incorrect improvement charge or reward")
            if s["turn"] != 1 or s["p"] != 1 or s["die"] != 5 or s["cards"][1] or s["paid"] != tiles:
                fail("wrong improvement transition")
            play(s,"step",0,yes,None,None,extras,city)
            if s["turn"] != 2 or s["p"] != 2 or s["die"] or s["menu"] or s["won"]:
                fail("wrong End transition")
rows = gates()
check()
`
	compareFixture(t, "city", fixture, 4+2*4*7+16)
}

// specscore:verifies feature/local-match#ac:city-economy
func TestInvalidCity(t *testing.T) {
	th := &starlark.Thread{Name: "invalid-city"}
	g, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	const fixture = mockCity + `
def yes(*args):
    return True
def bad_permit(s,m):
    return 1
def injected(s):
    return [["improve",1,1]]
def malformed(s):
    return [["improve",True,1]]
def duplicate(s):
    return [["improve",1,1],["improve",1,2]]
def negative(s,m):
    s["bank"][s["p"]][0] = -1
def denied(s,m):
    return m[0] != "improve"
def start_city():
    return play(None,"start",["expansion","off",2,"place"],yes,None,None,[],provider())
def advance(s):
    play(s,"step",0,yes,None,None,[],provider())
def invalid(kind,fn):
    city = provider()
    s = start_city()
    for _ in range(8):
        advance(s)
    if kind == "injected":
        menu(s,yes,None,[{"offers":injected}],city)
        return
    if kind != "stale":
        city[kind] = fn
    play(s,"roll",[4,1,6],yes,None,None,[],city)
    if kind == "stale":
        city["permit"] = denied
    play(s,"step",s["menu"].index(["improve",0,1]),yes,None,None,[],city)
`
	for _, tc := range []struct{ script, want string }{
		{`play(None,"start",["expansion","off",2,"place"],yes,None,None)`, "missing city provider"},
		{`play(start_city(),"step",0,yes,None,None)`, "missing city provider"},
		{`invalid("permit",bad_permit)`, "invalid permit"},
		{`invalid("injected",injected)`, "improvement outside city offers"},
		{`invalid("offers",malformed)`, "invalid city offer"},
		{`invalid("offers",duplicate)`, "invalid city offer"},
		{`invalid("apply",negative)`, "invalid resource vector"},
		{`invalid("stale",denied)`, "stale or invalid choice"},
		{`s=start_city(); s["goods"][1]=[0]; advance(s)`, "invalid city vector"},
		{`s=start_city(); s["goods"][2][0]=-1; advance(s)`, "invalid city balance"},
		{`s=start_city(); s["levels"][1][1]=True; advance(s)`, "invalid city balance"},
		{`s=start_city(); s["levels"][2][2]=6; advance(s)`, "invalid city balance"},
		{`s=start_city(); s["levels"].pop(); advance(s)`, "invalid city seats"},
		{`s=start_city(); s["guilds"][0]=3; advance(s)`, "invalid guilds"},
		{`s=start_city(); s["guilds"][0]=-2; advance(s)`, "invalid guilds"},
	} {
		_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "city-invalid.star", fixture+tc.script, g)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: %v", tc.script, err)
		}
	}
}

// specscore:verifies feature/local-match#ac:timing
// specscore:verifies feature/local-match#ac:timber
// specscore:verifies feature/local-match#ac:maneuver
func TestTurns(t *testing.T) {
	const fixture = mockCity + turnHelpers + `
def observed(cards,wood,spend):
    s = start("expansion","off")
    begin_placement(s)
    s["opening"] = 0
    s["score"] = [0,1,1]
    s["cards"][2] = cards
    s["bank"][2][0] = wood
    rotate(s)
    seconds = s["clock"]["pre"] if s["before"] else 0
    possible = ["timber"] in s["menu"]
    if s["before"]:
        decide_before(s,int(spend and possible))
    if s["before"] or s["menu"] or s["turn"] != 2 or s["p"] != 2 or s["die"]:
        fail("bad pre-roll transition")
    return [seconds,int(possible),s["cards"][2],s["bank"][2][0]]

def model_rows():
    clock = opened()["clock"]
    out = [str([clock["pre"],clock["turn"],clock["bonus"]])]
    for cards in range(2):
        for wood in range(4):
            keep = observed(cards,wood,False)
            spend = observed(cards,wood,True)
            out.append(str(keep+spend[2:]))
    for kind in ["move","attack","capture","defeat","chase","displace","remove","recruit","wait"]:
        for moved in [False,True]:
            for recruited in [False,True]:
                out.append("true" if maneuver_allowed(kind,moved,recruited) else "false")
    for n in [2,3,4]:
        for high in [1,5,10]:
            for other in [0,1,5]:
                scores = [0,high]+[other]*(n-1)
                for turn in [1,24*n]:
                    for ended in [False,True]:
                        out.append(str(turn_outcome(turn,scores,ended,10)))
    return out

def play_card():
    s = opened()
    command(s,"roll",[4,1,1])
    paid = s["paid"][:]
    select(s,["improve",0,1])
    if s["cards"] != [0,1,0] or s["before"]:
        fail("missing card or premature window")
    exchange(s)
    if s["paid"] != paid or s["p"] != 1 or s["turn"] != 1 or s["die"] != 5:
        fail("extra roll, income or seat change")
    # Keep a legal card on one turn, then play it on the next.
    for keep in [True,False]:
        price = s["market"]["rates"][0]
        for _ in range(s["bank"][1][0]//price):
            command(s,"market",["bank",s["market"]["rev"],[price,0,0,0,0,0,0,0,0],[0,0,1,0,0,0,0,0,0]])
        for _ in range(s["bank"][1][0]//2*2):
            select(s,[m for m in s["menu"] if m[0] == "road"][0])
        wood = s["bank"][1][0]
        command(s,"step",0)
        if s["before"] or s["die"] or s["p"] != 2:
            fail("cardless player must roll without a window")
        command(s,"roll",[4,1,6])
        command(s,"step",0)
        if not s["before"] or s["menu"] != [["wait"],["timber"]]:
            fail("missing choice")
        turn = s["turn"]
        command(s,"step",0 if keep else 1)
        if s["p"] != 1 or s["turn"] != turn or s["before"] or s["die"] or s["menu"]:
            fail("card decision must yield to roll")
        if s["cards"][1] != int(keep) or s["bank"][1][0] != (wood if keep else wood+2):
            fail("wrong card effect")
        command(s,"roll",[4,1,6])

def maneuvers():
    s = opened()
    s["bank"][1] = [8,8,1,0,1,2]
    command(s,"roll",[4,1,6])
    recruit = [m for m in s["menu"] if m[0] == "recruit"][0]
    select(s,recruit)
    select(s,recruit)
    if s["sites"][recruit[1]][2] != [[1,1],[2,1]] or s["serial"] != 2 or not s["recruited"]:
        fail("duplicate or zero IDs")
    if any([m[0] in MANEUVERS for m in s["menu"]]) or ["remove"] not in s["menu"]:
        fail("recruit lock")
    command(s,"step",0)
    if s["recruited"] or s["maneuvered"] or s["serial"] != 2:
        fail("recruit reset")
    command(s,"roll",[4,1,6])
    select(s,["move"])
    if not s["maneuvered"] or any([m[0] in MANEUVERS for m in s["menu"]]):
        fail("second maneuver")
    select(s,["remove"])
    command(s,"step",0)
    command(s,"roll",[4,1,6])
    if s["recruited"] or s["maneuvered"] or ["attack"] not in s["menu"]:
        fail("maneuver reset")
    select(s,["attack"])
    if s["won"] != 1 or s["die"] or s["menu"]:
        fail("last survivor must win immediately")

def finish():
    s = opened()
    s["turn"] = 48
    command(s,"roll",[4,1,6])
    exchange(s)
    if s["won"] or s["turn"] != 48 or not s["die"]:
        fail("premature final comparison")
    command(s,"step",0)
    if s["won"] != 3 or s["turn"] != 48 or s["menu"] or s["die"]:
        fail("final comparison")
    s = opened(7)
    s["sites"][0] = [1,3,[]]
    s["bank"][1][4] += 1
    command(s,"roll",[4,1,6])
    city = [m for m in s["menu"] if m[0] == "city"][0]
    select(s,city)
    if s["won"] != 1 or s["score"][1] != 7 or s["die"]:
        fail("seventh point must win immediately")

def long_match():
    # Two regular commands per turn exceed the old one-action replay bound.
    s = play(None,"start",["standard","off",2,"place"],yes,None,None)
    for _ in range(8):
        command(s,"step",0)
    for turn in range(1,49):
        command(s,"roll",[1,4])
        exchange(s)
        if s["won"] or s["turn"] != turn or s["die"] != 5:
            fail("unexpected turn cap")
        command(s,"step",0)
    if s["won"] != 3:
        fail("missing draw")

rows = model_rows()
long_match()
play_card()
maneuvers()
finish()
`
	compareFixture(t, "turns", fixture, 1+8+36+108)
}

const turnHelpers = `
def yes(*args):
    return True
# A synthetic campaign keeps offering all four maneuvers to exercise Standard's lock.
def campaign(s,ask):
    return [["move"],["attack"],["capture"],["defeat"],["remove"]]
def resolve(s,m):
    if m == ["attack"]:
        for i,(owner,base,army) in enumerate(s["sites"]):
            if owner != s["p"]:
                s["sites"][i] = [0,0,[]]
def command(s,op,i):
    play(s,op,i,yes,campaign,resolve,[],provider())
def select(s,m):
    command(s,"step",s["menu"].index(m))
def exchange(s):
    rev, peer = s["market"]["rev"], 3-s["p"]
    give, take = [1,0,0,0,0,0,0,0,0], [0,1,0,0,0,0,0,0,0]
    command(s,"market",["offer",rev,give,take,[peer]])
    command(s,"market",["reply",rev+1,peer,give,take])
    command(s,"market",["accept",rev+2,peer])
def opened(goal=None):
    args = ["expansion","on",2,"place"] + ([] if goal == None else [goal])
    s = play(None,"start",args,yes,campaign,resolve,[],provider())
    for i in range(8):
        if s["die"] or s["before"] or s["turn"] != 1:
            fail("placement consumed turn time")
        command(s,"step",0)
    if s["menu"] or s["die"] or s["before"] or s["opening"] or s["turn"] != 1 or s["p"] != 1:
        fail("bad start of regular play")
    return s
`

// specscore:verifies feature/local-match#ac:timing
// specscore:verifies feature/local-match#ac:timber
func TestRejectedTurns(t *testing.T) {
	th := &starlark.Thread{Name: "rejected-turn"}
	g, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	const fixture = mockCity + turnHelpers + `
def veto_wait(s,m):
    return m != ["wait"]
def blocked_wait():
    s = opened()
    city = provider()
    city["permit"] = veto_wait
    play(s,"roll",[3,3,6],yes,campaign,resolve,[],city)
def priced_wait():
    s = opened()
    s["cost"] = dict(s["cost"])
    s["cost"]["wait"] = [1,0,0,0,0,0]
    command(s,"roll",[3,3,6])
def choice(op,index):
    s = opened()
    s["cards"][2] = 1
    s["bank"][2][0] = 2
    command(s,"roll",[4,1,6])
    command(s,"step",0)
    if not s["before"] or s["menu"] != [["wait"]]:
        fail("private wood leaked through public phase")
    command(s,op,index)
def reroll():
    s = opened()
    command(s,"roll",[2,3,6])
    exchange(s)
    command(s,"roll",[4,1,6])
`
	for _, tc := range []struct{ script, want string }{
		{`blocked_wait()`, "missing safe wait"},
		{`priced_wait()`, "wait must be free"},
		{`choice("roll",4)`, "pre-roll choice required"},
		{`choice("step",1)`, "stale or invalid pre-roll choice"},
		{`reroll()`, "wrong phase"},
	} {
		_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "rejected-turn.star", fixture+tc.script, g)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: %v", tc.script, err)
		}
	}
}
