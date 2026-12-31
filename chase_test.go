package standard

import "testing"

// specscore:verifies feature/local-match#ac:chase
func TestChaseTheRobber(t *testing.T) {
	compareFixture(t, "chase", progressTurnFixture+`
def flags():
    return [False,True]
def compare():
    return ["true" if can_chase(home,beside,rested,ready) else "false"
            for home in flags() for beside in flags() for rested in flags() for ready in flags()]
def chaser():
    city = selected_city()
    ordinary = city["progress"]
    def progress(s,op,arg):
        if op == "seven" and s.get("robberOnline"):
            s["progressPhase"],s["menu"] = "robber-seven",[["progress-robber",0]]
            return
        return ordinary(s,op,arg)
    city["progress"] = progress
    return city
def rolled(combat="off"):
    # The robber stands on tile 9. Knight 1 is at one of its corners, knight
    # 2 in a city at another, knight 3 at a third corner and not ready.
    s = open_decks()
    finish_opening(s)
    advance(s)
    s["combat"] = combat
    near = sorted(s["tiles"][9])
    s["sites"] = [[0,0,[]] for _ in s["sites"]]
    s["sites"][near[0]],s["sites"][near[1]],s["sites"][near[2]] = [1,0,[[1,2]]],[1,2,[[2,1]]],[1,0,[[3,1]]]
    s["sites"][near[3]] = [2,0,[[4,1]]]
    far = [v for v in range(len(s["sites"])) if v not in near]
    s["sites"][far[0]],s["sites"][far[1]] = [1,0,[[5,1]]],[2,1,[]]
    s["roads"],s["robber"],s["robberOnline"] = [],9,True
    s["progress"]["active"] = {"1":True,"2":True,"4":True,"5":True}
    run(s,"roll",[3,3,6])
    return s,near
def run(s,op,arg):
    play(s,op,arg,yes,lambda s,ask: [],resolve,[],chaser())
def chases(s):
    return [m for m in s["menu"] if m[0] == "chase"]
def expect(name,got,want):
    if got != want:
        fail(name,got,want)
def check():
    for combat in ["off","on"]:
        s,near = rolled(combat)
        m = ["chase",near[0],1]
        expect("one knight",chases(s),[m])
        bank,turn = s["bank"][1][:],s["turn"]
        run(s,"step",s["menu"].index(m))
        expect("robber turn",[s["progressPhase"],s["p"],s["robber"],s["die"],s["turn"]],["robber-seven",1,9,6,turn])
        expect("spent",[s["sites"][near[0]],s["progress"]["active"].get("1"),s["bank"][1]],[[1,0,[[1,2]]],None,bank])
        # The manoeuvre of the turn is gone with Conquestor only.
        expect("maneuver",s["maneuvered"],combat == "on")
    # Readied this turn is too late, until the next own roll.
    s,near = rolled()
    s["progress"]["active"]["3"] = True
    expect("too late",len(chases(dict(s,menu=menu(s,yes,None,[],chaser())))),1)
    s["mobile"]["3"] = True
    both = [["chase",near[0],1],["chase",near[2],3]]
    expect("two knights",chases(dict(s,menu=menu(s,yes,None,[],chaser()))),both)
    for change in [{"robberOnline":False},{"robber":-1},{"mobile":{}}]:
        expect("no robber",chases(dict(menu=menu(dict(s,**change),yes,None,[],chaser()))),[])
    moved = chases(dict(menu=menu(dict(s,robber=0),yes,None,[],chaser())))
    expect("another tile",moved,[["chase",0,5]])
    # Recruiting or a manoeuvre closes it with Conquestor only.
    for lock in ["recruited","maneuvered"]:
        for combat,want in [("on",[]),("off",both)]:
            if combat == "off" and lock == "maneuvered":
                continue
            expect(lock,chases({"menu":menu(dict(s,**{lock:True,"combat":combat}),yes,lambda s,ask: [],[],chaser())}),want)
rows = compare()
check()
`, 16)
}
