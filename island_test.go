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
