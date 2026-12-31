package standard

import "testing"

// specscore:verifies feature/local-match#ac:knight-moves
func TestKnightMoves(t *testing.T) {
	compareFixture(t, "knight-moves", `
NETS = [[[0,1],[1,2],[2,3],[1,4]],[[0,1],[1,2],[2,3],[0,3],[3,4]],[[0,1],[2,3],[3,4]],[]]
def island(roads,stands):
    sites = [[1,0,[[1,1]]]]
    for v,stand in enumerate(stands):
        own = [1,1,[]] if v%2 else [1,0,[[v+2,1]]]
        rival = [2,2,[]] if v%2 else [2,0,[[v+2,1]]]
        sites.append([[0,0,[]],own,rival][stand])
    # Rival roads never help.
    return {"combat":"off","p":1,"sites":sites,"roads":[[a,b,1] for a,b in roads]+[[0,2,2],[0,4,2]],
            "mobile":{"1":True},"progress":{"active":{"1":True}},"cost":{"move":[0]},"bank":[[],[0]]}
def text(value):
    return "true" if value else "false"
def step(active,eligible,linked,empty):
    s = island([[0,1]] if linked else [],[0 if empty else 2,0,0,0])
    s["mobile"],s["progress"]["active"] = {"1":True} if eligible else {},{"1":True} if active else {}
    return ["move",0,1,1] in knight_routes(s)
def history(moments):
    s = island([[0,1]],[0,0,0,0])
    s["mobile"],s["progress"]["active"] = {},{}
    out = []
    for moment in moments+["end"]:
        moves = knight_routes(s)
        out.append(text(moves != []))
        if moment == "roll":
            rest_knights(s)
        elif moment == "grain":
            s["progress"]["active"]["1"] = True
        elif moment == "act" and moves:
            apply_ordinary(s,moves[0],None,[])
    return "["+", ".join(out)+"]"
def compare():
    out = []
    for net in NETS:
        for stands in [[a,b,c,d] for a in range(3) for b in range(3) for c in range(3) for d in range(3)]:
            s = island(net,stands)
            walks = knight_walks(s)
            free,rivals = (sorted(walks[0][2]),sorted(walks[0][3])) if walks else ([],[])
            if sorted([m[2] for m in knight_routes(s)]) != free:
                fail("a move differs from the walk",net,stands)
            out.append(str(free)+" "+str(rivals))
    flags = [False,True]
    out.extend([text(step(a,b,c,d)) for a in flags for b in flags for c in flags for d in flags])
    moments = ["roll","grain","act"]
    out.extend([history([a,b,c,d]) for a in moments for b in moments for c in moments for d in moments])
    return out
rows = compare()
`, 4*81+16+81)
}
