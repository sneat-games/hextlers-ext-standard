package standard

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// specscore:verifies feature/local-match#ac:victory
func TestVictoryGoals(t *testing.T) {
	th := &starlark.Thread{Name: "goals"}
	kernel, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	const fixture = mockCity + turnHelpers + `
def probe(mode, tail):
    args = [mode,"off",3,"place"] + tail
    s = play(None,"start",args,yes,None,None,[],provider())
    if s["opening"] != 1 or not s["menu"] or not s["market"] or any(s["score"]):
        fail("goal skipped placement")
    return s["goal"]

def outcomes():
    rows = []
    for goal in range(4,31):
        for n in range(2,5):
            for high in [goal-1,goal,goal+1]:
                for other in [0,1,high]:
                    scores = [0,high]+[other]*(n-1)
                    for ended in [False,True]:
                        rows.append(turn_outcome(24*n,scores,ended,goal))
    return rows

# Inject board positions just short of each goal. Use the actual menu and
# resource costs to submit one city upgrade, then observe the turn state.
def finish(mode, tail, goal):
    for score in [goal-2,goal-1]:
        s = play(None,"start",[mode,"off",2,"place"]+tail,yes,None,None,[],provider())
        for _ in range(8):
            command(s,"step",0)
        s["sites"] = [[0,0,[]] for _ in s["sites"]]
        s["sites"][0] = [1,1,[]]
        s["sites"][53] = [2,1,[]]
        for i in range(1,score):
            s["sites"][i] = [1,1,[]]
        s["score"] = [0,score,1]
        s["bank"][1] = [0,3,0,0,2,0]
        s["bank"][2] = [0]*6
        command(s,"roll",[1,6] + ([6] if mode == "expansion" else []))
        select(s,["city",0])
        if s["goal"] != goal or s["score"][1] != score+1 or s["won"] != int(score+1 == goal):
            fail("wrong final score",mode,tail,score,s["won"])
        if bool(s["die"]) != (score+1 < goal):
            fail("incorrect roll lifetime")

finish("standard",[],10)
finish("expansion",[],13)
finish("standard",[4],4)
finish("expansion",[30],30)
finish("expansion",[{"untilWon":13}],13)
finish("standard",[{"untilWon":10}],10)
results = outcomes()
`
	g, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "goals.star", fixture, kernel)
	if err != nil {
		t.Fatal(err)
	}
	want := model(t, "goals")[3:]
	const requests = 2 * 33
	const cases = 27 * 3 * 3 * 3 * 2
	if len(want) != requests+cases {
		t.Fatalf("unexpected goal model size %d", len(want))
	}
	i := 0
	for _, mode := range []string{"standard", "expansion"} {
		for request := -1; request <= 31; request++ {
			var tail []starlark.Value
			if request >= 0 {
				tail = append(tail, starlark.MakeInt(request))
			}
			v, err := starlark.Call(th, g["probe"], starlark.Tuple{starlark.String(mode), starlark.NewList(tail)}, nil)
			if request != -1 && (request < 4 || request > 30) {
				if want[i] != "0" {
					t.Fatalf("Lean accepted %d", request)
				}
				if err == nil || !strings.Contains(err.Error(), "bad victory goal") {
					t.Fatalf("invalid %s goal %d: %v", mode, request, err)
				}
			} else if err != nil || v.String() != want[i] || (request != -1 && v.String() != fmt.Sprint(request)) {
				t.Fatalf("%s goal %d: want %s, got %v (%v)", mode, request, want[i], v, err)
			}
			i++
		}
	}
	results := g["results"].(*starlark.List)
	if results.Len() != cases {
		t.Fatal(results.Len())
	}
	for j, w := range want[i:] {
		if got := results.Index(j).String(); got != w {
			t.Fatalf("outcome %d: want %s, got %s", j, w, got)
		}
	}
}

// specscore:verifies feature/local-match#ac:victory
func TestRejectInvalidGoals(t *testing.T) {
	th := &starlark.Thread{Name: "invalid-goals"}
	g, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	const fixture = mockCity + turnHelpers + `
def edit_during_action(s,m):
    s["goal"] = 30
def edited_action():
    s = opened()
    apply_move(s,["improve"],None,[],{"apply":edit_during_action})
def edit_setup(s):
    init_city(s)
    s["goal"] = 4
def edit_event(s,red,event):
    city_event(s,red,event)
    s["goal"] = 13.0
def change_setup(s):
    init_city(s)
    s["untilWon"] = True
def change_event(s,red,event):
    city_event(s,red,event)
    s.pop("untilWon")
def change_policy(starting):
    city = provider()
    if starting:
        city["setup"] = change_setup
        play(None,"start",["expansion","off",2,"place",12],yes,None,None,[],city)
    else:
        city["event"] = change_event
        play(opened({"untilWon":13}),"roll",[1,6,6],yes,campaign,resolve,[],city)
def bad_provider(starting):
    city = provider()
    if starting:
        city["setup"] = edit_setup
        play(None,"start",["expansion","off",2,"place",12],yes,None,None,[],city)
    else:
        city["event"] = edit_event
        play(opened(),"roll",[1,6,6],yes,campaign,resolve,[],city)
`
	reject := func(script, reason string) {
		t.Helper()
		_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "invalid.star", fixture+script, g)
		if err == nil || !strings.Contains(err.Error(), reason) {
			t.Fatalf("%s: %v", script, err)
		}
	}
	for _, x := range []string{"-1", "None", "10.0", "True", `"10"`, "[10]", `{"untilWon":True}`, `{"untilWon":3}`, `{"untilWon":10,"x":1}`} {
		reject(fmt.Sprintf(`play(None,"start",["standard","off",2,"place",%s],yes,None,None)`, x), "bad victory goal")
	}
	reject(`play(None,"start",["standard","off",2,"skip",10],yes,None,None)`, "bad start")
	reject(`play(None,"start",["standard","off",2,"place",10,10],yes,None,None)`, "bad start")
	reject(`command(opened(),"goal",10)`, "wrong phase")
	reject("edited_action()", "changed victory goal")
	reject("bad_provider(True)", "changed victory goal")
	reject("bad_provider(False)", "changed victory goal")
	reject("change_policy(True)", "changed victory goal")
	reject("change_policy(False)", "changed victory goal")
}

// Audit independently of the executable comparison rows. The kernel's
// standard CLI prints only the three proofs named in its manifest.
// specscore:verifies feature/local-match#ac:victory
// specscore:verifies feature/local-match#ac:discard
// specscore:verifies feature/local-match#ac:island
// specscore:verifies feature/local-match#ac:placement
// specscore:verifies feature/local-match#ac:dice
func TestVictoryProofs(t *testing.T) {
	source, err := os.ReadFile("pack/Standard.lean")
	if err != nil {
		t.Fatal(err)
	}
	const checks = `
#print axioms goalBounds
#print axioms terminalReason
#print axioms boundedEnd
#print axioms Discard.safe
#print axioms Discard.half
#print axioms Island.noIronReplacement
#print axioms Island.randomRange
#print axioms roadLost
#print axioms openingBeforeSecondRoad
#print axioms StartingCards.recordedStartsUnchanged
#print axioms StartingCards.emptyHand
#print axioms StartingCards.nothingBeforeSecondRoad
#print axioms StartingCards.noSecondHomeCards
#print axioms Dice.noSeven
#print axioms Dice.ironSeven
#print axioms Discard.ironBeforeDebt
#print axioms Discard.farmBeforeDebt
#print axioms onlyTurnWins
#print axioms ClassicIsland.redsApart
#print axioms ClassicIsland.fourGeneralPorts
#print axioms FirstPlayer.namedSeatStarts
#print axioms FirstPlayer.onlySeatsStart
#print axioms Development.notInItsFirstTurn
#print axioms Development.tieKeepsHolder
#print axioms Development.levyTakesAll
#print axioms Bank.enough
#print axioms Bank.nobody
#print axioms Bank.withinSupply
#print axioms Bank.handReturns
#print axioms Bank.earlierBonus
#print axioms Bank.noBonusByDefault
#print axioms Bank.harvestInStock
#print axioms Bank.emptyBankEndsHarvest
#print axioms Bank.hidesHands
#print axioms Bank.showsShortage
#print axioms Pieces.upgradeReturnsPiece
#print axioms Pieces.upgradeStaysLegal
#print axioms Pieces.lossStaysLegal
#print axioms Pieces.lostCityFirst
#print axioms StartingCards.unnamedBefore
#print axioms ClassicIsland.portsApart
#print axioms ClassicIsland.ironTakesOneGeneralPort
#print axioms ClassicIsland.otherPortsStay
#print axioms ClassicIsland.threeGeneralPorts
#print axioms Building.settlementNeedsRoad
#print axioms Building.settlementsKeepDistance
#print axioms Building.rivalHoldsCorner
#print axioms Building.roadStopsAtRivals
#print axioms Score.everySource
`
	command := exec.Command("lean", "-DwarningAsError=true", "--stdin")
	command.Stdin = strings.NewReader(string(source) + checks)
	out, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("Lean: %v\n%s", err, out)
	}
	const want = `'goalBounds' depends on axioms: [propext, Classical.choice, Quot.sound]
'terminalReason' depends on axioms: [propext, Classical.choice, Quot.sound]
'boundedEnd' depends on axioms: [propext, Quot.sound]
'Discard.safe' depends on axioms: [propext]
'Discard.half' depends on axioms: [propext, Quot.sound]
'Island.noIronReplacement' depends on axioms: [propext, Classical.choice, Quot.sound]
'Island.randomRange' depends on axioms: [propext, Classical.choice, Quot.sound]
'roadLost' depends on axioms: [propext, Quot.sound]
'openingBeforeSecondRoad' depends on axioms: [propext, Classical.choice, Quot.sound]
'StartingCards.recordedStartsUnchanged' does not depend on any axioms
'StartingCards.emptyHand' depends on axioms: [propext]
'StartingCards.nothingBeforeSecondRoad' depends on axioms: [propext, Classical.choice, Quot.sound]
'StartingCards.noSecondHomeCards' depends on axioms: [propext]
'Dice.noSeven' depends on axioms: [propext, Classical.choice, Quot.sound]
'Dice.ironSeven' depends on axioms: [propext]
'Discard.ironBeforeDebt' does not depend on any axioms
'Discard.farmBeforeDebt' does not depend on any axioms
'onlyTurnWins' depends on axioms: [propext, Quot.sound]
'ClassicIsland.redsApart' depends on axioms: [propext, Classical.choice, Quot.sound]
'ClassicIsland.fourGeneralPorts' depends on axioms: [propext, Classical.choice, Quot.sound]
'FirstPlayer.namedSeatStarts' depends on axioms: [propext]
'FirstPlayer.onlySeatsStart' depends on axioms: [propext, Quot.sound]
'Development.notInItsFirstTurn' depends on axioms: [propext, Classical.choice, Quot.sound]
'Development.tieKeepsHolder' depends on axioms: [propext, Classical.choice, Quot.sound]
'Development.levyTakesAll' depends on axioms: [propext, Quot.sound]
'Bank.enough' depends on axioms: [propext]
'Bank.nobody' depends on axioms: [propext]
'Bank.withinSupply' depends on axioms: [propext, Classical.choice, Quot.sound]
'Bank.handReturns' depends on axioms: [propext, Quot.sound]
'Bank.earlierBonus' does not depend on any axioms
'Bank.noBonusByDefault' does not depend on any axioms
'Bank.harvestInStock' depends on axioms: [propext]
'Bank.emptyBankEndsHarvest' depends on axioms: [propext]
'Bank.hidesHands' depends on axioms: [propext, Quot.sound]
'Bank.showsShortage' depends on axioms: [propext, Classical.choice, Quot.sound]
'Pieces.upgradeReturnsPiece' depends on axioms: [propext, Quot.sound]
'Pieces.upgradeStaysLegal' depends on axioms: [propext, Classical.choice, Quot.sound]
'Pieces.lossStaysLegal' depends on axioms: [propext, Classical.choice, Quot.sound]
'Pieces.lostCityFirst' depends on axioms: [propext]
'StartingCards.unnamedBefore' depends on axioms: [propext]
'ClassicIsland.portsApart' does not depend on any axioms
'ClassicIsland.ironTakesOneGeneralPort' depends on axioms: [propext, Classical.choice, Quot.sound]
'ClassicIsland.otherPortsStay' depends on axioms: [propext, Classical.choice, Quot.sound]
'ClassicIsland.threeGeneralPorts' depends on axioms: [propext, Classical.choice, Quot.sound]
'Building.settlementNeedsRoad' depends on axioms: [propext]
'Building.settlementsKeepDistance' depends on axioms: [propext]
'Building.rivalHoldsCorner' depends on axioms: [propext, Classical.choice, Quot.sound]
'Building.roadStopsAtRivals' depends on axioms: [propext, Classical.choice, Quot.sound]
'Score.everySource' depends on axioms: [propext, Classical.choice, Quot.sound]`
	if !strings.HasSuffix(strings.TrimSpace(string(out)), want) {
		t.Fatalf("Unexpected goal proof dependencies:\n%s", out)
	}
}

// specscore:verifies feature/local-match#ac:victory
func TestRaceVictory(t *testing.T) {
	th := &starlark.Thread{Name: "race"}
	kernel, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	const fixture = mockCity + turnHelpers + `
def boundary():
    s = opened({"untilWon":13})
    for turn in [48,49,9999]:
        s["turn"] = turn
        command(s,"roll",[1,1,6])
        select(s,["wait"])
        if s["won"] or s["turn"] != turn+1:
            fail("arbitrary turn cutoff")
    for score,expected in [([0,13,13],0),([0,13,14],2),([0,1,0],1)]:
        s["score"] = score
        finish_move(s,provider(),False,13)
        if s["won"] != expected:
            fail("race result",score)
boundary()
results = [race_winner([0,high]+[other]*(n-1),goal)
    for goal in range(4,31) for n in range(2,5)
    for high in [goal-1,goal,goal+1] for other in [0,1,high]]
`
	g, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "race.star", fixture, kernel)
	if err != nil {
		t.Fatal(err)
	}
	want := model(t, "race")[3:]
	got := g["results"].(*starlark.List)
	if got.Len() != len(want) || got.Len() != 27*3*3*3 {
		t.Fatal("wrong race matrix size")
	}
	for i, result := range want {
		if got.Index(i).String() != result {
			t.Fatalf("race %d: want %s, got %v", i, result, got.Index(i))
		}
	}
}
