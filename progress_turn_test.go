package standard

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

const progressTurnFixture = mockCity + turnHelpers + `
def selected_city():
    city = provider()
    city["progress"],city["offers"],city["apply"] = progress_policy,progress_offers,progress_apply
    return city

def progress_offers(s):
    out = city_offers(s)
    if "progress" in s:
        active = s["progress"]["active"]
        out.extend([["activate",v,kid] for v,(owner,_,army) in enumerate(s["sites"]) if owner == s["p"]
                    for kid,_ in army if str(kid) not in active and s["bank"][owner][4] > 0])
    return out

def progress_apply(s,m):
    if m[0] == "activate":
        s["bank"][s["p"]][4] -= 1
        s["progress"]["active"][str(m[2])] = True
    else:
        city_apply(s,m)

def open_decks(order=None, seats=2, extras=[]):
    if order == None:
        order = [list(range(18)),list(range(17,-1,-1)),list(range(1,18))+[0]]
    return play(None,"start",["expansion","off",seats,"place",13,["center",0,-1],order],
                yes,None,None,extras,selected_city())

def different_start(mode,hook):
    city = selected_city() if hook else provider()
    return play(None,"start",[mode,"off",2,"place",13,["center",0,-1],[list(range(18))]*3],
                yes,None,None,[],city)

def progress_command(s,op,arg):
    return play(s,op,arg,yes,None,None,[],selected_city())

def advance(s):
    progress_command(s,"step",0)

def finish_opening(s):
    for i in range(4*(len(s["score"])-1)):
        if s["before"] or s["progressPhase"]:
            fail("progress opened during placement")
        advance(s)
    if s["menu"][0] != ["wait"] or s["p"] != 1 or s["turn"] != 1 or s["opening"]:
        fail("bad deck opening")

def progress_policy(s,op,arg):
    if op == "init":
        s["progress"] = {"order":arg,"choices":[],"points":[0]*len(s["score"]),"samples":[],"events":[],
                         "active":{},"expiries":0}
        s["revealed"] = [[] for _ in s["score"]]
        return
    progress = s["progress"]
    D = "progressPhase"
    if op == "begin":
        s["before"],s["menu"] = True,[["wait"]]
        if progress.get("alchemy",False):
            s["menu"].append(["progress-play","alchemy"])
    elif op == "step":
        m,samples = arg
        if s[D] == "event":
            s["p"],s[D],s["menu"] = 1,"",[]
            progress["samples"] = samples
            s["progressRandom"] = []
        elif s[D] == "award":
            if progress["later_point"]:
                progress["points"][3] += 1
                s["revealed"][3].append("late-point")
            s["p"],s[D],s["menu"] = 1,"",[]
        elif s[D] == "pillage":
            s["sites"][progress["pillage"]][1] = 1
            s["p"],s[D],s["menu"] = 3,"pillage-follow",[["progress-answer"]]
        elif s[D] == "pillage-follow":
            s["p"],s[D],s["menu"] = 1,"",[]
        elif s[D] == "robber":
            s[D],s["menu"] = "",[]
        elif s[D] == "end":
            s["cards"][s["p"]] -= 1
            if s["cards"][s["p"]] == 4:
                s[D],s["menu"] = "",[]
        elif s["before"]:
            s["before"],s["menu"] = False,[]
            progress["override"] = m != ["wait"]
        else:
            card = m[1]
            progress["choices"].remove(card)
            s["cards"][s["p"]] -= 1
            if card == "medicine":
                progress["discount"] = True
            elif card == "fleet":
                progress["fleet"] = True
    elif op == "dice":
        return [4,2,arg[2]] if progress.get("override",False) else arg
    elif op == "roll":
        progress["events"].append([arg,len(s["paid"])])
        if progress.get("pending",False):
            s["p"],s[D],s["menu"] = 2,"event",[["progress-answer"]]
            s["progressRandom"] = progress.get("bounds",[])
        if "later_point" in progress:
            progress["points"][2] += 1
            s["revealed"][2].append("early-point")
            s["p"],s[D],s["menu"] = 3,"award",[["progress-answer"]]
        if "pillage" in progress:
            s["p"],s[D],s["menu"] = 2,"pillage",[["progress-pillage",progress["pillage"]]]
    elif op == "seven":
        if progress.get("robber",False):
            s[D],s["menu"] = "robber",[["progress-answer"]]
    elif op == "choices":
        return [["progress-play",c] for c in progress["choices"]]
    elif op == "block":
        return arg == progress.get("blocked",-1)
    elif op == "end":
        if s["cards"][s["p"]] > 4:
            s[D],s["menu"] = "end",[["progress-discard","mock"]]
        else:
            progress["fleet"],progress["discount"] = False,False
            progress["expiries"] += 1
    elif op == "rates":
        return [2]+arg[1:] if progress.get("fleet",False) else arg
    elif op == "price":
        return [0,2,0,arg[1][3],1,0] if progress.get("discount",False) else arg[1]
    elif op == "applied":
        if arg[0] == "city":
            progress["discount"] = False
    elif op == "score":
        s["score"] = [base+progress["points"][p] if base else 0 for p,base in enumerate(s["score"])]
    elif op == "finish":
        s["cards"][arg] = 0
    elif op == "relief":
        # Only the levels of the Cities pack answer this.
        pass
    else:
        fail("unexpected operation "+op)

def phase(s):
    if s["progressPhase"]:
        return s["progressPhase"]
    if s["before"]:
        return "before"
    if s["discard"]:
        return "discard"
    return "action" if s["die"] else "roll"

def phase_cases():
    out = []
    for pending in [False,True]:
        for seven in [False,True]:
            for owes in ([False,True] if seven else [False]):
                for robbery in ([False,True] if seven else [False]):
                    s = open_decks()
                    finish_opening(s)
                    advance(s)
                    s["progress"]["pending"],s["progress"]["robber"] = pending,robbery
                    s["bank"] = [[],[0]*6,[8 if owes else 0,0,0,0,0,0]]
                    progress_command(s,"roll",[3,4 if seven else 3,5])
                    row = [phase(s)]
                    if pending:
                        if s["p"] != 2 or s["bank"][1] != [0]*6 or s["paid"] or s["discard"]:
                            fail("production or debt before progress response")
                        advance(s)
                    row.append(phase(s))
                    for i in range(4 if owes else 0):
                        if s["p"] != 2 or s["discard"] != 4-i:
                            fail("wrong discard order or amount")
                        advance(s)
                    row.append(phase(s))
                    if robbery:
                        if s["p"] != 1:
                            fail("robber must belong to roller")
                        advance(s)
                    row.append(phase(s))
                    if s["p"] != 1 or s["turn"] != 1 or s["events"] or s["progress"]["events"] != [[[3,4 if seven else 3,5],0]]:
                        fail("wrong event dispatch or roller")
                    if seven:
                        if s["bank"][1] != [0]*6 or s["paid"]:
                            fail("seven produced a reward")
                    elif s["bank"][1][0] < 2 or not s["paid"] or len(s["paid"]) != len({i:True for i in s["paid"]}):
                        fail("production missing or repeated")
                    out.append(" ".join(row))
    s = open_decks()
    finish_opening(s)
    row = [phase(s)]
    advance(s)
    row.append(phase(s))
    progress_command(s,"roll",[3,3,6])
    s["cards"][1] = 7
    s["progress"]["fleet"] = True
    advance(s)
    row.append(phase(s))
    for remaining in [7,6,5]:
        if (s["p"] != 1 or s["die"] != 6 or s["turn"] != 1 or s["cards"][1] != remaining or
            not s["progress"]["fleet"] or s["progress"]["expiries"] or s["menu"][0][0] != "progress-discard"):
            fail("end capped hand advanced before response")
        advance(s)
    row.append(phase(s))
    if (s["p"] != 2 or s["die"] or s["turn"] != 2 or s["cards"][1] != 4 or
        s["progress"]["fleet"] or s["progress"]["expiries"] != 1):
        fail("end capped hand did not expire and advance once")
    return out+[" ".join(row)]

def ordinary_examples():
    s = open_decks()
    s["progress"]["alchemy"] = True
    finish_opening(s)
    progress_command(s,"step",1)
    s["progress"]["blocked"] = 6
    progress_command(s,"roll",[1,6,6])
    if s["dice"] != [4,2,6] or s["die"] != 6 or s["progress"]["events"] != [[[4,2,6],0]]:
        fail("the effective roll diverged")
    if s["paid"] != [15]:
        fail("blocked tile paid production")
    s["progress"]["choices"],s["cards"][1],s["progress"]["points"][2] = ["medicine","fleet"],2,2
    s["menu"] = menu(s,yes,None,[],selected_city())
    for id in ["medicine","fleet"]:
        progress_command(s,"step",s["menu"].index(["progress-play",id]))
        if s["p"] != 1 or s["die"] != 6 or s["turn"] != 1 or s["score"] != [0,3,5]:
            fail("card play interrupted the turn or points")
    s["bank"][1] = [2,0,0,0,1,0]
    progress_command(s,"market",["bank",s["market"]["rev"],[2,0,0,0,0,0,0,0,0],[0,1,0,0,0,0,0,0,0]])
    if s["bank"][1] != [0,1,0,0,1,0] or s["cards"][1]:
        fail("incorrect Fleet rate or held cards")
    s["bank"][1][1] += 1
    s["menu"] = menu(s,yes,None,[],selected_city())
    move = [m for m in s["menu"] if m[0] == "city"][0]
    progress_command(s,"step",s["menu"].index(move))
    if any(s["bank"][1]) or s["progress"]["discount"] or s["score"] != [0,4,5]:
        fail("incorrect discounted payment, score or consumption")
    s["progress"]["points"][2] = 10
    for v,(owner,base,army) in enumerate(s["sites"]):
        if owner == 2:
            s["sites"][v] = [0,0,[]]
    s["cards"][2] = 3
    advance(s)
    if s["won"] != 1 or s["score"][2] or s["cards"][2]:
        fail("eliminated seat retained progress score or hand")

def compatibility():
    s = play(None,"start",["expansion","off",2,"place",13,["center",0,-1]],
             yes,None,None,[],selected_city())
    for i in range(8):
        progress_command(s,"step",0)
    progress_command(s,"roll",[3,3,1])
    if "progress" in s or s["before"] or s["cards"] != [0,1,0] or s["events"] != [[3,1,0]]:
        fail("legacy profile changed")

def award_cases():
    out = []
    for seats in [3,4]:
        for later_point in [False,True]:
            s = open_decks(seats=seats)
            finish_opening(s)
            advance(s)
            s["progress"]["points"][2],s["progress"]["points"][3] = 9,9
            s["progress"]["later_point"] = later_point
            s["bank"] = [[]]+[[8,0,0,0,0,0] for i in range(seats)]
            before = [hand[:] for hand in s["bank"]]
            progress_command(s,"roll",[3,4,4])
            out.append(str(s["score"][1:])+" "+str(s["won"]))
            if s["revealed"][2] != ["early-point"] or s["p"] != 3 or s["progressPhase"] != "award":
                fail("early off-turn award was not visible during the next response")
            advance(s)
            out.append(str(s["score"][1:])+" "+str(s["won"]))
            if (s["p"] != 1 or s["turn"] != 1 or s["progressPhase"] or s["die"] or
                s["paid"] or s["discard"] or s["bank"] != before or s["roller"]):
                fail("terminal event failed to skip production and debts")
    return out

def activation_case():
    s = open_decks(seats=4)
    finish_opening(s)
    advance(s)
    progress_command(s,"roll",[3,3,6])
    s["bank"][1] = [3]*3+[0,3,3]
    s["menu"] = menu(s,yes,None,[],selected_city())
    recruit = [m for m in s["menu"] if m[0] == "recruit"][0]
    progress_command(s,"step",s["menu"].index(recruit))
    move = ["activate",recruit[1],1]
    bank = s["bank"][1][:]
    progress_command(s,"step",s["menu"].index(move))
    bank[4] -= 1
    if (s["progress"]["active"] != {"1":True} or move in s["menu"] or s["bank"][1] != bank or
        s["turn"] != 1 or s["die"] != 6 or s["p"] != 1):
        fail("activation did not run once or preserve the action phase")

    if knight_routes(s):
        fail("new activation allowed an immediate move")

def movement_case():
    s = open_decks()
    finish_opening(s)
    advance(s)
    s["sites"] = [[0,0,[]] for _ in s["sites"]]
    s["sites"][0],s["sites"][1],s["sites"][2] = [1,1,[[1,2]]],[1,1,[]],[1,0,[[2,1]]]
    s["sites"][4],s["sites"][6] = [2,1,[]],[2,0,[[3,1]]]
    s["roads"] = [[i,i+1,1] for i in range(7)]+[[3,6,1],[0,8,2],[0,2,1]]
    s["progress"]["active"] = {"1":True,"3":True}
    progress_command(s,"roll",[3,3,6])
    m = ["move",0,3,1]
    if knight_routes(s) != [m]:
        fail("knight routes",knight_routes(s))
    progress_command(s,"step",s["menu"].index(m))
    if (s["sites"][0] != [1,1,[]] or s["sites"][3] != [1,0,[[1,2]]] or
        s["progress"]["active"] != {"3":True}):
        fail("knight transfer")
    s["roads"].append([3,9,1])
    s["menu"] = menu(s,yes,None,[],selected_city())
    progress_command(s,"step",s["menu"].index(["activate",3,1]))
    if knight_routes(s):
        fail("second move after reactivation")

def setup_farms(s):
    s["farms"],s["farmSites"] = [0]*19,[-1]*19
    s["cost"]["farm"] = [1,1,1,0,0,0]
    return {}

def reconcile_farms(s):
    for i,owner in enumerate(s["farms"]):
        if owner and s["sites"][s["farmSites"][i]][1] < 2:
            s["farms"][i], s["farmSites"][i] = 0,-1

def linked_income(s,i):
    v = s["farmSites"][i]
    if v >= 0 and s["sites"][v][1] < 2:
        fail("unreconciled farm before production")

def no_farms(s):
    return []

def pillage_farm_case():
    extras = [{"id":"farm","setup":setup_farms,"produce":linked_income,"offers":no_farms,
               "permit":yes,"apply":linked_income,"reconcile":reconcile_farms}]
    s = open_decks(seats=3,extras=extras)
    for i in range(13):
        play(s,"step",0,yes,None,None,extras,selected_city())
    v = [v for v,(owner,base,_) in enumerate(s["sites"]) if owner == 2 and base == 2][0]
    tile = [i for i,corners in enumerate(s["tiles"]) if v in corners and s["terrain"][i][0] >= 0][0]
    s["farms"][tile],s["farmSites"][tile] = 2,v
    s["progress"]["pillage"] = v
    play(s,"roll",[3,3,6],yes,None,None,extras,selected_city())
    if s["p"] != 2 or s["progressPhase"] != "pillage" or s["paid"] or s["farms"][tile] != 2:
        fail("premature pillage, production or link removal")
    play(s,"step",0,yes,None,None,extras,selected_city())
    if (s["p"] != 3 or s["progressPhase"] != "pillage-follow" or s["score"][2] != 2 or
        s["paid"] or s["farms"][tile] != 0 or s["farmSites"][tile] != -1):
        fail("pillage must reconcile the farm while another decision is pending")
    play(s,"step",0,yes,None,None,extras,selected_city())
    if s["p"] != 1 or s["progressPhase"] or not s["paid"] or s["turn"] != 1:
        fail("pillage did not resume and produce once")

def bad_policy(s,op,arg):
    fault = s["fault"]
    if op == fault:
        invalid = {
            "dice":[3,3,1],
            "block":0,
            "rates":[1]*9,
            "price":[0,4,0,0,2,0],
            "choices":[["progress-play","card"],["progress-play","card"]],
        }
        if fault in invalid:
            return invalid[fault]
        if fault == "score":
            s["score"][1] = -1
            return
    res = progress_policy(s,op,arg)
    if op == "roll":
        if fault == "counts":
            s["cards"][1] = True
        if fault == "actor":
            s["p"] = 2
        if fault in ("responder","eliminated","menu"):
            s["p"],s["progressPhase"],s["menu"] = 3,"bad-response",[["progress-pass"]]
            if fault == "responder":
                s["p"] = 4
            elif fault == "eliminated":
                for v,(owner,_,_) in enumerate(s["sites"]):
                    if owner == 3:
                        s["sites"][v] = [0,0,[]]
            else:
                s["menu"] = "not-a-menu"
    return res

def bad_activation(s):
    return [["activate",1,1],["activate",1,1]]

def malformed_provider(fault):
    s = open_decks(seats=3)
    finish_opening(s)
    advance(s)
    s["fault"] = fault
    city = selected_city()
    city["progress"] = bad_policy
    if fault == "activate":
        city["offers"] = bad_activation
    play(s,"roll",[3,3,6],yes,None,None,[],city)

def random_case():
    s = open_decks()
    finish_opening(s)
    advance(s)
    s["progress"]["pending"],s["progress"]["bounds"] = True,[5,2]
    progress_command(s,"roll",[3,3,6])
    return s
`

// specscore:verifies feature/local-match#ac:progress-turn
func TestProgressTurn(t *testing.T) {
	compareFixture(t, "progress", progressTurnFixture+`
rows = phase_cases()+award_cases()
ordinary_examples()
activation_case()
movement_case()
pillage_farm_case()
compatibility()
def check_samples():
    s = random_case()
    progress_command(s,"step",[0,[4,1]])
    if s["progress"]["samples"] != [4,1] or s["p"] != 1 or s["progressRandom"] or phase(s) != "action":
        fail("progress random samples were not resolved")
check_samples()
`, 19)
}

// specscore:verifies feature/local-match#ac:progress-turn
func TestProgressTurnRejectsInvalidCommands(t *testing.T) {
	thread := &starlark.Thread{Name: "progress-turn"}
	globals, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "progress-fixture.star", progressTurnFixture, globals)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		body string
		want string
	}{
		{`open_decks([[],[],[]])`, "invalid progress order"},
		{`open_decks([list(range(17))+[False],list(range(18)),list(range(18))])`, "invalid progress order"},
		{`open_decks([list(range(17))+[0],list(range(18)),list(range(18))])`, "invalid progress order"},
		{`different_start("standard",True)`, "progress requires placed expansion"},
		{`different_start("expansion",False)`, "missing progress provider"},
		{`s = open_decks(); finish_opening(s); progress_command(s,"roll",[2,3,6])`, "pre-roll choice required"},
		{`progress_command(random_case(),"roll",[1,2,3])`, "progress response required"},
		{`progress_command(random_case(),"market",["cancel",0])`, "progress response required"},
		{`progress_command(random_case(),"step",0)`, "invalid progress samples"},
		{`progress_command(random_case(),"step",[0,[]])`, "invalid progress samples"},
		{`progress_command(random_case(),"step",[0,[5,0]])`, "invalid progress sample"},
		{`progress_command(random_case(),"step",[0,[3,True]])`, "invalid progress sample"},
		{`progress_command(random_case(),"step",[0,[2,-1]])`, "invalid progress sample"},
		{`progress_command(random_case(),"step",[1,[2,0]])`, "stale or invalid progress choice"},
		{`malformed_provider("dice")`, "invalid progress dice"},
		{`malformed_provider("block")`, "invalid production block"},
		{`malformed_provider("rates")`, "invalid progress rates"},
		{`malformed_provider("price")`, "invalid progress price"},
		{`malformed_provider("choices")`, "invalid progress choice"},
		{`malformed_provider("score")`, "invalid progress score"},
		{`malformed_provider("counts")`, "invalid progress counts"},
		{`malformed_provider("actor")`, "progress did not restore turn"},
		{`malformed_provider("responder")`, "invalid progress response"},
		{`malformed_provider("eliminated")`, "invalid progress response"},
		{`malformed_provider("menu")`, "invalid progress response"},
		{`malformed_provider("activate")`, "invalid city offer"},
	} {
		thread := &starlark.Thread{Name: "progress-reject"}
		thread.SetMaxExecutionSteps(4000000)
		_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "progress-reject.star", tc.body, fixture)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want %s", tc.body, err, tc.want)
		}
	}
}
