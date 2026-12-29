package standard

import (
	"os"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

const rulesFixture = suppliesFixture + `
def storm(facts):
    if facts.keys() != ["roll"]:
        fail("unexpected facts",facts)
    why = "Closed this turn" if facts["roll"] == 7 else None
    # Editing a private copy must not reach the match.
    facts["roll"] = 2
    return why
def calm(facts):
    return None
def rule(id,answer):
    return {"id":id,"ports":answer}
STORM = [rule("storm-ports",storm)]
def act(s,op,arg,rules):
    play(s,op,arg,yes,None,None,[],None,rules)
def begin(rules):
    s = play(None,"start",["standard","off",2,"place"],yes,None,None,[],None,rules)
    act(s,"step",s["menu"].index(["settle",6]),rules)
    for _ in range(7):
        act(s,"step",0,rules)
    return s
def pay(s,n,rules):
    act(s,"market",["bank",s["market"]["rev"],[n]+[0]*8,[0,1]+[0]*7],rules)
def expect(got,want):
    if got != want:
        fail("got",got,"want",want)
def rolled(dice,rules):
    s = begin(rules)
    expect(s["market"]["closed"],[])
    # Keep the seven free of discards. They have their own tests.
    s["bank"] = [[],[0]*6,[0]*6]
    act(s,"roll",dice,rules)
    s["bank"][1] = [4,0,0,0,0,0]
    return s
def storm_turn():
    s = rolled([3,4],STORM)
    expect(s["market"]["closed"],[["storm-ports","Closed this turn"]])
    expect(s["market"]["rates"],[4,4,4,0,4,4,0,0,0])
    pay(s,4,STORM)
    expect(s["bank"][1],[0,1,0,0,0,0])
    # The reason stays for the whole turn, then the ports open again.
    expect(s["market"]["closed"],[["storm-ports","Closed this turn"]])
    act(s,"step",0,STORM)
    expect([s["market"]["closed"],s["die"]],[[],0])
    act(s,"roll",[1,4],STORM)
    act(s,"step",0,STORM)
    expect(s["market"]["rates"][0],2)
    act(s,"roll",[1,4],STORM)
    expect([s["market"]["closed"],s["market"]["rates"][0]],[[],2])
def storm_discount():
    pay(rolled([3,4],STORM),2,STORM)
def calm_discount():
    for a in range(1,7):
        for b in range(1,7):
            if a+b != 7:
                s = rolled([a,b],STORM)
                pay(s,2,STORM)
                expect(s["bank"][1][:2],[2,1])
def order():
    rules = [rule("a",storm),rule("b",calm),rule("c",storm)]
    one, two = rolled([3,4],rules), rolled([3,4],list(reversed(rules)))
    expect(one["market"]["rates"],two["market"]["rates"])
    expect(sorted(one["market"]["closed"]),sorted(two["market"]["closed"]))
    expect([id for id,_ in one["market"]["closed"]],["a","c"])
def silent():
    # A rule may leave this moment alone.
    s = rolled([3,4],[{"id":"quiet"}])
    expect([s["rules"],s["market"]["closed"],s["market"]["rates"][0]],[["quiet"],[],2])
def notes(s):
    return [[e["rule"],e["moment"],e["turn"],e["seat"]] for e in s["ruleEvents"]]
def tally(s,id="storm-ports"):
    return [s["ruleStats"][id]["ports"][k] for k in ["turns","held"]]
def one_event():
    s = rolled([3,4],STORM)
    turn = s["turn"]
    expect(notes(s),[["storm-ports","ports",turn,1]])
    expect(tally(s),[[0,1,0],[0,1,0]])
    pay(s,4,STORM)
    expect([notes(s),tally(s)],[[],[[0,1,0],[0,1,0]]])
    act(s,"step",0,STORM)
    expect([notes(s),tally(s)],[[],[[0,1,0],[0,1,0]]])
    # Seat two owns no port in this fixture.
    for v in [v for a,b,_ in s["market"]["ports"] for v in [a,b]]:
        if s["sites"][v][0] == 2:
            s["sites"][v] = [0,0,[]]
    act(s,"roll",[6,1],STORM)
    expect([notes(s),tally(s)],[[["storm-ports","ports",s["turn"],2]],[[0,1,1],[0,1,0]]])
def discard_first():
    s = begin(STORM)
    s["bank"] = [[],[0]*6,[8,0,0,0,0,0]]
    act(s,"roll",[3,4],STORM)
    expect([s["p"],s["discard"],notes(s)],[2,4,[["storm-ports","ports",s["turn"],1]]])
    for _ in range(4):
        act(s,"step",0,STORM)
        expect(notes(s),[])
    expect([s["p"],tally(s)],[1,[[0,1,0],[0,1,0]]])
def after_elimination():
    # Turn order skips a seat that is out. The event names whoever rolled.
    s = play(None,"start",["standard","off",3,"place"],yes,None,None,[],None,STORM)
    for _ in range(12):
        act(s,"step",0,STORM)
    act(s,"roll",[1,1],STORM)
    for v,(owner,_,_) in enumerate(s["sites"]):
        if owner == 2:
            s["sites"][v] = [0,0,[]]
    act(s,"step",0,STORM)
    expect([s["p"],s["score"][2]],[3,0])
    s["bank"] = [[]]+[[0]*6 for _ in range(3)]
    act(s,"roll",[3,4],STORM)
    expect([notes(s)[0][3],tally(s)[0]],[3,[0,0,0,1]])
def always(facts):
    return "Shut"
def every_turn():
    rules = [rule("shut",always),rule("storm",storm),{"id":"quiet"}]
    s = begin(rules)
    expect([notes(s),s["market"]["closed"]],[[],[["shut","Shut"]]])
    for dice,count in [([1,4],1),([3,4],2),([2,2],1)]:
        s["bank"] = [[],[0]*6,[0]*6]
        act(s,"roll",dice,rules)
        expect(len(notes(s)),count)
        act(s,"step",0,rules)
    expect([tally(s,"shut")[0],tally(s,"storm")[0]],[[0,2,1],[0,0,1]])
    expect(sorted(s["ruleStats"]),["shut","storm"])
def plain():
    s = begin([])
    act(s,"roll",[3,4],[])
    expect(["closed" in s["market"],s["market"]["rates"][0]]+[k for k in s if k.startswith("rule")],[False,2])
def answer(value):
    rolled([3,4],[rule("odd",lambda facts: value if facts["roll"] else None)])
def swapped():
    act(begin(STORM),"roll",[3,4],[rule("other",storm)])
def dropped():
    act(begin(STORM),"roll",[3,4],[])
def added():
    act(begin([]),"roll",[3,4],STORM)
def unplaced():
    play(None,"start",["standard","off",2],yes,None,None,[],None,STORM)
`

// specscore:verifies feature/local-match#ac:house-rules
// specscore:verifies feature/local-match#ac:rule-events
func TestHouseRules(t *testing.T) {
	source, err := os.ReadFile("pack/standard.star")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ script, want string }{
		{`storm_turn()`, ""}, {`calm_discount()`, ""}, {`order()`, ""}, {`silent()`, ""}, {`one_event()`, ""}, {`after_elimination()`, ""}, {`discard_first()`, ""}, {`every_turn()`, ""}, {`plain()`, ""},
		{`storm_discount()`, "wrong bank price"},
		{`answer("")`, "invalid ports answer from odd"}, {`answer(True)`, "invalid ports answer"}, {`answer("x"*61)`, "invalid ports answer"},
		{`answer("two\nlines")`, "invalid ports answer"}, {`answer(" padded")`, "invalid ports answer"}, {`answer("x"*60)`, ""}, {`answer("é"*60)`, ""}, {`answer("a\x1b[2J")`, "invalid ports answer"}, {`answer("a\u202eb")`, "invalid ports answer"}, {`answer("a\u0085b")`, "invalid ports answer"}, {`answer("a\u00adb")`, "invalid ports answer"},
		{`swapped()`, "changed house rules"}, {`dropped()`, "changed house rules"}, {`added()`, "changed house rules"},
		{`unplaced()`, "house rules need a placed game"},
		{`begin(STORM+STORM)`, "bad house rules"}, {`begin([rule("",calm)])`, "bad house rules"}, {`begin([rule(7,calm)])`, "bad house rules"},
	} {
		thread := &starlark.Thread{Name: "house-rules"}
		thread.SetMaxExecutionSteps(8000000)
		_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "rules.star", string(source)+rulesFixture+tc.script+"\n", nil)
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: %v", tc.script, err)
		}
	}
}

// A roll can win the game before anyone moves. That clears the dice, but the
// storm still happened.
// specscore:verifies feature/local-match#ac:rule-events
func TestWinningRollKeepsItsEvent(t *testing.T) {
	const fixture = progressTurnFixture + `
def storm(facts):
    return "Closed this turn" if facts["roll"] == 7 else None
RULES = [{"id":"storm-ports","ports":storm}]
def go(s,op,arg):
    return play(s,op,arg,yes,None,None,[],selected_city(),RULES)
def win(dice):
    order = [list(range(18)),list(range(17,-1,-1)),list(range(1,18))+[0]]
    s = go(None,"start",["expansion","off",2,"place",13,["center",0,-1],order])
    for _ in range(8):
        go(s,"step",0)
    go(s,"step",0)
    s["progress"]["points"][1] = 20
    go(s,"roll",dice)
    if [s["won"],s["die"]] != [1,0]:
        fail("the roll must win at once",s["won"],s["die"])
    return [[[e["turn"],e["seat"]] for e in s["ruleEvents"]],s["ruleStats"]["storm-ports"]["ports"]["turns"]]
if win([3,4,4]) != [[[1,1]],[0,1,0]]:
    fail("lost the winning storm",win([3,4,4]))
if win([3,3,4]) != [[],[0,0,0]]:
    fail("invented a storm")
`
	thread := &starlark.Thread{Name: "winning-roll"}
	globals, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = starlark.ExecFileOptions(&syntax.FileOptions{TopLevelControl: true}, thread, "winning-roll.star", fixture, globals); err != nil {
		t.Fatal(err)
	}
}
