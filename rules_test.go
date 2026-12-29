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
def plain():
    s = begin([])
    act(s,"roll",[3,4],[])
    expect(["rules" in s,"closed" in s["market"],s["market"]["rates"][0]],[False,False,2])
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
func TestHouseRules(t *testing.T) {
	source, err := os.ReadFile("pack/standard.star")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ script, want string }{
		{`storm_turn()`, ""}, {`calm_discount()`, ""}, {`order()`, ""}, {`silent()`, ""}, {`plain()`, ""},
		{`storm_discount()`, "wrong bank price"},
		{`answer("")`, "invalid ports answer"}, {`answer(True)`, "invalid ports answer"}, {`answer("x"*61)`, "invalid ports answer"},
		{`answer("two\nlines")`, "invalid ports answer"}, {`answer(" padded")`, "invalid ports answer"}, {`answer("x"*60)`, ""},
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
