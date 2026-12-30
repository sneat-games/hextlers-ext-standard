package standard

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

const developmentFixture = suppliesFixture + `
def dev_open(order=list(range(25)),goal=10):
    arg = ["standard","off",2,"place",goal,["center",0,-1],{"development":order}]
    s = play(None,"start",arg,yes,campaign,resolve)
    for _ in range(8):
        command(s,"step",0)
    command(s,"roll",[1,2])
    return s

def dev_ready(card):
    s = dev_open()
    d = s["development"]
    d["pile"].remove(card)
    d["hands"][1].append(card)
    s["cards"][1] = 1
    s["menu"] = menu(s,yes,campaign,[])
    return s

def dev_play(s,card):
    select(s,["development-play",card])

def buy():
    s = dev_open()
    d = s["development"]
    before = s["bank"][1][:]
    select(s,["development-buy"])
    if s["bank"][1] != [n-DEVELOPMENT_PRICE[i] for i,n in enumerate(before)]:
        fail("wrong purchase price")
    if len(d["pile"]) != 24 or d["hands"][1] != ["patrol"] or s["cards"] != [0,1,0]:
        fail("one private draw")
    if ["development-play","patrol"] in s["menu"]:
        fail("played new card")
    select(s,["wait"])
    command(s,"roll",[1,2])
    select(s,["wait"])
    if not s["before"] or s["die"] != 0:
        fail("missing pre-roll window")
    dev_play(s,"patrol")
    if s["progressPhase"] != "robber-seven" or s["before"]:
        fail("patrol did not start a robber action")
    tile = [i for i,vertices in enumerate(s["tiles"]) if i != s["robber"] and
            any([s["sites"][v][0] == 2 for v in vertices])][0]
    select(s,["progress-robber",tile])
    if s["progressPhase"] != "robber-draw":
        fail("missing blind draw")
    command(s,"step",[0,[0]])
    if s["progressPhase"] or s["die"] or s["menu"] or d["army"][1] != 1:
        fail("must still roll")
    command(s,"roll",[1,2])
    if not s["die"] or d["played"] != [[1,"patrol"]] or s["cards"][1]:
        fail("incorrect patrol history")

def old_and_new():
    s = dev_ready("patrol")
    select(s,["development-buy"])
    if ["development-play","patrol"] not in s["menu"]:
        fail("an older copy must remain playable")
    dev_play(s,"patrol")
    if s["cards"][1] != 1 or s["development"]["new"] != ["patrol"]:
        fail("patrol spent the newly bought card")
    s = dev_open()
    s["bank"][1][4] = 0
    s["menu"] = menu(s,yes,campaign,[])
    if ["development-buy"] in s["menu"]:
        fail("sold without grain")

def resource_effects():
    s = dev_ready("harvest")
    d = s["development"]
    d["hands"][1].append("levy")
    d["pile"].remove("levy")
    s["cards"][1] += 1
    s["menu"] = menu(s,yes,campaign,[])
    before = s["bank"][1][4]
    dev_play(s,"harvest")
    select(s,["development-resource",4])
    select(s,["development-resource",4])
    if s["bank"][1][4] != before+2 or ["development-play","levy"] in s["menu"]:
        fail("repeated harvest or once per turn")
    s = dev_ready("levy")
    before = s["bank"][1][1]+s["bank"][2][1]
    dev_play(s,"levy")
    select(s,["development-resource",1])
    if s["bank"][2][1] or s["bank"][1][1] != before:
        fail("levy broke conservation")

def free_roads():
    s = dev_ready("roadworks")
    bank,stock = s["bank"][1][:],s["stock"][1]
    dev_play(s,"roadworks")
    for _ in range(2):
        if not s["menu"] or any([m[0] != "progress-build" for m in s["menu"]]):
            fail("illegal road")
        command(s,"step",0)
    if s["progressPhase"] or s["bank"][1] != bank or s["stock"][1] != stock-2:
        fail("incorrect free road cost")
    s = dev_ready("roadworks")
    s["stock"][1] = 1
    s["menu"] = menu(s,yes,campaign,[])
    dev_play(s,"roadworks")
    command(s,"step",0)
    if s["progressPhase"] or s["stock"][1]:
        fail("stranded with no roads")

def points():
    s = dev_open([14,15]+[i for i in range(25) if i not in (14,15)],4)
    s["bank"][1] = [3,3,3,0,3,3]
    s["menu"] = menu(s,yes,campaign,[])
    select(s,["development-buy"])
    if s["won"] or s["score"][1] != 2:
        fail("premature reveal")
    select(s,["development-buy"])
    if s["won"] != 1 or s["score"][1] != 4 or s["menu"]:
        fail("missed victory on purchase")
    s = dev_open()
    for army,expected in [([0,2,2],0),([0,3,2],1),([0,3,3],1),([0,3,4],2)]:
        s["development"]["army"] = army
        refresh_scores(s,None,None)
        if s["development"]["leader"] != expected or s["score"] != [0,2+2*int(expected==1),2+2*int(expected==2)]:
            fail("wrong patrol bonus")

def empty():
    s = dev_open()
    s["bank"][1] = [30,30,30,0,30,30]
    s["menu"] = menu(s,yes,campaign,[])
    for _ in range(25):
        select(s,["development-buy"])
    if s["development"]["pile"] or s["cards"][1] != 25 or ["development-buy"] in s["menu"]:
        fail("empty deck sold a card")
`

// specscore:verifies feature/local-match#ac:development
func TestDevelopmentCards(t *testing.T) {
	kernel, err := starlark.ExecFileOptions(&syntax.FileOptions{}, &starlark.Thread{}, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for exercise, want := range map[string]string{
		"old_and_new()":                       "",
		"buy()":                               "",
		"resource_effects()":                  "",
		"free_roads()":                        "",
		"points()":                            "",
		"empty()":                             "",
		"dev_open([0]*25)":                    "bad development order",
		"dev_open([False]+list(range(1,25)))": "bad development order",
		"dev_open(list(range(24)))":           "bad development order",
		`s=dev_ready("harvest");dev_play(s,"harvest");command(s,"step",999)`:                "stale development choice",
		`s=dev_ready("harvest");dev_play(s,"harvest");command(s,"market",[])`:               "progress response required",
		`s=dev_open();s["menu"].append(["development-play","charter"]);command(s,"step",0)`: "stale or invalid choice",
	} {
		t.Run(exercise, func(t *testing.T) {
			thread := &starlark.Thread{Name: "development"}
			thread.SetMaxExecutionSteps(4000000)
			_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "development.star", developmentFixture+exercise, kernel)
			if (err != nil) != (want != "") || err != nil && !strings.Contains(err.Error(), want) {
				if failure, ok := err.(*starlark.EvalError); ok {
					t.Fatal(failure.Backtrace())
				}
				t.Fatalf("expected %q, got %v", want, err)
			}
		})
	}
}
