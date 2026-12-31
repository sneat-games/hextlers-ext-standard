package standard

import (
	"strings"
	"testing"
)

// The fixture plays whole classic games on the ordinary island.
var classicFixture = startingCardsFixture + `
def classic_game(mode="expansion",seats=3,seventh=None,farm=False,iron=False):
    start = profile(mode,seventh)
    start[2] = seats
    ext = packs(farm,iron)
    s = play(None,"start",start+[{"startingCards":"second","classic":True}],yes,None,None,ext,selected_city())
    for _ in range(4*seats):
        go(s,"step",0,ext)
    if s["before"]:
        go(s,"step",0,ext)
    return s
def go(s,op,arg,ext=[]):
    play(s,op,arg,yes,None,None,ext,selected_city())
def clear(s):
    # An empty board and empty hands. The tests place what they need.
    s["sites"] = [[0,0,[]] for _ in s["sites"]]
    empty(s)
def empty(s):
    for p in range(1,len(s["score"])):
        hold(s,p,[0]*9)
def equal(got,want,note=""):
    if got != want:
        fail("got %s, want %s %s" % (got,want,note))
def word(b):
    return "true" if b else "false"
def held(s,kind):
    return [wallet(s,p)[kind] for p in range(1,len(s["score"]))]
`

// specscore:verifies feature/local-match#ac:bank
func TestBankModel(t *testing.T) {
	compareFixture(t, "bank", classicFixture+`
def run():
    out = []
    for left in range(8):
        for a in range(4):
            for b in range(4):
                for c in range(4):
                    claims = [a,b,c]
                    s = {"p":1,"classic":True,"die":5,"iron":False,"terrain":[[0,5]],"tiles":[[0,1,2]],"mode":"expansion","opening":0,
                         "sites":[[1,1,[]],[2,1,[]],[3,1,[]]],"bank":[[],[0]*6,[0]*6,[0]*6],"goods":[[],[0]*3,[0]*3,[0]*3]}
                    s["bank"][3][0] = 19-left
                    # A stand-in for Farm turns one card for each home into the claims.
                    def claim(s,i):
                        for j,n in enumerate(claims):
                            s["bank"][j+1][0] += n-1
                    produce(s,[{"produce":claim}])
                    got = [s["bank"][1][0],s["bank"][2][0],s["bank"][3][0]-19+left]
                    out.append("%s %s" % (got,"true" if s["shortage"] else "false"))
    for kind in range(9):
        for counts in ([0,0,0],[7,0,0],[12,0,0],[4,5,3],[0,1,11]):
            hands = [[n if i == kind else 0 for i in range(9)] for n in counts]
            out.append(str(bank_supply({"bank":[[]]+[h[:6] for h in hands],"goods":[[]]+[h[6:] for h in hands]})[kind]))
    for left in range(13):
        s = {"bank":[[],[0]*6,[0]*6],"goods":[[],[0]*3,[12-left,0,0]]}
        out.append(str(bank_shows(s)[6]))
    for new in (False,True):
        for chosen in (False,True):
            for left in range(5):
                for rank in (0,2):
                    for white in range(1,7):
                        s = {"p":1,"shortage":[],"bank":[[],[0]*6,[19-left,19-left,0,0,0,0]],"sites":[[1,0,[[1,rank]]],[2,0,[[2,3]]]]}
                        if new:
                            s["classic"] = True
                        if chosen:
                            s["bonusCards"] = True
                        if bonus_cards(s):
                            pay_bonus(s,1,white)
                        out.append("%d %d %s %s" % (s["bank"][1][0],s["bank"][1][1],word(0 in s["shortage"]),word(1 in s["shortage"])))
    return out
rows = run()
`, 512+45+13+240)
}

// Play the harvest card itself with every first choice, also from a short or
// empty bank.
// specscore:verifies feature/local-match#ac:bank
func TestHarvestModel(t *testing.T) {
	compareFixture(t, "harvest", classicFixture+`
def kinds_offered(s):
    # The card has ended when the ordinary menu is back.
    if s["progressPhase"] != "development-harvest":
        if s["progressPhase"] or s["menu"][0] != ["wait"]:
            fail("the harvest card did not end",s["progressPhase"])
        return []
    return [m[1] for m in s["menu"]]
def harvest_card(s,left):
    d = s["development"]
    d["hands"][1],d["used"],d["new"],d["effect"],d["left"] = ["harvest"],False,[],"",0
    s["cards"][1],s["progressPhase"] = 1,""
    hold(s,1,[0]*9)
    hold(s,2,[19-n if i != 3 else 0 for i,n in enumerate(left)]+[0]*3)
    s["menu"] = menu(s,yes,None,[])
    play(s,"step",s["menu"].index(["development-play","harvest"]),yes,None,None)
def run():
    out = []
    s = classic_game("standard",2,{"development":list(range(25))})
    play(s,"roll",[1,1],yes,None,None)
    for wood in range(3):
        for stone in range(3):
            for others in range(3):
                left = [wood,stone,others,0,others,others]
                harvest_card(s,left)
                first = kinds_offered(s)
                out.append(str(first))
                for i,kind in enumerate(first):
                    harvest_card(s,left)
                    play(s,"step",i,yes,None,None)
                    out.append("%d %s" % (kind,kinds_offered(s)))
                    if s["bank"][1] != [int(k == kind) for k in range(6)]:
                        fail("wrong harvest",kind,s["bank"][1])
    return out
rows = run()
`, 117)
}

// specscore:verifies feature/local-match#ac:pieces
func TestPiecesModel(t *testing.T) {
	compareFixture(t, "pieces", classicFixture+`
def offered(s,kind,v=None):
    return len([m for m in candidates(s,yes,None) if m[0] == kind and (v == None or m[1] == v)]) > 0
def run():
    out = []
    s = classic_game()
    spots = []
    for v in range(54):
        if not any([[min(a,v),max(a,v)] in s["edges"] for a in spots]):
            spots.append(v)
    free = spots.pop()
    s["roads"] = [[a,b,1] for a,b in s["edges"] if free in (a,b)]
    for settlements in range(6):
        for cities in range(5):
            for lost in range(5-cities):
                s["sites"] = [[0,0,[]] for _ in range(54)]
                order = [1]*settlements+[2+i%2 for i in range(cities)]+[1]*lost
                for i,base in enumerate(order):
                    s["sites"][spots[i]] = [1,base,[]]
                # The rival has a city on its side as well. It is none of ours.
                s["sites"][spots[-1]] = [2,1,[]]
                s["lostCities"] = [spots[i] for i in range(settlements+cities,len(order))]+[spots[-1]]
                left = pieces_left(s,1)
                upgrade = can_upgrade(left[1],lost > 0,False)
                stand = lost > 0 and can_upgrade(left[1],True,True)
                if settlements and offered(s,"city",spots[0]) != upgrade:
                    fail("wrong upgrade menu",order)
                if lost and not all([offered(s,"city",v) for v in s["lostCities"][:-1]]):
                    fail("lost city cannot stand up",order)
                out.append(" ".join([str(n) for n in [settlements,cities,lost]+left]+[word(offered(s,"settle",free)),word(upgrade),word(stand)]))
    return out
rows = run()
`, 90)
}

// specscore:verifies feature/local-match#ac:bank
// specscore:verifies feature/local-match#ac:pieces
func TestClassicEconomy(t *testing.T) {
	const script = `
def plain_city():
    return dict(selected_city(),produce=noop)
def shortage():
    for seats in (2,3,4):
        for mode in ("standard","expansion"):
            s = classic_game(mode,seats)
            number = 8
            s["terrain"] = [[k,0] for k,_ in s["terrain"]]
            s["terrain"][0],s["terrain"][1] = [0,number],[4,number]
            s["robber"],s["die"] = -1,number
            for left,want in [(2,[1,1]),(1,[0,0]),(0,[0,0])]:
                clear(s)
                a,b = s["tiles"][0][0],s["tiles"][0][3]
                s["sites"][a],s["sites"][b] = [1,1,[]],[2,1,[]]
                c = [v for v in s["tiles"][1] if v not in s["tiles"][0]][0]
                s["sites"][c] = [2,1,[]]
                s["bank"][seats][0] = 19-left
                before = held(s,0)
                produce(s,[],plain_city())
                got = [n-before[i] for i,n in enumerate(held(s,0))]
                equal(got,want+[0]*(seats-2),"wood left %d" % left)
                # Another kind is paid all the same.
                equal(held(s,4)[1],1)
            # One player alone takes the rest, here one card of two.
            clear(s)
            s["sites"][s["tiles"][0][0]],s["sites"][s["tiles"][0][2]] = [1,1,[]],[1,1,[]]
            s["bank"][2][0] = 18
            produce(s,[],plain_city())
            equal(held(s,0)[:2],[1,18])

def commodities():
    # A city pays a resource and a commodity. Each has its own supply.
    s = classic_game()
    number = 8
    s["terrain"] = [[0,number if i == 0 else 0] for i in range(19)]
    s["robber"],s["die"] = -1,number
    clear(s)
    s["sites"][s["tiles"][0][0]],s["sites"][s["tiles"][0][2]] = [1,2,[]],[2,2,[]]
    s["goods"][3][0] = 11
    pay = dict(selected_city())
    def one_each(s,i):
        for v in s["tiles"][i]:
            owner,base,_ = s["sites"][v]
            if base == 2:
                s["goods"][owner][0] += 1
    pay["produce"] = one_each
    produce(s,[],pay)
    equal([held(s,0),held(s,6)],[[1,1,0],[0,0,11]])
    s["goods"][3][0] = 10
    produce(s,[],pay)
    equal([held(s,0),held(s,6)],[[2,2,0],[1,1,10]])

def buildings_only():
    # The roller gets nothing extra, also with a white six and knights.
    for mode in ("standard","expansion"):
        for white in range(1,7):
            for red in range(1,7):
                if white+red == 7:
                    continue
                s = classic_game(mode)
                empty(s)
                bare = [v for v,site in enumerate(s["sites"]) if not site[1]][0]
                s["sites"][bare] = [1,0,[[1,3]]]
                s["terrain"] = [[k,0] for k,_ in s["terrain"]]
                go(s,"roll",[white,red]+([6] if mode == "expansion" else []))
                equal([wallet(s,p)[:6] for p in (1,2,3)],[[0]*6]*3)

def chosen_bonus():
    for bonus in (False,True):
        s = classic_game("standard",2)
        if bonus:
            s["bonusCards"] = True
        empty(s)
        s["terrain"] = [[k,0] for k,_ in s["terrain"]]
        go(s,"roll",[2,1])
        equal([wallet(s,p)[:2] for p in (1,2)],[[2,1] if bonus else [0,0],[0,0]])
        equal(s["shortage"],[])
        # A bonus that the bank cannot pay in full is a shortage as well.
        hold(s,2,[18,18,0,0,0,0,0,0,0])
        hold(s,1,[0]*9)
        s["die"] = 3
        after_roll(s,1,[],None)
        equal([wallet(s,1)[:2],s["shortage"]],[[1,1],[0]] if bonus else [[0,0],[]])
        go(s,"step",0)
        equal(s["shortage"],[0] if bonus else [])
        hold(s,2,[0]*9)
        go(s,"roll",[2,1])
        equal(s["shortage"],[])

def trade_shortage():
    s = classic_game()
    go(s,"roll",[1,1,6])
    empty(s)
    hold(s,1,[8,0,0,0,0,0,0,0,0])
    hold(s,2,[0,18,0,0,0,0,12,0,0])
    s["menu"] = menu(s,yes,None,[],selected_city())
    rev = s["market"]["rev"]
    def lot(kind,n):
        return [n if i == kind else 0 for i in range(9)]
    go(s,"market",["bank",rev,lot(0,4),lot(1,1)])
    equal(held(s,1),[1,18,0])
    # No stone and no paper is left. The page learns no number above three.
    equal(s["market"]["supply"],[3,0,3,3,3,3,0,3,3])
    equal(bank_supply(s)[0],15)

def invention():
    # The card offers only what the bank still has, one card at a time.
    s = classic_game("standard",2,{"development":list(range(25))})
    clear(s)
    hold(s,2,[19,18,0,0,0,0,0,0,0])
    s["development"]["effect"] = "harvest"
    equal(development_effect_menu(s,yes,None,[]),[["development-resource",k] for k in (2,1,4,5)])
    s["bank"][1][1] += 1
    equal(development_effect_menu(s,yes,None,[]),[["development-resource",k] for k in (2,4,5)])
    s["development"]["effect"] = "levy"
    equal(len(development_effect_menu(s,yes,None,[])),5)

def timber():
    s = {"p":1,"classic":True,"before":True,"cards":[0,1,0],"bank":[[],[1,0,0,0,0,0],[17,0,0,0,0,0]],"menu":[["wait"],["timber"]]}
    decide_before(s,1)
    equal(s["bank"][1][0],2)

def pieces_return():
    s = classic_game("expansion",2)
    clear(s)
    spots = [v for v in range(54) if v%4 == 0][:5]
    for v in spots:
        s["sites"][v] = [1,1,[]]
    s["sites"][53] = [2,1,[]]
    s["die"] = 5
    hold(s,1,[9,9,9,0,9,9,0,0,0])
    s["menu"] = menu(s,yes,None,[],selected_city())
    equal(pieces_left(s,1),[0,4])
    go(s,"step",s["menu"].index(["city",spots[0]]))
    equal([pieces_left(s,1),bank_supply(s)[:6]],[[1,3],[10,13,10,19,12,10]])
    # A city on its side is the only home that can be upgraded. It leaves the list.
    s["lostCities"] = [spots[1],spots[2]]
    s["menu"] = menu(s,yes,None,[],selected_city())
    equal([m for m in s["menu"] if m[0] == "city"],[["city",spots[1]],["city",spots[2]]])
    equal(s["score"][1],6)
    go(s,"step",s["menu"].index(["city",spots[2]]))
    equal([s["lostCities"],s["score"][1]],[[spots[1]],7])
    # The rival is free to build, and a home that is gone leaves the list too.
    s["sites"][spots[1]] = [0,0,[]]
    refresh_scores(s,selected_city(),None)
    equal(s["lostCities"],[])

def elimination():
    # The hand of a player without a home is back in the bank, but only in a classic game.
    for new in (True,False):
        s = classic_game("standard",3)
        if not new:
            s.pop("classic")
        empty(s)
        hold(s,3,[5,4,3,0,2,1,0,0,0])
        s["sites"] = [[0,0,[]] if site[0] == 3 else site for site in s["sites"]]
        refresh_scores(s,None,None)
        equal(s["bank"][3],[0]*6 if new else [5,4,3,0,2,1])
        if new:
            equal(bank_supply(s)[:3],[19,19,19])

def old_games():
    # Without the classic marker nothing is limited, and nothing new is in the state.
    s = placed("standard",False,False,"second")
    for v in range(0,54,4):
        s["sites"][v] = [1,1,[]]
    ends = [m for m in candidates(s,yes,None) if m[0] == "city"]
    if len(ends) < 10 or "supply" in s["market"] or "proposed" in s["market"] or "lostCities" in s or "shortage" in s:
        fail("recorded games changed")
    hold(s,1,[19,19,19,0,19,19,0,0,0])
    s["die"] = 0
    before = held(s,0)
    play(s,"roll",[1,1],yes,None,None)
    if held(s,0)[0] < before[0]+2:
        fail("recorded income changed")

def whole_game():
    # Every card is in a hand or in the bank after every step of real turns.
    for mode in ("standard","expansion"):
        s = classic_game(mode,4)
        for turn in range(30):
            number = [(1,1),(2,3),(4,4),(5,5),(3,1),(6,3)][turn%6]
            if s["before"]:
                go(s,"step",0)
            go(s,"roll",list(number)+([6] if mode == "expansion" else []))
            for _ in range(20):
                if not s["die"]:
                    break
                if any([n < 0 for n in bank_supply(s)]):
                    fail("the bank is overdrawn")
                moves = [i for i,m in enumerate(s["menu"]) if m[0] != "improve"]
                go(s,"step",moves[-1 if turn%3 else 0])
            if s["die"]:
                go(s,"step",0)
            if s["won"]:
                break

shortage()
commodities()
buildings_only()
chosen_bonus()
trade_shortage()
invention()
timber()
pieces_return()
elimination()
old_games()
whole_game()
`
	if err := classicGame(t, script); err != nil {
		t.Fatal(err)
	}
}

func TestEmptyBankRefusesTrade(t *testing.T) {
	err := classicGame(t, `
s = classic_game()
go(s,"roll",[1,1,6])
empty(s)
hold(s,1,[8,0,0,0,0,0,0,0,0])
hold(s,2,[0,18,0,0,0,0,0,0,0])
go(s,"market",["bank",s["market"]["rev"],[8,0,0,0,0,0,0,0,0],[0,2,0,0,0,0,0,0,0]])
`)
	wantError(t, err, "the bank has too few cards")
}

func classicGame(t *testing.T, script string) error {
	t.Helper()
	return runScript(t, classicFixture, script)
}

func wantError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("got %v, want %q", err, want)
	}
}
