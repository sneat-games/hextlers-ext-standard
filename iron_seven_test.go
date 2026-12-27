package standard

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// Model the companion callbacks here. The host checks real provider pins.
const ironSeven = suppliesFixture + `
def metal(s,i):
    s["calls"].append(["iron",i])

def bonus(s,i):
    s["calls"].append(["farm",i])
    seat,v = s["farms"][i],s["farmSites"][i]
    if seat and v in s["tiles"][i] and s["sites"][v][0] == seat and s["sites"][v][1] >= 2:
        s["bank"][seat][s["terrain"][i][0]] += 1

def second(s,i):
    s["calls"].append(["city",i])
    for v in s["tiles"][i]:
        owner,level,_ = s["sites"][v]
        if level >= 2:
            s["bank"][owner][s["terrain"][i][0]] += 1

def event_first(s,red,event):
    if s["bank"][1][3] or s["bank"][2][3]:
        fail("iron before event")
    s["calls"].append(["event",red])
    city_event(s,red,event)

def sample(cities,level,limit,farm,target,white):
    ext = packs(farm,True)
    if farm:
        ext[0]["produce"] = bonus
    ext[-1]["produce"] = metal
    city = provider()
    city.update({"event":event_first,"produce":second})
    mode = "expansion" if cities else "standard"
    s = play(None,"start",[mode,"off",2,"place",12,["random",target,-1]],yes,None,None,ext,city)
    # A city (or metropolis) and settlement for seat 1, plus the roller's
    # settlement. The three alternate corners obey the distance rule.
    a,_,b,_,c,_ = s["tiles"][target]
    s["sites"][a],s["sites"][c] = [1,level,[]],[1,1,[]]
    s["sites"][b] = [2,1,[[1,3]]] if cities else [2,1,[]]
    s["score"],s["opening"],s["p"] = [0,level+1,1],0,2
    s["bank"] = [[],[limit-3-int(cities)]+[0]*5,[7-int(cities)]+[0]*5]
    if cities:
        s["goods"] = [[],[0,0,1],[0,1,0]]
        s["guilds"][target] = -1
        if limit == 9:
            s["walls"][a] = 1
    if farm:
        s["farms"][target] = 1
        s["farmSites"] = [-1]*19
        s["farmSites"][target] = a
    s["calls"] = []
    dice = [white,7-white]
    play(s,"roll",dice+([1] if cities else []),yes,None,None,ext,city)
    expected = ([["event",7-white]] if cities else []) + ([["farm",target]] if farm else [])
    expected += [["iron",target]] + ([["city",target]] if cities else [])
    if s["calls"] != expected or s["awards"] != ([2] if cities else []):
        fail("wrong production order",s["calls"])
    if s["bank"] != [[],[limit-3-int(cities),0,0,3+int(farm),0,0],[7-int(cities),0,0,1,0,0]]:
        fail("wrong seven income",s["bank"])
    if cities and s["goods"] != [[],[0,0,1],[0,1,0]]:
        fail("wrong commodity income")
    if s["p"] != 2 or s["discard"] != 4 or s["roller"] != 2:
        fail("debt before iron")
    income = [s["bank"][1][3],s["bank"][2][3]]
    debts = [[s["p"],s["discard"]]]+s["queue"]
    # A freshly produced iron card is available immediately. Each later
    # choice must preserve the recorded debt of the other participant.
    play(s,"step",s["menu"].index(["discard",3]),yes,None,None,ext,city)
    if s["bank"][2][3] or s["discard"] != 3 or s["queue"] != debts[1:]:
        fail("wrong debit or changed queue")
    for _ in range(8):
        if s["discard"]:
            play(s,"step",0,yes,None,None,ext,city)
    if s["bank"][1][0]+s["bank"][1][3]+int(cities) != limit-3+income[0]-(debts[1][1] if len(debts)==2 else 0):
        fail("wrong final hand after queued discards")
    if s["calls"] != expected or s["discard"] or s["queue"] or s["roller"] or s["p"] != 2 or s["menu"][0] != ["wait"]:
        fail("repeat payment or wrong roller")
    return "%s %s %s %s" % (target,dice,income,debts)

def controls():
    for mode in ["standard","expansion"]:
        for choice in [["center",0,-1]]+[["replace",0,k] for k in [0,1,2,4,5]]:
            city = provider()
            s = play(None,"start",[mode,"off",2,"place",12,choice],yes,None,None,[],city)
            s["score"],s["opening"] = [0,2,1],0
            s["sites"][18] = [1,2,[]]
            s["bank"] = [[],[7]+[0]*5,[0]*6]
            dice = [6,1]+([1] if mode == "expansion" else [])
            play(s,"roll",dice,yes,None,None,[],city)
            if s["discard"] or s.get("paid",[]) or s["bank"] != [[],[7]+[0]*5,[0]*6]:
                fail("non-iron seven paid income")

def four_seats():
    ext,city = packs(True,True),provider()
    ext[0]["produce"],ext[1]["produce"] = bonus,metal
    city.update({"event":event_first,"produce":second})
    s = play(None,"start",["expansion","off",4,"place",12,["corner",5,-1]],yes,None,None,ext,city)
    a,_,b,_,c,_ = s["tiles"][18]
    s["sites"][a],s["sites"][b],s["sites"][c] = [1,1,[]],[2,2,[]],[3,2,[]]
    s["walls"][b],s["guilds"][18] = 2,-1
    s["farmSites"] = [-1]*19
    s["farms"][18],s["farmSites"][18] = 3,c
    s["score"],s["opening"],s["p"] = [0,1,2,2,0],0,3
    # Eliminated seat four retains a large hand but has no discard debt.
    s["bank"] = [[]]+[[n]+[0]*5 for n in [7,8,7,12]]
    s["calls"] = []
    play(s,"roll",[3,4,1],yes,None,None,ext,city)
    if [hand[3] for hand in s["bank"][1:]] != [1,2,3,0] or s["limits"] != [0,7,9,7,7]:
        fail("four-seat income or protection")
    if [s["p"],s["discard"]] != [3,5] or s["queue"] != [[1,4],[2,5]]:
        fail("four-seat debt order")
    for seat,count in [(3,5),(1,4),(2,5)]:
        for remaining in range(count,0,-1):
            if s["p"] != seat or s["discard"] != remaining:
                fail("wrong discard responder")
            play(s,"step",0,yes,None,None,ext,city)
    if s["p"] != 3 or s["discard"] or s["queue"] or s["bank"][4] != [12]+[0]*5:
        fail("wrong restored roller or eliminated hand")
    if s["calls"] != [["event",4],["farm",18],["iron",18],["city",18]]:
        fail("repeated payment")

def cases(cities,level,limit):
    return [sample(cities,level,limit,farm,target,white)
            for farm in [False,True] for target in [4,9] for white in range(1,7)]
`

// specscore:verifies feature/local-match#ac:discard
// specscore:verifies feature/local-match#ac:production
// specscore:verifies feature/local-match#ac:dice
func TestIronSeven(t *testing.T) {
	want := model(t, "iron-seven")[3:]
	profiles := []string{"False,2,7", "True,2,7", "True,2,9", "True,3,7", "True,3,9"}
	const perProfile = 2 * 2 * 6
	if len(want) != len(profiles)*perProfile {
		t.Fatal("unexpected Lean row count", len(want))
	}
	for i, profile := range profiles {
		// Isolate each set of 24 complete roll and discard sequences in the
		// usual fixture budget, including every white/red combination.
		t.Run(profile, func(t *testing.T) {
			th := &starlark.Thread{Name: "iron-seven"}
			th.SetMaxExecutionSteps(8000000)
			rules, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			fixture := ironSeven + fmt.Sprintf("rows = cases(%s)\n", profile)
			if i == 0 {
				fixture += "controls()\nfour_seats()\n"
			}
			got, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "seven.star", fixture, rules)
			if err != nil {
				t.Fatal(err)
			}
			rows := got["rows"].(*starlark.List)
			if rows.Len() != perProfile {
				t.Fatal("unexpected Starlark row count", rows.Len())
			}
			for j, expected := range want[i*perProfile : (i+1)*perProfile] {
				if row, _ := starlark.AsString(rows.Index(j)); row != expected {
					t.Fatalf("row %d: %s vs %s", j, row, expected)
				}
			}
		})
	}
}

// specscore:verifies feature/local-match#ac:discard
func TestIronSevenMutation(t *testing.T) {
	source, err := os.ReadFile("pack/standard.star")
	if err != nil {
		t.Fatal(err)
	}
	const early = "        if s[\"iron\"]:\n            produce(s,extras,city)\n"
	const debt = "        set_limits(s,city)\n        seven(s)\n"
	broken := strings.Replace(string(source), early+debt, debt+early, 1)
	if broken == string(source) {
		t.Fatal("could not mutate production and debt order")
	}
	th := &starlark.Thread{Name: "late-iron"}
	rules, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "late.star", broken, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = starlark.ExecFileOptions(&syntax.FileOptions{}, th, "probe.star", ironSeven+"sample(True,2,9,True,4,6)", rules)
	if err == nil || !strings.Contains(err.Error(), "debt before iron") {
		t.Fatalf("missed early debt: %v", err)
	}
}
