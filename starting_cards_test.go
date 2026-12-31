package standard

import (
	"fmt"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// Both fixtures share their helpers. Take each helper once.
var startingCardsFixture = progressTurnFixture + strings.TrimPrefix(suppliesFixture, mockCity+turnHelpers) + `
def profile(mode,seventh=None):
    tail = seventh if seventh != None else ([list(range(18))]*3 if mode == "expansion" else "robber")
    return [mode,"off",3,"place",{"untilWon":10},["center",0,-1],tail]
def dealt_opening(mode,farm,iron,choice,seventh=None):
    tail = [{"startingCards":choice}] if choice != None else []
    return play(None,"start",profile(mode,seventh)+tail,yes,None,None,packs(farm,iron),selected_city())
def placed(mode,farm,iron,choice,seventh=None):
    s = dealt_opening(mode,farm,iron,choice,seventh)
    ext,city = packs(farm,iron),selected_city()
    for _ in range(12):
        play(s,"step",0,yes,None,None,ext,city)
    return s
`

// specscore:verifies feature/local-match#ac:starting-cards
func TestStartingCards(t *testing.T) {
	compareFixture(t, "starting-cards", startingCardsFixture+`
def grants(choice,iron):
    out = []
    base = dealt_opening("standard",False,iron,choice)
    out.append("%s %s" % (choice or "both",base["bank"][1]))
    for v in range(len(base["sites"])):
        row = []
        for number in (1,2):
            s,p = dict(base),1 if number == 1 else 3
            s["opening"],s["p"],s["sites"],s["score"] = 1 if number == 1 else 7,p,base["sites"][:],base["score"][:]
            s["stock"],s["roads"] = base["stock"][:],[]
            s["route"] = {"holder":0,"lengths":[0]*4}
            s["bank"] = [[]]+[[0]*6 for _ in range(3)]
            place(s,["settle",v])
            place(s,s["menu"][0])
            row.append(str(s["bank"][p]))
        out.append(" ".join(row))
    return out
def run():
    out = []
    for choice in [None,"second","each","none"]:
        for iron in [False,True]:
            out.extend(grants(choice,iron))
    return out
rows = run()
`, 4*2*55)
}

// The choice changes hands only. Every other fact of the opening is shared,
// and a start without a choice has no trace of it.
func TestStartingCardsInEveryProfile(t *testing.T) {
	const script = `
def check():
    for mode,seventh in [("standard",None),("standard",{"development":list(range(25))}),("expansion",None)]:
        for farm in [False,True]:
            for iron in [False,True]:
                today = placed(mode,farm,iron,None,seventh)
                if "startingCards" in today:
                    fail("recorded start changed")
                one = [1,1,1,int(iron),1,1]
                for choice in ["second","each","none"]:
                    first = dealt_opening(mode,farm,iron,choice,seventh)
                    hand = one if choice == "each" else [0]*6
                    if first["bank"] != [[]]+[hand]*3 or first["startingCards"] != choice:
                        fail("wrong first hand",mode,farm,iron,choice,first["bank"])
                    s = placed(mode,farm,iron,choice,seventh)
                    for p in range(1,4):
                        tiles = [today["bank"][p][k]-one[k] for k in range(6)]
                        want = {"second":tiles,"each":one,"none":[0]*6}[choice]
                        if s["bank"][p] != want:
                            fail("wrong hand after placement",choice,s["bank"][p],want)
                    s.pop("startingCards")
                    other = dict(today)
                    for state in (s,other):
                        state.pop("bank")
                    if s != other:
                        fail("the choice changed more than the hands",choice)
check()
`
	if err := startingCards(t, script); err != nil {
		t.Fatal(err)
	}
}

func TestRejectInvalidStartingCards(t *testing.T) {
	for _, option := range []string{`"second"`, `None`, `True`, `{}`, `{"startingCards":"both"}`, `{"startingCards":"Second"}`, `{"startingCards":True}`,
		`{"startingCards":None}`, `{"startingCards":["second"]}`, `{"cards":"second"}`} {
		err := startingCards(t, fmt.Sprintf(`play(None,"start",profile("standard")+[%s],yes,None,None)`, option))
		if err == nil || !strings.Contains(err.Error(), "bad starting cards") {
			t.Fatalf("%s: %v", option, err)
		}
	}
	if err := startingCards(t, `play(None,"start",profile("standard")+[{"startingCards":"each"},None],yes,None,None)`); err == nil || !strings.Contains(err.Error(), "bad start") {
		t.Fatal("accepted a ninth argument", err)
	}
}

func startingCards(t *testing.T, script string) error {
	t.Helper()
	return runScript(t, startingCardsFixture, script)
}

func runScript(t *testing.T, source, script string) error {
	t.Helper()
	th := &starlark.Thread{Name: "starting-cards"}
	th.SetMaxExecutionSteps(50000000)
	rules, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "fixture.star", source, rules)
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range fixture {
		rules[name] = value
	}
	_, err = starlark.ExecFileOptions(&syntax.FileOptions{}, th, "case.star", script, rules)
	return err
}
