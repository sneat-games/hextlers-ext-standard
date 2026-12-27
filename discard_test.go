package standard

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// specscore:verifies feature/local-match#ac:discard
func TestDiscardModel(t *testing.T) {
	compareFixture(t, "discard", `
def debit(hand,moves,index):
    s = {"bank":[[],hand[:6]], "goods":[[],hand[6:]], "p":1, "discard":2, "menu":moves}
    discard_one(s,index)
    if s["discard"] != 1:
        fail("debt not reduced")
    return wallet(s,1)
def cycle(n,roller,mask):
    hands = [[]] + [[8+2*i if (mask//(1<<i))%2 else 7]+[0]*5 for i in range(n)]
    s = {"p":roller, "score":[0]+[1]*n, "bank":hands, "limits":[0]+[7]*n}
    seven(s)
    result = []
    for _ in range(n):
        if s["discard"]:
            result.append([s["p"],s["discard"]])
            respond(s)
    if s["discard"] or s["p"] != roller or s["roller"] or s["queue"]:
        fail("roller not restored")
    return str(result)
def vectors():
    rows = [str(due([count],limit,alive)) for limit in [7,9,11,13] for alive in [False,True] for count in range(20)]
    for wood in range(4):
        for iron in range(4):
            for cloth in range(4):
                hand = [wood,0,0,iron,0,0,0,0,cloth]
                moves = discard_menu(hand)
                after = [debit(hand,moves,i) for i in range(len(moves))]
                rows.append("%s %s" % ([m[1] for m in moves],after))
    for n in range(2,5):
        for roller in range(1,n+1):
            for mask in range(1<<n):
                rows.append(cycle(n,roller,mask))
    return rows
rows = vectors()
`, 160+64+96)
}

// specscore:verifies feature/local-match#ac:discard
// specscore:verifies feature/local-match#ac:city-economy
func TestSeven(t *testing.T) {
	kernel, err := starlark.ExecFileOptions(&syntax.FileOptions{}, &starlark.Thread{}, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	const examples = mockCity + turnHelpers + `
def debts():
    s = opened()
    s["p"] = 2
    s["bank"] = [[],[0]*6,[3,0,0,0,3,2]]
    s["goods"][1] = [0,1,8]
    command(s,"roll",[6,1,1])
    return s
def trial():
    s = debts()
    if s["bank"][2] != [3,0,0,0,3,2] or s["menu"] != [["discard",0],["discard",4],["discard",5]]:
        fail("paid income or wrong priorities")
    if s["discard"] != 4 or s["roller"] != 2 or s["awards"] != [2]:
        fail("event or debt")
    for k in [5,4,0,4]:
        select(s,["discard",k])
    if s["p"] != 1 or s["discard"] != 4 or s["menu"] != [["discard",8],["discard",7]]:
        fail("commodity-only hand")
    for _ in range(4):
        command(s,"step",0)
    if s["goods"][1] != [0,1,4] or s["bank"][2] != [2,0,0,0,1,1] or s["cards"] != [0,0,1]:
        fail("wrong final hand")
    if s["turn"] != 1 or s["p"] != 2 or s["discard"] or s["menu"][0] != ["wait"] or s["die"] != 7:
        fail("turn not restored")
    s = opened()
    v = [i for i,(owner,base,_) in enumerate(s["sites"]) if owner == 1 and base == 2][0]
    s["walls"][v] = 1
    s["bank"] = [[],[9]+[0]*5,[0]*6]
    command(s,"roll",[1,6,6])
    if s["limits"] != [0,9,7] or s["discard"] or s["bank"][1][0] != 9:
        fail("safe threshold")
    command(s,"step",0)
    if s["p"] != 2:
        fail("second seat should be able to take the city")
    command(s,"roll",[4,1,6])
    select(s,["attack"])
    if s["walls"][v] != 0 or s["limits"] != [0,7,7]:
        fail("siege did not remove wall and protection")
def inject(s):
    return [s["injected"]]
def invalid(m,extra=False):
    s,city = opened(),provider()
    s["injected"] = m
    if extra:
        menu(s,yes,campaign,[{"offers":inject}],city)
    else:
        city["offers"] = inject
        menu(s,yes,campaign,[],city)
def duplicate(s):
    return [["wall",0],["wall",0]]
def wrong_owner(p):
    s = opened()
    v = [i for i,(owner,base,_) in enumerate(s["sites"]) if owner == 1 and base == (2 if p == 2 else 1)][0]
    s["walls"][v] = p
    check_city(s)
def invalid_limit(s,p):
    return s["invalid"]
def bad_limit(n):
    s = opened()
    s["invalid"] = n
    set_limits(s,{"limit":invalid_limit})
def both(s):
    return [["wall",0],["improve",0,1]]
def route(s,m):
    s["applied"] = m
    s["bank"][s["p"]][2] -= 2
def check_dispatch():
    s,city = opened(),provider()
    s["bank"][1][2] = 2
    city.update({"offers":both,"apply":route})
    play(s,"roll",[4,1,6],yes,campaign,resolve,[],city)
    if ["wall",0] not in s["menu"] or ["improve",0,1] not in s["menu"]:
        fail("cross-kind collision")
    play(s,"step",s["menu"].index(["wall",0]),yes,campaign,resolve,[],city)
    if s["applied"] != ["wall",0] or s["bank"][1][2] != 0:
        fail("wrong wall payment path")
`
	for script, want := range map[string]string{
		`s=opened(); s["walls"].pop(); check_city(s)`: "invalid walls",
		"wrong_owner(1)":            "invalid wall owner",
		"wrong_owner(2)":            "invalid wall owner",
		"bad_limit(-1)":             "invalid hand limit",
		"bad_limit(True)":           "invalid hand limit",
		"bad_limit(9.0)":            "invalid hand limit",
		"trial(); check_dispatch()": "",
		`command(debts(),"market",["bank",9,[0]*9,[0]*9])`:     "discard required",
		`command(debts(),"roll",[1,2,6])`:                      "discard required",
		`command(debts(),"step",-1)`:                           "stale or invalid discard",
		`s=debts(); s["menu"]=[["wait"]]; command(s,"step",0)`: "stale or invalid discard",
		`invalid(["wall",True])`:                               "invalid city offer",
		`invalid(["wall",54])`:                                 "invalid city offer",
		`invalid(["wall",-1])`:                                 "invalid city offer",
		`invalid(["wall",1,2])`:                                "invalid city offer",
		`invalid(["discard",0])`:                               "invalid city offer",
		`invalid(["wall",0],True)`:                             "reserved offer",
		`invalid(["discard",1],True)`:                          "reserved offer",
		`city=provider();city["offers"]=duplicate;menu(opened(),yes,campaign,[],city)`: "invalid city offer",
	} {
		th := &starlark.Thread{Name: "seven"}
		th.SetMaxExecutionSteps(2000000)
		_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "seven.star", examples+script, kernel)
		if (err != nil) != (want != "") || err != nil && !strings.Contains(err.Error(), want) {
			t.Fatalf("%s, expected %q, got %v", script, want, err)
		}
	}
}
