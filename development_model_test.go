package standard

import "testing"

// specscore:verifies feature/local-match#ac:development
// Lean and the pack agree on the deck, on what a hand may do, on Largest Army
// and on the effects that move cards. Free roads and the robber have their own
// models. The cards are played through the ordinary commands.
func TestDevelopmentModel(t *testing.T) {
	classicRows(t, "development", `
def show(rows):
    return "[" + ", ".join(["[" + ", ".join(row) + "]" for row in rows]) + "]"
def offers():
    out = []
    hands = [[],["patrol"],["charter"],["levy","levy"],["patrol","charter","harvest","patrol"],["roadworks","levy","harvest"]]
    for before in [False,True]:
        for used in [False,True]:
            for pile in [0,1,25]:
                for bank in [[0,1,0,0,1,1],[5,0,5,0,5,5],[5,5,5,0,0,5],[5,5,5,0,5,0]]:
                    for hand in hands:
                        for fresh in [0,1,2]:
                            s = {"p":1,"bank":[[],bank],"development":{"pile":["patrol"]*pile,"hands":[[],hand[:]],"new":hand[:fresh],"used":used}}
                            out.append(show(development_choices(s,before)))
    return out
def living(alive):
    return [0]+[i+2 if (alive >> i)%2 else 0 for i in range(3)]
def armies():
    out = []
    for mask in range(64):
        for alive in range(1,8):
            for incumbent in range(4):
                army = [0]+[[0,2,3,4][(mask >> (2*i))%4] for i in range(3)]
                s = {"score":living(alive),"development":{"army":army,"leader":incumbent}}
                development_army(s)
                out.append("%d %s" % (s["development"]["leader"],s["score"]))
    return out
def finals():
    out = []
    for mask in range(27):
        for alive in range(1,8):
            hidden = [[]]+[["charter"]*(mask//[1,3,9][i]%3)+["patrol"] for i in range(3)]
            out.append(str(concealed_totals({"score":living(alive),"development":{"hands":hidden}})))
    return out
def play_card(card,kinds,out=False):
    s = classic_start("standard",3,["intro",1,-1],iron=True)
    iron = packs(False,True)
    def turn(s,op,arg):
        play(s,op,arg,yes,None,None,iron,selected_city())
    turn(s,"roll",[1,1])
    s["bank"] = [[],[1,2,0,1,1,0],[2,0,1,2,3,1],[1,1,0,1,2,2]]
    if out:
        s["sites"] = [site if site[0] != 3 else [0,0,[]] for site in s["sites"]]
        s["score"][3] = 0
    d = s["development"]
    d["pile"].remove(card)
    d["hands"][1],s["cards"][1] = [card],1
    s["menu"] = menu(s,yes,None,iron)
    turn(s,"step",s["menu"].index(["development-play",card]))
    for kind in kinds:
        turn(s,"step",s["menu"].index(["development-resource",kind]))
    if s["progressPhase"] or d["played"] != [[1,card]] or d["hands"][1] or not d["used"]:
        fail("the card did not finish",card)
    if out and s["bank"][3] != [1,1,0,1,2,2]:
        fail("took cards from a seat that is out")
    return s["bank"][1:3] if out else s["bank"][1:]
def effects():
    out = []
    for a in range(6):
        out.append(str(play_card("levy",[a])))
        out.append(str(play_card("levy",[a],True)))
        for b in range(6):
            out.append(str(play_card("harvest",[a,b])[0]))
    return out
rows = ["[" + ", ".join(DEVELOPMENT_PILE) + "]"] + offers() + armies() + finals() + effects()
`, 1+2*2*3*4*6*3+64*7*4+27*7+6*8)
}
