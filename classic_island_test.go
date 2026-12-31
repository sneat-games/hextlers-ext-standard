package standard

import (
	"fmt"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// These helpers open one classic game with any island and first seat.
const classicIslandFixture = `
def classic_start(mode,seats,island,first=None,iron=False,rules=True,port=0):
    last = [list(range(18))]*3 if mode == "expansion" else {"development":list(range(25))}
    options = {"startingCards":"second"}
    if rules:
        options["classic"] = True
    if first != None:
        options["first"] = first
    if port != None and iron and rules:
        options["ironPort"] = port
    return play(None,"start",[mode,"off",seats,"place",{"untilWon":10},island,last,options],yes,None,None,packs(False,iron),selected_city())
def turn(s,op,arg):
    play(s,op,arg,yes,None,None,[],selected_city())
`

func classicCase(t *testing.T, script string) (starlark.StringDict, error) {
	t.Helper()
	th := &starlark.Thread{Name: "classic"}
	th.SetMaxExecutionSteps(400000000)
	names, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "fixture.star", startingCardsFixture+classicIslandFixture, names)
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range fixture {
		names[name] = value
	}
	return starlark.ExecFileOptions(&syntax.FileOptions{}, th, "case.star", script, names)
}

func classicRows(t *testing.T, mode, script string, count int) {
	t.Helper()
	got, err := classicCase(t, script)
	if err != nil {
		t.Fatal(err)
	}
	rows, want := got["rows"].(*starlark.List), model(t, mode)[3:]
	if rows.Len() != count || len(want) != count {
		t.Fatal(rows.Len(), len(want), count)
	}
	for i, expected := range want {
		if row, _ := starlark.AsString(rows.Index(i)); row != expected {
			t.Fatalf("%s row %d: %s, want %s", mode, i, row, expected)
		}
	}
}

func refuses(t *testing.T, script, reason string) {
	t.Helper()
	if _, err := classicCase(t, script); err == nil || !strings.Contains(err.Error(), reason) {
		t.Fatalf("%s: %v", script, err)
	}
}

// specscore:verifies feature/local-match#ac:classic-island
func TestClassicIslands(t *testing.T) {
	classicRows(t, "classic-island", `
def facts(s):
    fields = [(s["tiles"][i],n) for i,(_,n) in enumerate(s["terrain"])]
    for i,(tile,n) in enumerate(fields):
        for other,m in fields[:i]:
            if any([v in other for v in tile]) and (n == m or (n in (6,8) and m in (6,8))):
                fail("numbers clash",n,m)
    return [str([k for k,_ in s["terrain"]]),str([n for _,n in s["terrain"]]),str(s["odds"]),
            str([m[1] for m in s["menu"]]),str(s["market"]["ports"])]
def arrangement(k):
    left,out = list(range(6)),[]
    for size in [120,24,6,2,1,1]:
        out.append(left.pop(k//size))
        k %= size
    return out
def run():
    out = []
    for iron in [False,True]:
        for corner in range(6):
            for desert in range(19):
                order = [7*(i+19-desert)%19 for i in range(19)]
                s = classic_start("standard",3,["shuffled",order,corner,arrangement((19*corner+desert)*37%720)],iron=iron,port=(corner+desert)%4)
                if s["robber"] != (-1 if iron else desert):
                    fail("robber is not on the desert")
                out.extend(facts(s))
        out.extend(facts(classic_start("standard",3,["intro",0,-1],iron=iron)))
        out.extend(facts(classic_start("expansion",3,["intro",0,-1],iron=iron)))
    sides = {}
    for tile in classic_start("standard",2,["intro",0,-1])["tiles"]:
        for i,a in enumerate(tile):
            side = tuple(sorted([a,tile[(i+1)%6]]))
            sides[side] = sides.get(side,0)+1
    for k in range(720):
        ports = shore_ports(arrangement(k))
        ends = [v for a,b,_ in ports for v in (a,b)]
        if (len({v:True for v in ends}) != 18 or any([sides.get((a,b)) != 1 for a,b,_ in ports]) or
            sorted([kind for _,_,kind in ports]) != [-1,-1,-1,-1,0,1,2,4,5]):
            fail("bad coast",k)
        out.append(str(ports))
    return out
rows = run()
`, 2*(6*19+2)*5+720)
}

// specscore:verifies feature/local-match#ac:iron-port
func TestIronPorts(t *testing.T) {
	classicRows(t, "iron-ports", dealtBoards+`
def arrangement(k):
    left,out = list(range(6)),[]
    for size in [120,24,6,2,1,1]:
        out.append(left.pop(k//size))
        k %= size
    return out
def run():
    out = [str(iron_ports(shore_ports(arrangement(k)),n)) for k in range(720) for n in range(4)]
    for fields,labels,kinds in BOARDS:
        island = ["dealt",[[k,labels[i]] for i,k in enumerate(fields)],kinds]
        for n in range(4):
            out.append(str(classic_start("standard",2,island,iron=True,port=n)["market"]["ports"]))
    return out
rows = run()

def check():
    islands = [["shuffled",list(range(19)),2,[3,0,5,1,4,2]],["random",4,-1],["corner",1,-1],["center",0,-1],["intro",0,-1]]
    for mode in ["standard","expansion"]:
        for island in islands:
            plain = classic_start(mode,2,island)
            if "ironPort" in plain or len([p for p in plain["market"]["ports"] if p[2] == -1]) != 4:
                fail("Iron World changed another game")
            for n in range(4):
                s = classic_start(mode,2,island,iron=True,port=n)
                ports = s["market"]["ports"]
                if s["ironPort"] != n or ports != iron_ports(plain["market"]["ports"],n) or sorted([p[2] for p in ports]) != [-1,-1,-1,0,1,2,3,4,5]:
                    fail("wrong iron port",mode,island,n)
                # A home there pays two iron for one other card.
                site = [p for p in ports if p[2] == 3][0][0]
                s["sites"][site] = [s["p"],1,[]]
                rates = port_rates(s,s["market"],None)
                if rates[3] != 2 or rates[0] != 4:
                    fail("wrong iron rate",rates)
check()
`, 4*720+3*4)
}

// specscore:verifies feature/local-match#ac:iron-port
func TestRejectInvalidIronPort(t *testing.T) {
	for _, port := range []string{`None`, `-1`, `4`, `True`, `"0"`, `1.0`, `[0]`} {
		refuses(t, fmt.Sprintf(`classic_start("standard",2,["center",0,-1],iron=True,port=%s)`, port), "bad iron port")
	}
	for _, options := range []string{`{"startingCards":"second","ironPort":1}`, `{"startingCards":"second","classic":True,"ironPort":1}`} {
		if err := startingCards(t, fmt.Sprintf(`play(None,"start",profile("standard")+[%s],yes,None,None)`, options)); err == nil || !strings.Contains(err.Error(), "bad iron port") {
			t.Fatalf("%s: %v", options, err)
		}
	}
}

// specscore:verifies feature/local-match#ac:classic-island
func TestIntroductoryHomes(t *testing.T) {
	if _, err := classicCase(t, `
def check():
    # Wood, stone, brick, iron, grain, wool, in the order of the seats.
    hands = [[1,0,0,0,1,1],[0,1,1,0,1,0],[0,0,1,0,1,1],[0,0,2,0,1,0]]
    for n in [2,3,4]:
        for first in range(1,n+1):
            s = classic_start("standard",n,["intro",1,-1],first)
            if s["p"] != first or s["opening"] or s["menu"] or s["die"] or s["before"] or s["turn"] != 1:
                fail("not ready for the first roll")
            if s["bank"][1:] != hands[:n] or s["score"] != [0]+[2]*n or s["stock"] != [0]+[13]*n or s["route"]["lengths"] != [0]+[1]*n:
                fail("wrong start",n,s["bank"])
            homes = [v for v,site in enumerate(s["sites"]) if site[1]]
            if len(homes) != 2*n or any([a in homes and b in homes for a,b in s["edges"]]):
                fail("homes too close")
            if len(s["roads"]) != 2*n or any([[a,b] not in s["edges"] or p not in (s["sites"][a][0],s["sites"][b][0]) for a,b,p in s["roads"]]):
                fail("loose road")
            turn(s,"roll",[1,2])
            if s["menu"][0] != ["wait"]:
                fail("no first turn")
check()
`); err != nil {
		t.Fatal(err)
	}
}

// specscore:verifies feature/local-match#ac:classic-island
func TestRejectInvalidClassicIslands(t *testing.T) {
	const order, coast = "list(range(19))", "list(range(6))"
	for _, island := range []string{
		`["shuffled"]`, `["shuffled",` + order + `,0]`, `["shuffled",` + order + `,6,` + coast + `]`, `["shuffled",` + order + `,-1,` + coast + `]`,
		`["shuffled",` + order + `,True,` + coast + `]`, `["shuffled",[0]*19,0,` + coast + `]`, `["shuffled",` + order + `,0,[0]*6]`,
		`["shuffled",range(19),0,` + coast + `]`, `["shuffled",` + order + `,0,` + coast + `,0]`, `["Shuffled",` + order + `,0,` + coast + `]`,
		`["intro"]`, `["intro",2,-1]`, `["intro",0,0]`, `["intro",True,-1]`, `["intro",0,-1,0]`,
	} {
		refuses(t, fmt.Sprintf(`classic_start("standard",2,%s)`, island), "bad start island")
	}
	for _, island := range []string{`["intro",0,-1]`, `["shuffled",` + order + `,0,` + coast + `]`} {
		refuses(t, fmt.Sprintf(`classic_start("standard",2,%s,rules=False)`, island), "bad start island")
	}
	refuses(t, `classic_start("expansion",2,["intro",1,-1])`, "introductory homes need Standard")
}

// specscore:verifies feature/local-match#ac:classic-island
func TestClassicPortsOnEarlierLayouts(t *testing.T) {
	if _, err := classicCase(t, `
def check():
    for mode in ["standard","expansion"]:
        for island in [["random",4,-1],["corner",2,-1],["center",0,-1],["replace",0,1]]:
            now,old = classic_start(mode,2,island),classic_start(mode,2,island,rules=False)
            if now["terrain"] != old["terrain"] or now["market"]["ports"] != shore_ports(range(6)) or len(old["market"]["ports"]) != 8:
                fail("wrong ports",mode,island)
check()
`); err != nil {
		t.Fatal(err)
	}
}

// specscore:verifies feature/local-match#ac:first-player
func TestFirstPlayer(t *testing.T) {
	names, err := classicCase(t, `
def order(first,n):
    for mode in ["standard","expansion"]:
        s,out = classic_start(mode,n,["intro",0,-1],first),[]
        for i in range(4*n):
            if i%2 == 0:
                out.append(s["p"])
            turn(s,"step",0)
        if s["p"] != first or s["first"] != first or s["turn"] != 1:
            fail("the first player does not begin",s["p"],first)
    return str(out)
def named(first,n):
    old,s = classic_start("standard",n,["intro",0,-1]),classic_start("standard",n,["intro",0,-1],first)
    if s.pop("first") != s["p"] or "first" in old or old["p"] != 1:
        fail("wrong first player")
    seat,s["p"] = s["p"],1
    if s != old:
        fail("the first player changed more than the turn")
    return seat
`)
	if err != nil {
		t.Fatal(err)
	}
	rows := model(t, "first-player")[3:]
	if len(rows) != 9+3*7 {
		t.Fatal(len(rows))
	}
	for _, row := range rows {
		part := strings.Split(row, "|")
		got, err := starlark.EvalOptions(&syntax.FileOptions{}, &starlark.Thread{Name: "first-player"}, "case", fmt.Sprintf("%s(%s,%s)", part[0], part[1], part[2]), names)
		if part[3] == "0" {
			if err == nil || !strings.Contains(err.Error(), "bad first player") {
				t.Fatalf("%s: %v %v", row, got, err)
			}
		} else if err != nil || strings.Trim(got.String(), `"`) != part[3] {
			t.Fatalf("%s: %v %v", row, got, err)
		}
	}
	for _, options := range []string{`rules=False,first=1`, `first=True`, `first="1"`, `first=1.0`, `first=[1]`, `first=-1`} {
		refuses(t, fmt.Sprintf(`classic_start("standard",2,["center",0,-1],%s)`, options), "bad first player")
	}
}

// specscore:verifies feature/local-match#ac:turn-winner
func TestTurnWinner(t *testing.T) {
	classicRows(t, "turn-winner", `
def run():
    out = []
    for goal in [4,10,13,30]:
        for n in [2,3,4]:
            for mask in range(1,1 << (2*n)):
                scores = [0]+[[0,goal-1,goal,goal+1][(mask >> (2*i))%4] for i in range(n)]
                out.append(str([turn_winner(scores,goal,seat) for seat in range(1,n+1)]))
    for mask in range(1,729):
        cells = [mask//size%9 for size in (1,9,81)]
        scores = [0]+[[0,8,9][cell%3] for cell in cells]
        if any(scores):
            hands = [[]]+[["charter"]*(cell//3) for cell in cells]
            winners = []
            for seat in (1,2,3):
                s = {"score":scores[:],"goal":10,"p":seat,"development":{"hands":hands}}
                winners.append(classic_result(s))
            out.append(str(winners))
    return out
rows = run()
`, 4*(15+63+255)+702)
	if _, err := classicCase(t, `
def ready():
    s = classic_start("standard",3,["intro",0,-1])
    for _ in range(12):
        turn(s,"step",0)
    turn(s,"roll",[1,1])
    return s
def give(s,points):
    # Refreshing the score counts these settlements again.
    s["sites"],s["roads"],spot = [[0,0,[]] for _ in s["sites"]],[],0
    for p,n in enumerate(points):
        for _ in range(n):
            s["sites"][spot] = [p+1,1,[]]
            spot += 1
    s["score"] = [0]+points
def hide(s,p):
    s["development"]["hands"][p],s["cards"][p] = ["charter"],1
def end(s):
    s["menu"] = menu(s,yes,None,[],None)
    turn(s,"step",0)
def check():
    # A rival at the goal waits for its own turn, then wins before rolling.
    s = ready()
    give(s,[3,3,10])
    end(s)
    if s["won"] or s["p"] != 2 or s["turn"] != 2:
        fail("a rival won in another turn",s["won"])
    turn(s,"roll",[1,1])
    end(s)
    if s["won"] != 3 or s["p"] != 3 or s["die"] or s["menu"] or s["before"]:
        fail("no victory at the start of the turn",s["won"])
    # Equal or higher rivals do not stop the player on turn.
    s = ready()
    give(s,[9,10,12])
    hide(s,1)
    end(s)
    if s["won"] != 1 or s["score"][1] != 10:
        fail("hidden points of the player on turn do not count",s["won"],s["score"])
    # Hidden points of a rival stay hidden in the turn of another player.
    s = ready()
    give(s,[3,3,9])
    hide(s,3)
    end(s)
    if s["won"] or s["score"][3] != 9:
        fail("revealed the points of a rival",s["score"])
check()
`); err != nil {
		t.Fatal(err)
	}
}
