package standard

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

const levelsFixture = progressTurnFixture + `
OFFERS = [["improve",0,4,0],["improve",0,4,1],["improve",2,1]]

def classic_city(offers=OFFERS,open_barter=True):
    city = selected_city()
    ordinary = city["progress"]
    def progress(s,op,arg):
        if op == "relief":
            s["progress"]["received"] = arg
            seats = [p for p,n in enumerate(arg) if p > 1 and not n]
            if seats:
                s["p"],s["progressPhase"],s["menu"] = seats[0],"relief",[["progress-answer"]]
        elif op == "step" and s["progressPhase"] == "relief":
            s["bank"][s["p"]][5] += 1
            s["p"],s["progressPhase"],s["menu"] = 1,"",[]
        elif op == "step" and arg[0] == ["progress-barter"]:
            s["progress"]["bartered"] = True
        elif op == "choices" and open_barter:
            return [["progress-barter"]]
        else:
            return ordinary(s,op,arg)
    city["progress"] = progress
    city["offers"] = lambda s: [m[:] for m in offers]
    city["permit"] = lambda s,m: m[0] == "improve" or m[0] == "wait"
    def improved(s,m):
        s["progress"]["improved"] = m
    city["apply"] = improved
    return city

def act(s,op,arg,**options):
    return play(s,op,arg,yes,None,None,[],classic_city(**options))

def classic_game(options={"startingCards":"none","classic":True},**changes):
    s = play(None,"start",["expansion","off",3,"place",13,["center",0,-1],[list(range(18))]*3,options],
             yes,None,None,[],classic_city(**changes))
    for _ in range(12):
        act(s,"step",0,**changes)
    act(s,"step",0,**changes)
    return s
`

// specscore:verifies feature/local-match#ac:levels
func TestClassicLevels(t *testing.T) {
	levelsCheck(t, levelsFixture+`
def check():
    s = classic_game()
    # The tile pays seat two. The mock city adds commodities for the roller.
    s["sites"] = [[0,0,[]] for _ in s["sites"]]
    tile = [i for i,(k,pip) in enumerate(s["terrain"]) if pip == 5][0]
    spare = [v for v in range(len(s["sites"])) if not any([v in corners for i,corners in enumerate(s["tiles"]) if s["terrain"][i][1] == 5])]
    s["sites"][s["tiles"][tile][0]] = [2,1,[]]
    s["sites"][spare[0]],s["sites"][spare[1]] = [1,2,[]],[3,1,[]]
    act(s,"roll",[2,3,6])
    if s["progress"]["received"] != [0,2,1,0] or [s["p"],s["progressPhase"]] != [3,"relief"]:
        fail("wrong production report",s["progress"]["received"],s["p"])
    act(s,"step",0)
    if [s["p"],s["progressPhase"],s["die"],s["turn"],s["bank"][3][5]] != [1,"",5,1,1]:
        fail("the roller did not get the turn back")
    if [m for m in s["menu"] if m[0] != "wait"] != OFFERS+[["progress-barter"]]:
        fail("wrong menu",s["menu"])
    bank = s["bank"][1][:]
    act(s,"step",s["menu"].index(["improve",0,4,1]))
    if s["progress"]["improved"] != ["improve",0,4,1] or s["bank"][1] != bank or s["p"] != 1:
        fail("improvement was charged or lost its city")
    act(s,"step",s["menu"].index(["progress-barter"]))
    if not s["progress"]["bartered"] or s["die"] != 5:
        fail("barter did not reach the provider")
    # A seven pays nobody and starts no choice.
    s = classic_game()
    act(s,"roll",[3,4,6])
    if "received" in s["progress"]:
        fail("choice after a seven")
check()
`)
	thread := &starlark.Thread{Name: "levels"}
	globals, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "levels.star", levelsFixture, globals)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ offers, want string }{
		{`[["improve",0,4,0],["improve",0,4,0]]`, "invalid city offer"},
		{`[["improve",0,4,0],["improve",0,4]]`, "invalid city offer"},
		{`[["improve",0,4,0],["improve",0,5,1]]`, "invalid city offer"},
		{`[["improve",0,4,-1]]`, "invalid city offer"},
		{`[["improve",0,4,54]]`, "invalid city offer"},
		{`[["improve",0,4,True]]`, "invalid city offer"},
	} {
		_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "bad.star",
			`act(classic_game(),"roll",[3,4,6],offers=`+tc.offers+`)`, fixture)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v", tc.offers, err)
		}
	}
	// Earlier games refuse the city, the barter command and never ask for a choice.
	for _, source := range []string{
		`act(classic_game({"startingCards":"none"},open_barter=False),"roll",[3,4,6],open_barter=False)`,
		`act(classic_game({"startingCards":"none"},offers=[]),"roll",[3,4,6],offers=[])`,
	} {
		_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "old.star", source, fixture)
		if err == nil || !strings.Contains(err.Error(), "invalid") {
			t.Errorf("%s: %v", source, err)
		}
	}
}

func levelsCheck(t *testing.T, script string) {
	t.Helper()
	thread := &starlark.Thread{Name: "levels"}
	globals, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "check.star", script, globals); err != nil {
		t.Fatal(err)
	}
}

// specscore:verifies feature/local-match#ac:levels
func TestClassicLevelsModel(t *testing.T) {
	compareFixture(t, "levels", levelsFixture+`
def row(items):
    return " ".join([str(x).lower() for x in items])

def model_rows():
    out = []
    offers = [["improve",0,4],["improve",0,4,0],["improve",0,4,1],["improve",0,5,0],["improve",0,4,9],["improve",2,1]]
    for sites in [0,2]:
        for picked in lists(len(offers)):
            tracks = {}
            out.append(row(["offers",sites,picked,all([new_improvement(offers[i],sites,tracks) for i in picked])]))
    cards = [["progress-barter"],["progress-play","a"],["progress-play","b"],["progress-play"]]
    for flag in [False,True]:
        for picked in lists(len(cards)):
            known = {}
            out.append(row(["choices",flag,picked,all([new_card_choice(cards[i],flag,known) for i in picked])]))
    for flag in [False,True]:
        for seven in [False,True]:
            out.append(row(["report",flag,seven,report(flag,seven)]))
    return out

def lists(n):
    # Every sequence of up to three tokens, in the order of the model.
    known = [[]]
    for _ in range(3):
        known = [[]]+[[t]+rest for t in range(n) for rest in known]
    return known

def report(flag,seven):
    s = classic_game({"startingCards":"none","classic":True} if flag else {"startingCards":"none"},open_barter=False,offers=[])
    s["sites"] = [[0,0,[]] for _ in s["sites"]]
    tile = [i for i,(_,pip) in enumerate(s["terrain"]) if pip == 5][0]
    spare = [v for v in range(len(s["sites"])) if not any([v in corners for i,corners in enumerate(s["tiles"]) if s["terrain"][i][1] == 5])]
    s["sites"][s["tiles"][tile][0]] = [2,1,[]]
    s["sites"][spare[0]],s["sites"][spare[1]] = [1,2,[]],[3,1,[]]
    s["bank"] = [[]]+[[n,0,0,0,0,0] for n in [1,2,3]]
    act(s,"roll",[3,4,6] if seven else [2,3,6],open_barter=False,offers=[])
    return s["progress"].get("received","none")
rows = model_rows()
`, 692)
}

// specscore:verifies feature/local-match#ac:levels
// Every theorem of the namespace may use only Lean's three standard axioms.
func TestClassicProofs(t *testing.T) {
	source, err := os.ReadFile("pack/Standard.lean")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(source), "\nnamespace Levels\n")
	body, _, found := strings.Cut(rest, "\nend Levels\n")
	names := regexp.MustCompile(`(?m)^theorem (\w+)`).FindAllStringSubmatch(body, -1)
	if !found || len(names) != 4 {
		t.Fatalf("expected 4 theorems, got %v", names)
	}
	checks := ""
	for _, name := range names {
		checks += "\n#print axioms Levels." + name[1]
	}
	command := exec.Command("lean", "-DwarningAsError=true", "--stdin")
	command.Stdin = strings.NewReader(string(source) + checks + "\n")
	out, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, name := range names {
		pattern := `'Levels\.` + name[1] + `' (does not depend on any axioms|depends on axioms: \[((propext|Classical\.choice|Quot\.sound)(, )?)+\])\n`
		if !regexp.MustCompile(pattern).Match(out) {
			t.Fatalf("unexpected axioms of %s in\n%s", name[1], out)
		}
	}
}
