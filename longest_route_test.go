package standard

import (
	"encoding/json"
	"fmt"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// specscore:verifies feature/local-match#ac:longest-route
func TestLongestRouteModel(t *testing.T) {
	thread := &starlark.Thread{Name: "longest route model"}
	policy, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	call := func(name string, want int, args ...starlark.Value) {
		t.Helper()
		got, err := starlark.Call(thread, policy[name], args, nil)
		if err != nil || got.String() != fmt.Sprint(want) {
			t.Fatalf("%s%v = %v, %v, want %d", name, args, got, err, want)
		}
	}
	rows := model(t, "longest-route")[3:]
	const networkCases = 8
	if len(rows) != networkCases*3+500 {
		t.Fatalf("got %d model rows", len(rows))
	}
	for i := 0; i < networkCases*3; i += 3 {
		var roads [][]int
		var owners []int
		var seat, want int
		if err := json.Unmarshal([]byte(rows[i]), &roads); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(rows[i+1]), &owners); err != nil {
			t.Fatal(err)
		}
		if _, err := fmt.Sscan(rows[i+2], &seat, &want); err != nil {
			t.Fatal(err)
		}
		roadRows := make(starlark.Tuple, len(roads))
		for j, road := range roads {
			roadRows[j] = starlark.Tuple{starlark.MakeInt(road[0]), starlark.MakeInt(road[1]), starlark.MakeInt(road[2])}
		}
		sites := make(starlark.Tuple, len(owners))
		for j, owner := range owners {
			sites[j] = starlark.Tuple{starlark.MakeInt(owner), starlark.MakeInt(min(owner, 1))}
		}
		call("route_length", want, roadRows, sites, starlark.MakeInt(seat))
	}
	for _, row := range rows[networkCases*3:] {
		var a, b, c, incumbent, want int
		if _, err := fmt.Sscan(row, &a, &b, &c, &incumbent, &want); err != nil {
			t.Fatal(err)
		}
		lengths := starlark.NewList([]starlark.Value{starlark.MakeInt(0), starlark.MakeInt(a), starlark.MakeInt(b), starlark.MakeInt(c)})
		call("route_holder", want, lengths, starlark.MakeInt(incumbent))
	}
}

const longestRouteFixture = progressTurnFixture + `
PATH = [0,3,7,12,8,13,9]
RIVALS = [[53,50,46,42,37,32],[51,47,43,38,33,27]]

def route_city():
    city = selected_city()
    city["progress"] = route_progress
    return city

def route_progress(s,op,arg):
    phase = s["progressPhase"]
    if op == "roll" and s["progress"].get("routeQueue"):
        s["progress"]["points"][1] += 1
        s["progressPhase"],s["p"],s["menu"] = "route-reward",2,[["progress-answer"]]
        return
    if op != "step" or phase not in ("route-remove","route-build","route-reward"):
        return progress_policy(s,op,arg)
    move,_ = arg
    if phase == "route-remove":
        a,b,owner = move[1:]
        s["roads"].remove([a,b,owner])
        s["stock"][owner] += 1
        if s["p"] == owner:
            s["progressPhase"],s["menu"] = "route-build",[["progress-build",4,8]]
            return
    elif phase == "route-build":
        a,b = move[1:]
        s["roads"].append([a,b,s["p"]])
        s["stock"][s["p"]] -= 1
    else:
        s["progress"]["points"][s["p"]] += 1
    s["progressPhase"],s["p"],s["menu"] = "",s["progressActor"],[]

def route_command(s,op,arg):
    return play(s,op,arg,yes,campaign,route_resolve,[],route_city())

def route_select(s,move):
    route_command(s,"step",s["menu"].index(move))

def route_resolve(s,move):
    if move == ["attack"]:
        s["sites"][0] = [0,0,[]]

def route_board(mode,combat,paths,homes,goal=30):
    seats = len(paths)
    args = [mode,combat,seats,"place",goal]
    if mode == "expansion":
        args += [["center",0,-1],[list(range(18))]*3]
    s = play(None,"start",args,yes,campaign,route_resolve,[],route_city())
    for i in range(seats*4):
        route_command(s,"step",0)
    # Two free roads may join but no opening can qualify.
    route = s["route"]
    if route["holder"] or any([n not in (1,2) for n in route["lengths"][1:]]):
        fail("opening route invalid",route)
    s["roads"],s["stock"] = [],[0]+[15]*seats
    s["sites"] = [[0,0,[]] for _ in s["sites"]]
    for p,path in enumerate(paths):
        s["sites"][homes[p]] = [p+1,1,[]]
        for i in range(len(path)-1):
            a,b = sorted(path[i:i+2])
            s["roads"].append([a,b,p+1])
            s["stock"][p+1] -= 1
    refresh_scores(s,route_city() if mode == "expansion" else None,None)
    s["bank"] = [[]]+[[3,3,3,0,3,3] for _ in paths]
    return s

def assert_route(s,holder,lengths,scores):
    want = {"holder":holder,"lengths":lengths,"minimum":5,"points":2}
    if s["route"] != want or s["score"] != scores:
        fail("route",s["route"],s["score"],"wanted",want,scores)

def move_second(s):
    s["p"] = 2
    if s["mode"] == "expansion":
        s["progressActor"] = 2
        route_select(s,["wait"])
        route_command(s,"roll",[2,3,1])
    else:
        route_command(s,"roll",[2,3])

def cases():
    legacy = play(None,"start",["standard","off"],yes,None,None)
    if "route" in legacy:
        fail("route state on fixed fixture")

    # Opening roads can join at a site between the same player's two homes.
    s = play(None,"start",["standard","off",2,"place"],yes,None,None)
    for move in (["settle",0],["road",0,3],["settle",53],["road",50,53],
                 ["settle",45],["road",40,45],["settle",7]):
        route_select(s,move)
    assert_route(s,0,[0,1,1],[0,2,2])
    route_select(s,["road",3,7])
    assert_route(s,0,[0,2,1],[0,2,2])

    # Building the fifth road immediately provides the winning points.
    s = route_board("standard","off",[PATH[:5],[22,17,23]],[0,22],4)
    s["sites"][13] = [1,1,[]]
    route_command(s,"roll",[2,3])
    route_select(s,["road",8,13])
    assert_route(s,1,[0,5,2],[0,4,1])
    if s["won"] != 1:
        fail("route win missed",s["won"])

    # Either home or unready knight interrupts passage without destroying roads.
    for move in (["settle",12],["recruit",12]):
        s = route_board("expansion","off",[PATH,[22,17,12]],[0,22])
        move_second(s)
        before = s["roads"][:]
        route_select(s,move)
        assert_route(s,0,[0,3,2],[0,1,2 if move[0] == "settle" else 1])
        if s["roads"] != before or s["progress"]["active"]:
            fail("blocking piece changed roads or readiness")

    # An active knight moving onto a vertex blocks as soon as it deactivates.
    s = route_board("expansion","off",[PATH,[22,17,12]],[0,22])
    s["sites"][17],s["serial"] = [2,0,[[1,1]]],1
    s["progress"]["active"]["1"] = True
    move_second(s)
    route_select(s,["move",17,12,1])
    assert_route(s,0,[0,3,2],[0,1,1])
    if s["progress"]["active"] or s["sites"][12] != [2,0,[[1,1]]]:
        fail("knight did not move and deactivate")
    route_select(s,["activate",12,1])
    if ["move",12,17,1] in s["menu"]:
        fail("same-turn readiness allowed another move")
    route_select(s,["wait"])
    route_select(s,["wait"])
    route_command(s,"roll",[2,3,1])
    route_select(s,["wait"])
    route_select(s,["wait"])
    route_command(s,"roll",[2,3,1])
    route_select(s,["move",12,17,1])
    assert_route(s,1,[0,6,2],[0,3,1])

    # The progress provider publishes the removal before the free rebuild.
    s = route_board("expansion","off",[PATH[:6],[22,17,23]],[0,22])
    route_select(s,["wait"])
    route_command(s,"roll",[2,3,1])
    assert_route(s,1,[0,5,2],[0,3,1])
    s["progressPhase"],s["menu"] = "route-remove",[["progress-remove",8,13,1]]
    before_bank,before_stock = s["bank"][1][:],s["stock"][1]
    route_select(s,["progress-remove",8,13,1])
    assert_route(s,0,[0,4,2],[0,1,1])
    if s["progressPhase"] != "route-build" or s["stock"][1] != before_stock+1:
        fail("missing rebuild or returned stock")
    route_select(s,["progress-build",4,8])
    assert_route(s,1,[0,5,2],[0,3,1])
    if s["stock"][1] != before_stock or s["bank"][1] != before_bank or [8,13,1] in s["roads"]:
        fail("rebuild charged supplies or was not repositioned")

    # A rival card leaves tied successors vacant, even though both qualify.
    s = route_board("expansion","off",[PATH]+RIVALS,[0,53,51])
    move_second(s)
    s["progressPhase"],s["menu"] = "route-remove",[["progress-remove",9,13,1]]
    route_select(s,["progress-remove",9,13,1])
    assert_route(s,1,[0,5,5,5],[0,3,1,1])
    s["progressPhase"],s["menu"] = "route-remove",[["progress-remove",8,13,1]]
    route_select(s,["progress-remove",8,13,1])
    assert_route(s,0,[0,4,5,5],[0,1,1,1])

    # A route bonus vanishes with the last home. Removal happens before
    # choosing the successor and cannot keep the defeated seat alive.
    s = route_board("standard","on",[PATH,RIVALS[0],RIVALS[1][:4]],[0,53,51])
    move_second(s)
    route_select(s,["attack"])
    assert_route(s,2,[0,0,5,3],[0,0,3,1])
    if s["lost"][1] != 6 or any([r[2] == 1 for r in s["roads"]]):
        fail("defeated seat retained roads")

    # Adding a revealed point during a queued decision counts the current
    # route exactly once, and adjudication waits until the queue is empty.
    s = route_board("expansion","off",[PATH,RIVALS[0]],[0,53],4)
    route_select(s,["wait"])
    s["progress"]["routeQueue"] = True
    route_command(s,"roll",[2,3,1])
    assert_route(s,1,[0,6,5],[0,4,1])
    if s["won"] or s["p"] != 2 or not s["progressPhase"] or s["paid"]:
        fail("victory or production before queued progress response")
    route_select(s,["progress-answer"])
    assert_route(s,1,[0,6,5],[0,4,2])
    if s["won"] != 1:
        fail("queued route and reveal missed victory",s["won"])

def full_routes():
    s = route_board("expansion","off",[[]]*4,[0,15,21,53])
    roads = []
    # Each group of three tiles contributes fifteen unique sides.
    for seat,tiles in enumerate([[0,1,4],[6,10,11]]):
        used = {}
        for i in tiles:
            tile = s["tiles"][i]
            for j in range(len(tile)):
                a,b = sorted([tile[j-1],tile[j]])
                used[(a,b)] = True
        roads.extend([[a,b,seat+1] for a,b in used])
    roads.extend([[a,b,3] for a,b in [(27,33),(21,27),(28,33),(22,28),(28,34),(16,21),(34,39),(11,16),
                                    (7,11),(29,34),(33,38),(23,29),(16,22),(39,44),(44,48)]])
    roads.extend([[a,b,4] for a,b in [(41,45),(41,46),(46,50),(36,41),(42,46),(37,42),(45,49),(49,52),
                                    (49,53),(40,45),(50,53),(35,40),(40,44),(29,35),(30,35)]])
    if len(roads) != 60 or len({(a,b): True for a,b,_ in roads}) != len(roads) or any([
        [a,b] not in s["edges"] for a,b,_ in roads]):
        fail("invalid budget fixture geometry")
    s["roads"],s["stock"] = roads,[0]*5
    route_select(s,["wait"])
    return s

def rescore_full_routes(s):
    refresh_scores(s,route_city(),None)
    assert_route(s,0,[0,14,14,10,9],[0,1,1,1,1])

def roll_with_full_routes(s):
    route_command(s,"roll",[2,3,1])
    assert_route(s,0,[0,14,14,10,9],[0,1,1,1,1])
`

// specscore:verifies feature/local-match#ac:longest-route
func TestLongestRouteTransitions(t *testing.T) {
	thread := &starlark.Thread{Name: "longest route transitions"}
	policy, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "route-transitions.star", longestRouteFixture+"cases()\n", policy); err != nil {
		if evaluation, ok := err.(*starlark.EvalError); ok {
			t.Fatal(evaluation.Backtrace())
		}
		t.Fatal(err)
	}
}

func TestLongestRouteBudget(t *testing.T) {
	thread := &starlark.Thread{Name: "longest route budget"}
	policy, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "route-budget.star", longestRouteFixture, policy)
	if err != nil {
		t.Fatal(err)
	}
	call := func(name string, args ...starlark.Value) (starlark.Value, uint64) {
		t.Helper()
		before := thread.ExecutionSteps()
		thread.SetMaxExecutionSteps(before + 2_000_000)
		value, err := starlark.Call(thread, fixture[name], args, nil)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return value, thread.ExecutionSteps() - before
	}
	state, _ := call("full_routes")
	_, recompute := call("rescore_full_routes", state)
	_, unchanged := call("roll_with_full_routes", state)
	t.Logf("60 roads, four owners: full rescore %d steps, roll with unchanged networks %d steps", recompute, unchanged)
	if unchanged >= recompute {
		t.Fatal("an unchanged roll unexpectedly cost more steps than searching all four networks")
	}
}

// specscore:verifies feature/local-match#ac:spacing
func TestCandidateEndpointAccess(t *testing.T) {
	th := &starlark.Thread{Name: "legal roads"}
	policy, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	const check = `
def deny(*args):
    return False

def check():
    # 0 has our home, 1 has our road, 2 has a rival unit on our road.
    # Road 0-1 is legal at both ends and must occur only once.
    s = {"p":1, "sites":[[1,1,[]],[0,0,[]],[2,0,[[9,1]]],[0,0,[]],[0,0,[]],[0,0,[]]],
         "edges":[[0,1],[0,5],[1,2],[1,3],[1,4],[2,3],[3,4],[4,5]],
         "roads":[[1,2,1],[1,3,2],[0,5,2]], "stock":[0,1,1], "combat":"off"}
    expected = [["wait"],["road",0,1],["road",1,4]]
    if candidates(s,deny,None) != expected:
        fail("endpoint, blocking or ordering changed", candidates(s,deny,None))
    s["stock"][1] = 0
    if candidates(s,deny,None) != [["wait"]]:
        fail("offered a road with no stock")
check()
`
	if _, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "endpoints.star", check, policy); err != nil {
		t.Fatal(err)
	}
}
