package standard

import (
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// specscore:verifies feature/local-match#ac:displace
func TestDisplaceAWeakerKnight(t *testing.T) {
	compareFixture(t, "displace", progressTurnFixture+`
def flags():
    return [False,True]
def text(value):
    return "true" if value else "false"

# The model's five corners. Seat one walks from 0. A corner holds nothing, an
# own piece or a rival knight.
def small(rank,stands):
    sites = [[1,0,[[1,rank]]]]
    for v,stand in enumerate(stands):
        own = [1,1,[]] if v%2 else [1,0,[[v+2,3]]]
        sites.append([[0,0,[]],own,[2,0,[[v+2,1]]],[2,0,[[v+2,2]]]][stand])
    return {"classic":True,"combat":"off","p":1,"sites":sites,"roads":[[0,1,1],[1,2,1],[2,3,1],[1,4,1],[0,3,2]],
            "mobile":{"1":True},"progress":{"active":{"1":True}}}
def compare():
    out = [text(can_displace(home,rank,standing,guards)) for home in flags() for rank in [1,2,3]
           for standing in flags() for guards in [[],[1],[2],[3],[1,1]]]
    for rank in [1,2,3]:
        for one in range(4):
            for two in range(4):
                for three in range(4):
                    for four in range(4):
                        out.append(str([m[2] for m in knight_displacements(small(rank,[one,two,three,four]))]))
    return out

def displacer():
    city = selected_city()
    ordinary = city["progress"]
    def progress(s,op,arg):
        if op == "displaced":
            s["p"],s["progressPhase"] = arg[0],"retreat"
            s["progress"]["pending"] = arg[1:]
            s["menu"] = [["progress-retreat",RETREAT]]
        elif op == "step" and s["progressPhase"] == "retreat":
            v,unit = s["menu"][0][1],s["progress"]["pending"][1]
            if v >= 0:
                s["sites"][v] = [s["p"],0,[unit]]
            s["p"],s["progressPhase"],s["menu"] = 1,"",[]
        else:
            return ordinary(s,op,arg)
    city["progress"] = progress
    return city
RETREAT = 8

def rolled(combat="off",classic=True,guards=[[2,1]]):
    # Seat one's knights 1 (rank two) at 0 and 3 (not ready) at 12, an own
    # home at 3 on the way, and seat two's knight 2 at 7.
    s = open_decks()
    finish_opening(s)
    advance(s)
    s["combat"] = combat
    if classic:
        s["classic"] = True
    s["sites"] = [[0,0,[]] for _ in s["sites"]]
    s["sites"][0],s["sites"][3],s["sites"][7] = [1,0,[[1,2]]],[1,1,[]],[2,0,guards]
    s["sites"][12],s["sites"][53] = [1,0,[[3,3]]],[2,1,[]]
    s["roads"] = [[0,3,1],[3,7,1],[7,12,1],[4,8,2]]
    s["progress"]["active"] = {"1":True,"2":True}
    run(s,"roll",[3,3,6])
    return s
def run(s,op,arg):
    play(s,op,arg,yes,lambda s,ask: [],resolve,[],displacer())
def offers(s,**change):
    s = dict(s,**change)
    return [m for m in menu(s,yes,lambda s,ask: [],[],displacer()) if m[0] == "displace"]
def expect(name,got,want):
    if got != want:
        fail(name,got,want)
def check():
    m = ["displace",0,7,1]
    for combat in ["off","on"]:
        s = rolled(combat)
        expect("offer",offers(s),[m])
        bank,turn = [hand[:] for hand in s["bank"]],s["turn"]
        run(s,"step",s["menu"].index(m))
        expect("taken",[s["sites"][0],s["sites"][7],s["progress"]["active"]],[[0,0,[]],[1,0,[[1,2]]],{"2":True}])
        expect("rival decides",[s["p"],s["progressPhase"],s["progress"]["pending"]],[2,"retreat",[7,[2,1]]])
        expect("maneuver",s["maneuvered"],combat == "on")
        run(s,"step",0)
        expect("retreated",[s["sites"][8],s["progress"]["active"]],[[2,0,[[2,1]]],{"2":True}])
        expect("same turn",[s["p"],s["turn"],s["die"],s["bank"],s["menu"][0]],[1,turn,6,bank,["wait"]])
        # Readied again, it still waits for the next turn.
        s["progress"]["active"]["1"] = True
        s["sites"][8],s["sites"][3] = [0,0,[]],[2,0,[[2,1]]]
        expect("once",offers(s),[])
    s = rolled()
    # The knight at 12 was not ready before the roll.
    s["progress"]["active"]["3"] = True
    expect("too late",offers(s),[m])
    s["mobile"]["3"] = True
    expect("two knights",offers(s),[m,["displace",12,7,3]])
    expect("no longer ready",offers(s,progress=dict(s["progress"],active={"3":True})),[["displace",12,7,3]])
    # An equal or stronger knight, two knights together, and a home stay.
    for guards in [[[2,2]],[[2,3]],[[2,1],[4,1]]]:
        expect("stays",offers(rolled(guards=guards)),[])
    s = rolled("on")
    s["sites"][7][1] = 1
    expect("home",offers(s),[])
    s = rolled("on")
    s["sites"][0][1] = 1
    expect("from a home",offers(s),[])
    for lock in ["recruited","maneuvered"]:
        expect(lock,offers(rolled("on"),**{lock:True}),[])
    expect("recruit without Conquestor",offers(rolled(),recruited=True),[m])
    # Rival roads, a gap and a rival piece on the way do not connect.
    expect("rival road",offers(rolled(),roads=[[0,3,1],[3,7,2]]),[])
    s = rolled()
    s["sites"][3] = [2,0,[[4,3]]]
    expect("rival on the way",offers(s),[])
    # One of two knights on a corner leaves the other behind.
    s = rolled("on")
    s["sites"][0][2].append([5,1])
    s["menu"] = menu(s,yes,lambda s,ask: [],[],displacer())
    run(s,"step",s["menu"].index(m))
    expect("stays behind",s["sites"][0],[1,0,[[5,1]]])
    # Earlier games never get the offer.
    s = rolled(classic=False)
    expect("earlier rules",[m for m in s["menu"] if m[0] == "displace"],[])

rows = compare()
check()
`, 60+3*256)
}

// The award is counted after both knights have moved.
// specscore:verifies feature/local-match#ac:displace
func TestDisplacementCountsRoutesOnce(t *testing.T) {
	const script = `
RETREATS = [0]
def moving_city():
    city = route_city()
    ordinary = city["progress"]
    def progress(s,op,arg):
        if op == "displaced":
            s["p"],s["progressPhase"],s["progress"]["pending"] = arg[0],"retreat",arg[1:]
            s["menu"] = [["progress-retreat",RETREATS[0]]]
        elif op == "step" and s["progressPhase"] == "retreat":
            s["sites"][s["menu"][0][1]] = [s["p"],0,[s["progress"]["pending"][1]]]
            s["p"],s["progressPhase"],s["menu"] = s["progressActor"],"",[]
        else:
            return ordinary(s,op,arg)
    city["progress"] = progress
    return city
def go(s,op,arg):
    play(s,op,arg,yes,campaign,route_resolve,[],moving_city())
def check():
    # Seat two's knight at 12 cuts the trail of seat one. It leaves 12 for 17
    # and the displaced knight of seat three returns to 12.
    for back,want in [(12,[0,3,3,2]),(23,[0,6,3,2])]:
        RETREATS[0] = back
        s = route_board("expansion","off",[PATH,[12,17,22,28],[17,23,29]],[0,28,29])
        s["classic"] = True
        s["sites"][12],s["sites"][17],s["serial"] = [2,0,[[1,2]]],[3,0,[[2,1]]],2
        refresh_scores(s,moving_city(),None)
        s["progress"]["active"] = {"1":True}
        move_second(s)
        before = s["route"]["lengths"][:]
        go(s,"step",s["menu"].index(["displace",12,17,1]))
        if s["p"] != 3 or s["route"]["lengths"] != before or s["route"]["holder"]:
            fail("counted before the retreat",s["route"])
        go(s,"step",0)
        if s["route"]["lengths"][1] != want[1] or s["route"]["holder"] != (1 if want[1] >= 5 else 0) or s["p"] != 2:
            fail("route after the retreat",back,s["route"])
        if s["score"][1] != (3 if want[1] >= 5 else 1):
            fail("award",s["score"])
check()
`
	thread := &starlark.Thread{Name: "displacement routes"}
	policy, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "routes.star", longestRouteFixture+script, policy); err != nil {
		if evaluation, ok := err.(*starlark.EvalError); ok {
			t.Fatal(evaluation.Backtrace())
		}
		t.Fatal(err)
	}
}
