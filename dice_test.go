package standard

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// specscore:verifies feature/local-match#ac:dice
// specscore:verifies feature/local-match#ac:timber
func TestDice(t *testing.T) {
	const fixture = mockCity + turnHelpers + `
def sample(base,mode,dice):
    # Synthetic homes isolate white-die knight income and a single port site.
    s = dict(base)
    s["sites"] = base["sites"][:]
    s["bank"] = [[],[0]*6,[0]*6]
    s["market"] = dict(base["market"])
    s["cards"] = [0,0,0]
    if mode == "expansion":
        s["goods"],s["events"],s["paid"] = [[],[0,0,0],[0,0,0]],[],[]
    s["opening"],s["score"] = 0,[0,1,1]
    s["sites"][6],s["sites"][47] = [1,1,[[1,2]]],[2,1,[]]
    command(s,"roll",dice)
    paid = [i for i,t in enumerate(s["terrain"]) if t[1] == s["die"]]
    report = [dice[0],s["die"]]
    if s["dice"] != dice:
        fail("lost face")
    if mode == "expansion":
        if s["events"] != [[dice[1],dice[2],0]] or s["paid"] != paid:
            fail("event dispatch ordering")
        report.extend(s["events"][0][:2])
    elif s["awards"] or any(s["cards"]):
        fail("unexpected event")
    return "%s %s %s %s" % (s["dice"],report,s["bank"][1],paid)

def issue(s,red,event):
    s["cards"] = s["next"]
    s["awards"] = s["grant"]

def check_report(p,mask):
    s = start("expansion","off",3)
    begin_placement(s)
    s["p"],s["score"] = p,[0,1,1,1]
    s["next"] = [0]+[(mask//n)%2 for n in [1,2,4]]
    s["grant"] = [i for i in [p,p%3+1,(p+1)%3+1] if s["next"][i]]
    award_cards(s,{"event":issue},1,1)
    return str(s["awards"])

def board(iron):
    extras = [{"id":"iron-world","setup":centre_iron}] if iron else []
    s = play(None,"start",["standard","off",2,"place"],yes,None,None,extras)
    tokens = [t[1] for t in s["terrain"]]
    if sorted(tokens) != sorted([2,3,3,4,4,5,5,6,6,8,8,9,9,10,10,11,11,12] + [7 if iron else 0]):
        fail("missing or repeated token")
    for i,face in enumerate(tokens):
        for j in range(i):
            if any([v in s["tiles"][i] for v in s["tiles"][j]]):
                if face == tokens[j] or (face in (6,8) and tokens[j] in (6,8)):
                    fail("adjacent repeated or high odds")
    return [str(tokens),str(s["odds"])]
def all_rolls():
    out = board(False)+board(True)
    for mode in ["standard","expansion"]:
        base = play(None,"start",[mode,"off",2,"place"],yes,None,None,[],provider())
        for white in range(1,7):
            for red in range(1,7):
                for event in (range(1,7) if mode == "expansion" else [0]):
                    out.append(sample(base,mode,[white,red]+([event] if event else [])))
    for p in [1,2,3]:
        for mask in range(8):
            out.append(check_report(p,mask))
    return out

def handover():
    s = opened()
    dice = [2,5,2]
    s["bank"] = [[],[0]*6,[0]*6]
    command(s,"roll",dice)
    dice[0] = 4
    if s["dice"] != [2,5,2] or s["paid"] or s["awards"] != [2] or s["cards"] != [0,0,1]:
        fail("seven must skip tile income but dispatch the event")
    command(s,"step",0)
    if s["die"] or s["dice"] or s["awards"] or not s["before"] or s["p"] != 2:
        fail("event was not cleared on rotation")
    command(s,"step",0)
    command(s,"roll",[3,5,1])
    if s["awards"] or s["cards"] != [0,0,1] or s["paid"] != [0,7]:
        fail("duplicate award, stale roll or incorrect production")
    if s["events"] != [[5,2,0],[5,1,0]]:
        fail("wrong red face or extra event")
    select(s,["attack"])
    if s["die"] or s["dice"] or s["awards"] or s["won"] != 2:
        fail("game over must clear dice")

rows = all_rolls()
handover()
`
	compareFixture(t, "dice", fixture, 4+36+216+24)
}

// specscore:verifies feature/local-match#ac:dice
// specscore:verifies feature/local-match#ac:timber
func TestInvalidDice(t *testing.T) {
	th := &starlark.Thread{Name: "invalid-dice"}
	th.SetMaxExecutionSteps(4000000)
	g, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	const fixture = mockCity + turnHelpers + `
def bad_dice(mode,faces):
    s = play(None,"start",[mode,"off",2,"place"],yes,None,None,[],provider())
    for i in range(8):
        command(s,"step",0)
    command(s,"roll",faces)
def missing_hook():
    city = provider()
    city.pop("event")
    play(None,"start",["expansion","on",2,"place"],yes,campaign,resolve,[],city)
def deny(s,r,e):
    s["cards"] = s["new"]
    s["awards"] = s["grant"]
def bad_report(cards,awards,old=0,dead=False):
    s = opened()
    if dead:
        s["score"][1] = 0
    s["cards"][1] = old
    s["new"],s["grant"] = cards,awards
    city = provider()
    city["event"] = deny
    play(s,"roll",[1,6,1],yes,campaign,resolve,[],city)
`
	f, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "invalid-dice.star", fixture, g)
	if err != nil {
		t.Fatal(err)
	}
	reject := func(script, want string) {
		t.Helper()
		// Each independent command receives its own budget.
		attempt := &starlark.Thread{Name: "reject"}
		attempt.SetMaxExecutionSteps(4000000)
		_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, attempt, "reject.star", script, f)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: %v", script, err)
		}
	}
	for _, mode := range []string{"standard", "expansion"} {
		for _, bad := range []string{"None", "4", "[]", "[1]", "[0,6]", "[4,7]", "[1,2,3,4]", "[1,1.0]", "[4,6,0]", "[7,2,3]", "[4,True,6]", "[4,6,'1']"} {
			reject("bad_dice('"+mode+"',"+bad+")", "invalid dice")
		}
	}
	reject(`bad_dice("standard",[1,2,3])`, "invalid dice")
	reject(`bad_dice("expansion",[1,2])`, "invalid dice")
	reject("missing_hook()", "missing city provider")
	reject("bad_report([0,2,0],[1])", "invalid event cards")
	reject("bad_report([0,1,0],[True])", "invalid event cards")
	reject("bad_report([0,1,1],[2,1])", "wrong awards")
	reject("bad_report([0,1,0],[])", "wrong awards")
	reject("bad_report([0,1,0],[1,1])", "wrong awards")
	reject("bad_report([0,1,0],[1],1)", "wrong awards")
	reject("bad_report([0,0,0],[],1)", "invalid grant")
	reject("bad_report([0,1,0],[1],0,True)", "invalid grant")
}
