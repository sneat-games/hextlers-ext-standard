package standard

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	sj "go.starlark.net/lib/json"
	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

func marketCases(t *testing.T) []string {
	t.Helper()
	dir := t.TempDir()
	lean := func(args ...string) []string {
		cmd := exec.Command("lean", append([]string{"-DwarningAsError=true"}, args...)...)
		cmd.Env = append(os.Environ(), "LEAN_PATH="+dir)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("Lean: %v\n%s", err, out)
		}
		return strings.Split(strings.TrimSpace(string(out)), "\n")
	}
	lean("-o", filepath.Join(dir, "Standard.olean"), "pack/Standard.lean")
	rows := lean("MarketCases.lean")
	names := strings.Fields("priority fewerCards conservation stale once noOffer noAssent usedPartner offerCeiling inviteCeiling expiry closedRates noDealLimit noProposalBefore")
	if len(rows) != len(names)+2197+135 {
		t.Fatalf("got %d lines", len(rows))
	}
	for i, n := range names {
		heading := "'Market." + n + "' "
		line := rows[i]
		if line != heading+"does not depend on any axioms" && line != heading+"depends on axioms: [propext, Quot.sound]" && line != heading+"depends on axioms: [propext, Classical.choice, Quot.sound]" {
			t.Fatal(line)
		}
	}
	return rows[len(names):]
}

const marketFixture = mockCity + turnHelpers + `
def stub(*args):
    pass
def overlay(s):
    return {}
def none(s):
    return []
def ext(id):
    return {"id":id,"setup":centre_iron if id=="iron-world" else overlay,"offers":none,"permit":yes,"produce":stub,"apply":stub}
def extras(farm,iron):
    return ([ext("farm")] if farm else []) + ([ext("iron-world")] if iron else [])
def base(farm,iron,city):
    mode = "expansion" if city else "standard"
    s = play(None,"start",[mode,"off",3,"place"],yes,None,None,extras(farm,iron),provider())
    # Check geometry independently of the model's list of edge numbers.
    ends = {}
    for a,b,k in s["market"]["ports"]:
        if [a,b] not in s["edges"] or len([t for t in s["tiles"] if a in t and b in t]) != 1:
            fail("not a coastal edge")
        if a in ends or b in ends or (k != -1 and k not in s["market"]["kinds"]):
            fail("overlapping or disabled port")
        ends[a],ends[b] = True,True
    return s
def rates_at(s,home):
    v,p,n = home
    s["sites"][v] = [p,n,[]]
    rates = port_rates(s,s["market"])
    s["sites"][v] = [0,0,[]]
    return rates
def closed_at(s,home):
    s["market"]["closed"] = [["storm","Closed"]]
    rates = rates_at(s,home)
    s["market"].pop("closed")
    return rates
def market_start(homes):
    # Synthetic post-roll hands include commodities, shortages and a
    # nonparticipant. Real pass-and-build games are exercised separately.
    s = base(True,True,True)
    s["opening"],s["die"],s["dice"] = 0,7,[1,6,6]
    s["score"] = [0,1,1,1]
    s["bank"] = [[],[5,4,0,1,2,2],[0,2,2,1,1,1],[2,1,1,2,1,1]]
    s["goods"] = [[],[1,0,1],[0,1,1],[1,1,0]]
    for v,p,n in homes:
        s["sites"][v] = [p,n,[]]
    s["market"] = new_market(s)
    s["market"]["rev"] = 13
    return s
def submit(s,arg):
    return play(s,"market",arg,yes,None,None,extras(True,True),provider())
def ordinary_move(s,rotate):
    # Homes away from the ports keep everyone in the game.
    for v,p in [(22,1),(31,2),(39,3)]:
        s["sites"][v] = [p,1,[]]
    s["bank"][1][2],s["bank"][1][4] = 9,9
    s["stock"],s["roads"] = [0,1,0,0],[[22,28,1]] if [22,28] in s["edges"] else [[17,22,1]]
    ext = extras(True,True)
    s["menu"] = menu(s,yes,None,ext,provider())
    kind = "wait" if rotate else "road"
    index = [i for i,m in enumerate(s["menu"]) if m[0] == kind][0]
    play(s,"step",index,yes,None,None,ext,provider())
def snapshot(s):
    m = s["market"]
    return [m["rev"],m["sent"],m["used"],m["offer"],[[]]+[wallet(s,p) for p in [1,2,3]]]+([m["proposed"]] if classic(s) else [])
def hands_of(s):
    return [[]]+[wallet(s,p)[:] for p in [1,2,3]]
def restore_hands(s,hands):
    # The price of the move is not part of this comparison.
    for p in [1,2,3]:
        hold(s,p,hands[p][:])
def classic_start(hands):
    s = market_start([])
    s["classic"] = True
    s["market"] = new_market(s)
    s["market"]["rev"] = 13
    for p in [1,2,3]:
        hold(s,p,hands[p][:])
    return s
`

// specscore:verifies feature/local-match#ac:ports
// specscore:verifies feature/local-match#ac:market
// specscore:verifies feature/local-match#ac:proposals
func TestMarketModel(t *testing.T) {
	thread := &starlark.Thread{Name: "market"}
	thread.SetMaxExecutionSteps(8000000)
	mod, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	f, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "market.star", marketFixture, mod)
	if err != nil {
		t.Fatal(err)
	}
	decode, _ := sj.Module.Attr("decode")
	var current string
	invoke := func(fn starlark.Value, args ...starlark.Value) starlark.Value {
		t.Helper()
		v, err := starlark.Call(thread, fn, starlark.Tuple(args), nil)
		if err != nil {
			t.Fatalf("%s: %v", current, err)
		}
		return v
	}
	same := func(got, want starlark.Value) {
		t.Helper()
		if ok, err := starlark.Equal(got, want); err != nil || !ok {
			t.Fatalf("%s\ngot %v want %v (%v)", current, got, want, err)
		}
	}
	var s starlark.Value
	market := func(key string) starlark.Value {
		m, _, _ := s.(*starlark.Dict).Get(starlark.String("market"))
		v, _, _ := m.(*starlark.Dict).Get(starlark.String(key))
		return v
	}
	for _, line := range marketCases(t) {
		current = line
		row := invoke(decode, starlark.String(line)).(*starlark.List)
		row.Freeze()
		switch row.Index(0) {
		case starlark.String("ports"):
			s = invoke(f["base"], row.Index(1), row.Index(2), row.Index(3))
			same(market("kinds"), row.Index(4))
			same(market("ports"), row.Index(5))
		case starlark.String("rate"):
			same(invoke(f["rates_at"], s, row.Index(1)), row.Index(2))
		case starlark.String("closed"):
			same(invoke(f["closed_at"], s, row.Index(1)), row.Index(2))
		case starlark.String("start"):
			s = invoke(f["market_start"], row.Index(1))
			same(market("rates"), row.Index(2))
			same(invoke(f["snapshot"], s), row.Index(3))
		case starlark.String("classic"):
			s = invoke(f["classic_start"], row.Index(1))
			same(invoke(f["snapshot"], s), row.Index(2))
		case starlark.String("ordinary"):
			hands := invoke(f["hands_of"], s)
			invoke(f["ordinary_move"], s, row.Index(1))
			invoke(f["restore_hands"], s, hands)
			same(invoke(f["snapshot"], s), row.Index(2))
		case starlark.String("trade"):
			_, err := starlark.Call(thread, f["submit"], starlark.Tuple{s, row.Index(1)}, nil)
			if (err == nil) != bool(row.Index(2).Truth()) {
				t.Fatalf("%s: %v", line, err)
			}
			same(invoke(f["snapshot"], s), row.Index(3))
		default:
			t.Fatal(line)
		}
	}
}

// specscore:verifies feature/local-match#ac:ports
// specscore:verifies feature/local-match#ac:market
func TestMarketTurns(t *testing.T) {
	th := &starlark.Thread{Name: "market-turns"}
	th.SetMaxExecutionSteps(4000000)
	mod, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	const fixture = marketFixture + `
def live():
    s = play(None,"start",["standard","on",2,"place"],yes,campaign,resolve)
    select(s,["settle",6])
    if s["market"]["rates"] != [2,4,4,0,4,4,0,0,0]:
        fail("wrong initial port")
    for _ in range(7):
        command(s,"step",0)
    command(s,"roll",[1,4])
    if ["trade"] in s["menu"] or s["market"]["rev"] != 9:
        fail("old menu or stale revision")
    return s
def wood(n):
    return [n,0,0,0,0,0,0,0,0]
stone = [0,1,0,0,0,0,0,0,0]
def exchange_bank():
    s = live()
    before = s["bank"][1][:]
    command(s,"market",["bank",9,wood(2),stone])
    if s["bank"][1] != [before[0]-2,before[1]+1]+before[2:] or s["p"] != 1 or s["die"] != 5:
        fail("wrong bank effect")
    if s["menu"] != menu(s,yes,campaign,[]):
        fail("menu was not refreshed")
    exchange(s)
    if s["market"]["used"] != [2] or s["market"]["sent"] != 1:
        fail("missing partner")
    command(s,"step",0)
    if s["market"]["used"] or s["market"]["sent"] or s["market"]["rev"] != 14:
        fail("turn left stale trade state")
def snapshot_consent():
    s = live()
    initial = s["bank"][1][:]
    give, peers = wood(1), [2]
    command(s,"market",["offer",9,give,stone,peers])
    peers.clear()
    command(s,"market",["reply",10,2,give,stone])
    give[0] = 2
    if s["market"]["offer"]["give"] != wood(1):
        fail("offer changed after publication")
    command(s,"market",["accept",11,2])
    if s["bank"][1] != [initial[0]-1,initial[1]+1]+initial[2:]:
        fail("approved terms changed")
def mixed_basket():
    for homes, rate in [([],4), ([[37,1,2]],3), ([[6,1,1]],2)]:
        for count in (2,3):
            s = market_start(homes)
            s["bank"][1][0] = 12
            submit(s,["bank",13,wood(rate*count),[0,count,0,0,0,0,0,0,0]])
            if s["bank"][1][:2] != [12-rate*count,4+count]:
                fail("wrong bulk price")
    s = market_start([])
    s["bank"][2][2] = 4
    give, take = [2,1,0,0,0,0,0,0,0], [0,0,4,0,0,0,0,0,0]
    submit(s,["offer",13,give,take,[2]])
    submit(s,["reply",14,2,give,take])
    if s["market"]["offer"]["replies"] != {"2":[give,take]}:
        fail("unmodified acceptance changed")
    submit(s,["accept",15,2])
    if s["bank"] != [[],[3,3,4,1,2,2],[2,3,0,1,1,1],[2,1,1,2,1,1]]:
        fail("wrong final balances for two wood and one stone for four brick")
    if s["market"]["offer"] != None or s["market"]["used"] != [2]:
        fail("unsettled offer")
def base_resources():
    s = live()
    before = [hand[:] for hand in s["bank"]]
    give, take = [0,0,1,0,1,0,0,0,0], [0,0,0,0,0,1,0,0,0]
    command(s,"market",["offer",9,give,take,[2]])
    command(s,"market",["reply",10,2,give,take])
    command(s,"market",["accept",11,2])
    for seat,sign in [(1,1),(2,-1)]:
        if s["bank"][seat] != [count+sign*(take[k]-give[k]) for k,count in enumerate(before[seat])]:
            fail("wrong brick-grain-wool exchange without Farm")
def siege(s,m):
    s["sites"][6] = [2,0,[[1,1]]]
def expiry():
    s = live()
    command(s,"market",["offer",9,wood(1),stone,[2]])
    command(s,"market",["reply",10,2,wood(1),stone])
    select(s,["remove"])
    if s["market"]["offer"] != None or s["market"]["sent"] != 1:
        fail("ordinary action must void offers without restoring quota")
    command(s,"market",["offer",12,wood(1),stone,[2]])
    command(s,"step",0)
    if s["market"]["offer"] != None or s["market"]["sent"]:
        fail("end turn must clear offer")
    command(s,"roll",[1,4])
    play(s,"step",s["menu"].index(["attack"]),yes,campaign,siege)
    if s["market"]["rates"][0] == 2:
        fail("bare knight took port")
    command(s,"step",0)
    if s["market"]["rates"][0] == 2:
        fail("destroyed home retained port")
def blocked(s,m):
    return m[0] != "trade"
def veto():
    s = market_start([])
    ext = extras(True,True)
    ext[1]["permit"] = blocked
    play(s,"market",["bank",13,wood(4),stone],yes,None,None,ext,provider())
def eliminated_peer():
    s = live()
    s["score"][2] = 0
    command(s,"market",["offer",9,wood(1),stone,[2]])
def before():
    s = live()
    s["cards"][2] = 1
    command(s,"step",0)
    command(s,"market",["offer",10,wood(1),stone,[1]])
def revoked_funds():
    s = live()
    command(s,"market",["offer",9,wood(1),stone,[2]])
    command(s,"market",["reply",10,2,wood(1),stone])
    s["bank"][2][1] = 0
    command(s,"market",["accept",11,2])
def opening():
    s = play(None,"start",["standard","off",2,"place"],yes,None,None)
    command(s,"market",["offer",0,wood(1),stone,[2]])
def injected(s):
    return [["trade"]]
def inject():
    s = live()
    menu(s,yes,campaign,[{"offers":injected}])
def finished():
    s = live()
    select(s,["attack"])
    command(s,"market",["offer",10,wood(1),stone,[2]])
`
	f, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "market-turns.star", fixture, mod)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ script, want string }{
		{`exchange_bank()`, ""},
		{`command(live(),"market",["offer",9,[0.0]*9,stone,[2],[1,0]])`, "unavailable terms"},
		{`command(live(),"market",["offer",9,wood(0),stone,[2],[True,0]])`, "unavailable terms"},
		{`command(live(),"market",["offer",9,wood(0),stone,[2],[-1,0]])`, "unavailable terms"},
		{`command(live(),"market",["offer",9,wood(0),stone,[2],[1]])`, "unavailable terms"},
		{`command(live(),"market",["offer",9,wood(0),stone,[2],1])`, "unavailable terms"},
		{`command(live(),"market",["offer",9,wood(1),stone,[2],[0,0]])`, "unavailable terms"},
		{`command(live(),"market",["offer",9,[1,1,1,0,1,1,0,0,0],wood(0),[2],[0,1]])`, "unavailable terms"},
		{`snapshot_consent()`, ""},
		{`mixed_basket()`, ""},
		{`base_resources()`, ""},
		{`expiry()`, ""},
		{`opening()`, "trade unavailable"},
		{`before()`, "trade unavailable"},
		{`finished()`, "invalid command"},
		{`revoked_funds()`, "trade unavailable"},
		{`eliminated_peer()`, "unavailable audience"},
		{`veto()`, "trade blocked"},
		{`inject()`, "trades require market commands"},
		{`command(live(),"market",["bank",9,wood(3),stone])`, "wrong bank price"},
		{`command(live(),"market",["bank",9,wood(2),[0,0,0,0,0,0,1,0,0]])`, "unavailable terms"},
		{`command(live(),"market",["offer",9,wood(1),[0,0,0,1,0,0,0,0,0],[2]])`, "unavailable terms"},
		{`command(live(),"market",["offer",9,wood(1),[0,-1,0,0,0,0,0,0,0],[2]])`, "unavailable terms"},
		{`command(live(),"market",["offer",9,wood(1),[0,0,1,0,0,0,0],[2]])`, "unavailable terms"},
		{`command(live(),"market",["bank",9,wood(True),stone])`, "unavailable terms"},
		{`command(live(),"market",["bank",9,wood(2),stone,1])`, "invalid or stale trade"},
		{`command(live(),"market",["offer",9,wood(1),stone,[2.0]])`, "unavailable audience"},
		{`command(live(),"market",["offer",9.0,wood(1),stone,[2]])`, "invalid or stale trade"},
		{`command(live(),"market",["accept",9,2,wood(1),stone])`, "invalid or stale trade"},
	} {
		_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "market-check.star", tc.script, f)
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Fatalf("%s: %v", tc.script, err)
		}
	}
}
