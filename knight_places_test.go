package standard

import "testing"

// specscore:verifies feature/local-match#ac:knight-places
func TestKnightPlaces(t *testing.T) {
	const fixture = mockCity + turnHelpers + `
# Seat one has a home at 0 and roads through 3 and 7 to a corner at 12.
def island(combat,guests=[],owner=1):
    s = opened()
    s["combat"] = combat
    s["sites"] = [[0,0,[]] for _ in s["sites"]]
    s["sites"][0],s["sites"][39] = [1,1,[]],[2,1,[]]
    s["roads"] = [[0,3,1],[3,7,1],[7,12,1]]
    if guests:
        s["sites"][12] = [owner,0,[[i+1,1] for i in range(guests)]]
    return s
def offered(s):
    return [m for m in candidates(s,yes,lambda s,ask: []) if m[0] in ("recruit","settle")]
def compare():
    out = []
    for combat in [False,True]:
        for knights in range(4):
            out.append("true" if can_settle_over(combat,knights) else "false")
            for home in [0,1]:
                for reached in [False,True]:
                    out.append("true" if can_recruit(combat,home,reached,knights) else "false")
    return out
def expect(name,got,want):
    if got != want:
        fail(name,got,want)
def check():
    recruits = lambda corners: [["recruit",v] for v in corners]
    # No home on any level accepts a recruit, in either kind of game.
    for combat in ["off","on"]:
        for home in [1,2,3]:
            s = island(combat)
            s["sites"][0][1] = home
            expect("free corners",[m for m in offered(s) if m[0] == "recruit"],recruits([3,7,12]))
            s["roads"] = []
            expect("no corner left",offered(s),[])
    expect("both sites",[m for m in offered(island("off")) if m[0] == "settle"],[["settle",7],["settle",12]])
    # An own knight keeps its corner until it leaves, unless Conquestor
    # lets it move into the new settlement.
    for combat,guests,site,recruit in [("off",1,False,False),("on",1,True,True),("on",2,False,True)]:
        moves = offered(island(combat,guests))
        expect("own knights",[["settle",12] in moves,["recruit",12] in moves,["settle",7] in moves],[site,recruit,True])
        moves = offered(island(combat,guests,2))
        expect("rival knights",[["settle",12] in moves,["recruit",12] in moves],[False,False])
    # A ready knight passes the own home at 0 without stopping there. The
    # corner that it leaves takes a settlement again.
    s = island("off",1)
    s["roads"].append([0,4,1])
    s["mobile"],s["progress"] = {"1":True},{"active":{"1":True}}
    expect("moves",sorted(knight_routes(s)),[["move",12,v,1] for v in [3,4,7]])
    apply_ordinary(s,["move",12,4,1],None,[])
    expect("left",[s["sites"][12],s["sites"][4],["settle",12] in offered(s)],[[0,0,[]],[1,0,[[1,1]]],True])
rows = compare()
check()
`
	compareFixture(t, "knight-places", fixture, 2*4*5)
}
