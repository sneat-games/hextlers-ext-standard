package standard

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

const islandFixture = suppliesFixture + `
def observe(s):
    init_city(s)
    s["seen"] = [t[:] for t in s["terrain"]]

def island(mode,farm,iron,choice):
    city = provider()
    city["setup"] = observe
    return play(None,"start",[mode,"off",4,"place",12,choice],yes,None,None,packs(farm,iron),city)

def islands(mode,farm):
    out = []
    tips = [0,2,7,11,16,18]
    for iron in [False,True]:
        choices = [(["random",i,-1],i) for i in range(19)]
        choices.extend([(["corner",n,-1],i) for n,i in enumerate(tips)])
        choices.append((["center",0,-1],9))
        if not iron:
            choices.extend([(["replace",0,k],9) for k in [0,1,2,4,5]])
        for choice,target in choices:
            s = island(mode,farm,iron,choice)
            if s["goal"] != 12 or (mode == "expansion" and s["seen"] != s["terrain"]):
                fail("wrong goal or city setup order",choice)
            fields = [k for k,_ in s["terrain"]]
            labels = [n for _,n in s["terrain"]]
            special = 3 if iron else choice[2]
            token = 7 if iron else (0 if special == -1 else 5)
            if s["terrain"][target] != [special,token]:
                fail("special moved",choice)
            if sorted(fields) != sorted([0]*4+[1]*3+[2]*3+[4]*4+[5]*4+[special]):
                fail("lost resource",choice)
            if sorted(labels) != sorted([2,3,3,4,4,5,5,6,6,8,8,9,9,10,10,11,11,12,token]):
                fail("lost production number",choice)
            for i,n in enumerate(labels):
                for j in range(i):
                    if n == labels[j] or (n in (6,8) and labels[j] in (6,8)):
                        if any([v in s["tiles"][i] for v in s["tiles"][j]]):
                            fail("adjacent tokens",choice,i,j)
            out.extend([str(fields),str(labels),str(s["odds"]),str([m[1] for m in s["menu"]])])
            if choice[0] == "center":
                for tail in [[],[12]]:
                    legacy = play(None,"start",[mode,"off",4,"place"]+tail,yes,None,None,packs(farm,iron),provider())
                    for key in ["terrain","odds","menu"]:
                        if legacy[key] != s[key]:
                            fail("changed default centre",key)
    return out
`

// specscore:verifies feature/local-match#ac:island
func TestIslands(t *testing.T) {
	for _, mode := range []string{"standard", "expansion"} {
		for _, farm := range []string{"False", "True"} {
			t.Run(mode+"/farm="+farm, func(t *testing.T) {
				fixture := islandFixture + fmt.Sprintf("\nrows = islands(%q,%s)\n", mode, farm)
				compareFixture(t, "islands", fixture, 4*(2*(19+6+1)+5))
			})
		}
	}
}

// specscore:verifies feature/local-match#ac:island
func TestIslandMutation(t *testing.T) {
	source, err := os.ReadFile("pack/standard.star")
	if err != nil {
		t.Fatal(err)
	}
	// Moving a pinned seven during a repair must fail even if all token
	// frequencies and the total number of iron fields still match.
	broken := strings.Replace(string(source), "a,b = TOKEN_REPAIRS[target]", "a,b = (2,4) if s[\"iron\"] and target == 4 else TOKEN_REPAIRS[target]", 1)
	th := &starlark.Thread{Name: "island-mutation"}
	rules, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "broken.star", broken, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = starlark.ExecFileOptions(&syntax.FileOptions{}, th, "islands.star", islandFixture+`islands("standard",False)`, rules)
	if err == nil || !strings.Contains(err.Error(), "special moved") {
		t.Fatalf("missed moved iron token: %v", err)
	}
}

// specscore:verifies feature/local-match#ac:island
func TestRejectInvalidIsland(t *testing.T) {
	th := &starlark.Thread{Name: "islands"}
	rules, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "islands.star", islandFixture, rules)
	if err != nil {
		t.Fatal(err)
	}
	for _, iron := range []string{"False", "True"} {
		bad := []string{
			"None", "42", "{}", "[]", `("random",0,-1)`, `["random",0]`, `["random",0,-1,1]`,
			`[False,0,-1]`, `["Random",0,-1]`, `["random",False,-1]`, `["random",0.0,-1]`,
			`["random",-1,-1]`, `["random",19,-1]`, `["corner",-1,-1]`, `["corner",6,-1]`,
			`["center",1,-1]`, `["center",0,1]`, `["corner",1,2]`, `["random",0,0]`,
			`["replace",1,1]`, `["replace",0,True]`, `["replace",0,1.0]`, `["replace",0,-1]`,
			`["replace",0,3]`, `["replace",0,6]`, `["replace",0,"1"]`,
		}
		if iron == "True" {
			for _, k := range []int{0, 1, 2, 4, 5} {
				bad = append(bad, fmt.Sprintf(`["replace",0,%d]`, k))
			}
		}
		for _, choice := range bad {
			probe := fmt.Sprintf(`island("expansion",True,%s,%s)`, iron, choice)
			_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "reject.star", probe, fixture)
			if err == nil || !strings.HasSuffix(err.Error(), "bad start island") {
				t.Fatalf("%s: %v", probe, err)
			}
		}
	}
}

const dealtBoards = `
BOARDS = [
    ([5,1,2,4,0,4,0,0,5,2,1,5,4,1,4,2,0,5,-1],[4,6,3,10,11,4,9,8,12,5,11,6,9,10,3,5,2,8,0],[-1,-1,4,-1,1,0,-1,2,5]),
    ([2,2,0,1,2,4,0,1,-1,4,4,0,1,5,4,0,5,5,5],[8,10,6,12,11,9,4,2,0,5,11,3,9,3,4,10,8,5,6],[-1,1,4,0,-1,-1,-1,5,2]),
    ([4,4,4,1,2,0,0,1,5,1,5,2,-1,0,2,4,0,5,5],[11,12,9,4,6,5,10,8,3,11,4,8,0,10,9,3,5,2,6],[-1,0,2,-1,1,-1,5,-1,4]),
]
`

const dealtFixture = islandFixture + `
` + dealtBoards + `
def choice(fields,labels,kinds):
    return ["dealt",[[k,labels[i]] for i,k in enumerate(fields)],kinds]

def coast(s,site):
    return len([t for t in s["tiles"] if site[0] in t and site[1] in t]) == 1

def dealt(mode,farm):
    out = []
    ends = [v for a,b,_ in island(mode,farm,False,choice(*BOARDS[0]))["market"]["ports"] for v in (a,b)]
    if len({v: True for v in ends}) != 18 or any([ends[i] >= ends[i+1] for i in range(0,18,2)]):
        fail("dealt ports must be ascending and disjoint")
    for fields,labels,kinds in BOARDS:
        for iron in [False,True]:
            s = island(mode,farm,iron,choice(fields,labels,kinds))
            if mode == "expansion" and s["seen"] != s["terrain"]:
                fail("city setup saw another island")
            if not out:
                out.append("true" if all([coast(s,p[:2]) for p in s["market"]["ports"]]) else "false")
            out.extend([str([k for k,_ in s["terrain"]]),str([p for _,p in s["terrain"]]),str(s["odds"]),
                        str([m[1] for m in s["menu"]]),str(s["market"]["ports"])])
        swaps = []
        for a in range(19):
            for b in range(a+1,19):
                moved = labels[:]
                moved[a],moved[b] = moved[b],moved[a]
                swaps.append(int(accepted(choice(fields,moved,kinds))))
        out.append(str(swaps))
    return out
`

// dealtRules loads the fixture. Starlark cannot catch a failure, so Go tells
// it whether a start is accepted.
func dealtRules(t *testing.T, mode string) (*starlark.Thread, starlark.StringDict) {
	t.Helper()
	th := &starlark.Thread{Name: "dealt"}
	names, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	var board starlark.StringDict
	names["accepted"] = starlark.NewBuiltin("accepted", func(_ *starlark.Thread, _ *starlark.Builtin, args starlark.Tuple, _ []starlark.Tuple) (starlark.Value, error) {
		start := starlark.Tuple{starlark.String(mode), starlark.False, starlark.False, args[0]}
		_, err := starlark.Call(&starlark.Thread{Name: "probe"}, board["island"], start, nil)
		if err != nil && !strings.HasSuffix(err.Error(), "bad start island") {
			return nil, err
		}
		return starlark.Bool(err == nil), nil
	})
	board, err = starlark.ExecFileOptions(&syntax.FileOptions{}, th, "dealt.star", dealtFixture, names)
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range board {
		names[name] = value
	}
	return th, names
}

// specscore:verifies feature/local-match#ac:dealt
func TestDealtIslands(t *testing.T) {
	want := model(t, "dealt")[3:]
	for _, mode := range []string{"standard", "expansion"} {
		for _, farm := range []starlark.Bool{false, true} {
			t.Run(fmt.Sprintf("%s/farm=%v", mode, farm), func(t *testing.T) {
				th, names := dealtRules(t, mode)
				got, err := starlark.Call(th, names["dealt"], starlark.Tuple{starlark.String(mode), farm}, nil)
				if err != nil {
					t.Fatal(err)
				}
				rows := got.(*starlark.List)
				if want[0] != "true" {
					t.Fatal("a dealt port is not on the coast")
				}
				if rows.Len() != len(want) || len(want) != 1+3*(2*5+1) {
					t.Fatal(rows.Len(), len(want))
				}
				for i, expected := range want {
					if row, _ := starlark.AsString(rows.Index(i)); row != expected {
						t.Fatalf("row %d: %s vs %s", i, row, expected)
					}
				}
			})
		}
	}
}

// specscore:verifies feature/local-match#ac:dealt
func TestDealtProfiles(t *testing.T) {
	th, names := dealtRules(t, "standard")
	_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "profiles.star", `
def robbers():
    for board in BOARDS:
        for iron in [False,True]:
            asked = choice(board[0],board[1],board[2][:])
            s = play(None,"start",["standard","off",3,"place",{"untilWon":10},asked,"robber"],yes,None,None,packs(False,iron))
            if s["robber"] != (-1 if iron else board[0].index(-1)) or not s["robberOnline"]:
                fail("robber left the dealt desert",s["robber"])
            # The caller keeps its lists. Changing them must not reach the match.
            before = str([s["terrain"],s["market"]["ports"]])
            asked[1][0][0],asked[1][0][1] = 9,99
            asked[2][0] = 9
            if str([s["terrain"],s["market"]["ports"]]) != before:
                fail("match shares the caller's island")

def decks():
    for board in BOARDS:
        for iron in [False,True]:
            city, seen = provider(), []
            def progress(s,op,orders):
                seen.append([[t[:] for t in s["terrain"]],op,orders])
                s["progress"],s["cards"] = {},[0]*len(s["score"])
            city["progress"] = progress
            orders = [list(range(18)) for _ in range(3)]
            s = play(None,"start",["expansion","off",3,"place",{"untilWon":13},choice(*board),orders],yes,None,None,packs(False,iron),city)
            if seen != [[s["terrain"],"init",orders]]:
                fail("decks were dealt before the island was final")

robbers()
decks()
`, names)
	if err != nil {
		t.Fatal(err)
	}
}

// specscore:verifies feature/local-match#ac:dealt
func TestRejectInvalidDealtIsland(t *testing.T) {
	th, names := dealtRules(t, "standard")
	edits, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "edits.star", `
F, N, K = BOARDS[0]
T = choice(F,N,K)[1]
def edit(xs,i,v):
    return xs[:i]+[v]+xs[i+1:]
`, names)
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range edits {
		names[name] = value
	}
	for _, bad := range []string{
		`["dealt",0,-1]`, `["dealt",[],K]`, `["Dealt",T,K]`, `["dealt",T,K,1]`, `["dealt",T]`, `("dealt",T,K)`,
		`["dealt",T,K[:8]]`, `["dealt",T,K+[-1]]`, `["dealt",T,edit(K,0,0)]`, `["dealt",T,edit(K,0,3)]`,
		`["dealt",T,edit(K,5,False)]`, `["dealt",T,None]`,
		`choice(edit(F,0,3),N,K)`, `choice(edit(F,0,4),N,K)`, `choice(edit(F,0,"5"),N,K)`, `choice(edit(F,4,False),N,K)`,
		`choice(F,edit(N,0,7),K)`, `choice(F,edit(N,0,5),K)`, `choice(F,edit(N,0,4.0),K)`, `choice(F,edit(edit(N,0,0),18,4),K)`,
		`["dealt",edit(T,0,[5,4,0]),K]`, `["dealt",edit(T,0,None),K]`, `["dealt",tuple(T),K]`, `["dealt",T+[[5,4]],K]`,
	} {
		_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "reject.star", fmt.Sprintf(`island("standard",False,False,%s)`, bad), names)
		if err == nil || !strings.HasSuffix(err.Error(), "bad start island") {
			t.Fatalf("%s: %v", bad, err)
		}
	}
}
