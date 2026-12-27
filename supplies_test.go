package standard

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// Exercise the current four-slot Farm setup contract and Iron World's price
// hooks. The host checks these same calls against its actual provider pins.
const suppliesFixture = mockCity + turnHelpers + `
def farm_setup(s):
    s["farms"] = [0]*19
    s["cost"]["farm"] = [1,1,1,0]
    for hand in s["bank"][1:]:
        hand[2] = 1
    return {}

def iron_setup(s):
    for k in ["city","recruit"]:
        s["cost"][k][3] = 1
    for hand in s["bank"][1:]:
        hand[3] = 1
    return centre_iron(s)

def no_offers(s):
    return []
def noop(*args):
    pass
def resource(id,setup):
    return {"id":id,"setup":setup,"permit":yes,"produce":noop,"offers":no_offers,"apply":noop}
def packs(farm,iron):
    return ([resource("farm",farm_setup)] if farm else []) + ([resource("iron-world",iron_setup)] if iron else [])

def player(mode,ext):
    return play(None,"start",[mode,"off",2,"place"],yes,None,None,ext,provider())
def do(s,ext,m):
    play(s,"step",s["menu"].index(m),yes,None,None,ext,provider())
def roll_build(s,ext):
    dice = [1,2] + ([6] if s["mode"] == "expansion" else [])
    play(s,"roll",dice,yes,None,None,ext,provider())

def check_fields(s,ext):
    # Isolate a settlement on each tile. A second tile sharing the same
    # corner cannot have the same pip, even when providers are selected.
    for i,(kind,pip) in enumerate(s["terrain"]):
        state = dict(s)
        state["bank"] = [[],[0]*6,[0]*6]
        state["sites"] = s["sites"][:]
        state["sites"][s["tiles"][i][0]] = [2,1,[]]
        state["die"] = pip
        produce(state,ext)
        if state["bank"] != [[],[0]*6,[int(k==kind) for k in range(6)]]:
            fail("wrong field payment",i)

def check_centre(mode,ext,iron):
    s = player(mode,ext)
    if s["terrain"][9] != ([3,5] if iron else [-1,0]) or s["odds"][9] != (4 if iron else 0):
        fail("wrong centre")
    if [sum_coords(s,axis) for axis in [0,1]] != [0,0]:
        fail("tile 9 is not central")
    # Seat two's second home touches both hills (4,5) and the centre (9).
    for v in [0,51]:
        do(s,ext,["settle",v])
        do(s,ext,s["menu"][0])
    do(s,ext,["city" if mode == "expansion" else "settle",18])
    if s["bank"][2] != [1,1,1,int(iron),1,1]:
        fail("premature second home grant")
    do(s,ext,s["menu"][0])
    if s["bank"][2] != [1,1,3,2*int(iron),1,1]:
        fail("wrong second home grant",s["bank"][2])
    # No production hook may receive a desert, even on a synthetic zero.
    s["die"] = 5 if iron else 0
    produce(s,[{"produce":record}],{"produce":record})
    if s["bank"][2] != [1,1,3,3*int(iron),1,1] or s.get("calls",[]) != ([1,1,9,9,18,18] if iron else []):
        fail("wrong centre production",s["bank"],s.get("calls",[]))

def sum_coords(s,axis):
    total = 0
    for v in s["tiles"][9]:
        total += s["coords"][v][axis]
    return total

def record(s,i):
    s.setdefault("calls",[]).append(i)

def build(s,ext,iron):
    for i,(v,a,b) in enumerate([(22,17,22),(31,31,36),(39,39,44),(14,9,14)]):
        do(s,ext,["city" if s["mode"]=="expansion" and i>=2 else "settle",v])
        do(s,ext,["road",a,b])
    # After the white-die supplement this covers exactly three builds.
    s["bank"][1] = [0,2,2,int(iron),3,1]
    roll_build(s,ext)
    for move,price in [
        (["road",12,17],[1,0,1,0,0,0]),
        (["settle",12],[1,0,1,0,1,1]),
        (["city",12],[0,3,0,int(iron),2,0]),
    ]:
        hand = s["bank"][1]
        for j,cost in enumerate(price):
            if cost:
                held = hand[j]
                hand[j] = cost-1
                if move in menu(s,yes,None,ext,provider() if s["mode"]=="expansion" else None):
                    fail("offered unaffordable build",move,j)
                hand[j] = held
        before = hand[:]
        do(s,ext,move)
        if s["bank"][1] != [held-price[i] for i,held in enumerate(before)]:
            fail("wrong debit",move)
    if s["bank"][1] != [0]*6 or s["sites"][12][:2] != [1,2]:
        fail("unspent supplies or missing city",s["bank"][1])
    city = provider() if s["mode"] == "expansion" else None
    if city != None:
        # A recruit and a promotion use no wood. Only recruitment spends iron.
        s["bank"][1] = [0,2,0,int(iron),0,2]
        s["menu"] = menu(s,yes,None,ext,city)
        do(s,ext,["recruit",22])
        if s["bank"][1] != [0,1,0,0,0,1]:
            fail("wrong knight recruitment price")
        do(s,ext,["promote",22,1])
        if s["bank"][1] != [0]*6 or s["sites"][22][2] != [[1,2]]:
            fail("wrong promotion price")
    # Two opening roads and one regular road have been used.
    s["bank"][1] = [14,0,14,0,0,0]
    s["menu"] = menu(s,yes,None,ext,city)
    if s["stock"][1] != 12:
        fail("wrong remaining roads")
    for _ in range(12):
        do(s,ext,[m for m in s["menu"] if m[0] == "road"][0])
    if s["stock"][1] or any([m[0] == "road" for m in s["menu"]]):
        fail("sixteenth road offered")
    eliminate(s,1)
    if s["lost"][1] != 15 or s["stock"][1] != 0:
        fail("lost roads refunded")

def price_rows(mode):
    rows = []
    for farm in [False,True]:
        for iron in [False,True]:
            ext = packs(farm,iron)
            s = player(mode,ext)
            if s["bank"] != [[]]+[[1,1,1,int(iron),1,1]]*2:
                fail("wrong starting cards")
            rows.append(str(s["bank"][1]))
            rows.append(str([kind for kind,pip in s["terrain"]]))
            for kind in [0,1,2,4,5]:
                if len({n:True for k,n in s["terrain"] if k == kind}) < 2:
                    fail("insufficient production totals",kind)
            check_fields(s,ext)
            check_centre(mode,ext,iron)
            for k,price in s["cost"].items():
                rows.append("%s %s" % (k,price))
                for i in range(6):
                    less = price[:]
                    less[i] = max(0,less[i]-1)
                    rows.append("true" if affordable(less,price) else "false")
            build(s,ext,iron)
    return rows

def damaged(key,vector):
    s = player("standard",[])
    if key == "bank":
        s["bank"][2] = vector
    else:
        s["cost"][key] = vector
    command(s,"step",0)
def bad_overlay(s):
    return {1:3}
def bad_legacy_resource(s):
    return {1:4}
def legacy(ext):
    return play(None,"start",["standard","off",2],yes,None,None,ext)
def old_farm(s):
    return {i:2 for i in [4,5,7,11,13,14]}
def old_iron(s):
    return {i:3 for i in [3,6,12,15]}
def check_legacy():
    ext = [resource("farm",old_farm),resource("iron-world",old_iron)]
    s = legacy(ext)
    if "odds" in s:
        fail("fixed fixture given two-dice odds")
    for i,(resource_id,pip) in enumerate(s["terrain"]):
        kind = old_farm(s).get(i,old_iron(s).get(i,i%2))
        if resource_id != kind or pip != 1+min(i,18-i)%6:
            fail("changed single-die fixture",i)
check_legacy()
def bad_price(s):
    s["cost"]["farm"] = [1,1,1,0,0]
    return {}
`

// specscore:verifies feature/local-match#ac:supplies
// specscore:verifies feature/local-match#ac:placement
func TestPlacedSupplies(t *testing.T) {
	for _, mode := range []string{"standard", "expansion"} {
		t.Run(mode, func(t *testing.T) {
			compareFixture(t, "supplies", suppliesFixture+"\nrows = price_rows('"+mode+"')\n", 4*2+2*(13+14)*7)
		})
	}
}

// specscore:verifies feature/local-match#ac:supplies
func TestInvalidSupplies(t *testing.T) {
	th := &starlark.Thread{Name: "supplies"}
	g, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	f, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "supplies.star", suppliesFixture, g)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ script, want string }{
		{`damaged("bank",[1,1,1,0,1])`, "invalid resource vector"},
		{`damaged("bank",[1,1,1,1,1,1])`, "invalid resource vector"},
		{`damaged("bank",[1,1,1,0,1,-1])`, "invalid resource vector"},
		{`damaged("city",[0,3,0,1,2,0])`, "invalid resource vector"},
		{`damaged("settle",[1,0,1,0,True,1])`, "invalid resource vector"},
		{`player("standard",[resource("farm",bad_overlay)])`, "invalid resource overlay"},
		{`legacy([resource("farm",bad_legacy_resource)])`, "invalid resource"},
		{`player("standard",[resource("farm",old_farm)])`, "invalid resource overlay"},
		{`player("standard",[resource("iron-world",old_iron)])`, "invalid resource overlay"},
		{`player("standard",[resource("farm",bad_price)])`, "invalid resource vector"},
	} {
		_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "reject.star", tc.script, f)
		if err == nil || !strings.HasSuffix(err.Error(), tc.want) {
			t.Fatalf("%s: %v", tc.script, err)
		}
	}
}
