# specscore:implements feature/local-match#req:turn
COST = {
    "wait":[0,0], "trade":[2,0], "road":[1,0], "settle":[2,1], "city":[1,3],
    "metropolis":[2,4], "recruit":[1,1], "promote":[0,2], "move":[0,0],
    "attack":[0,0], "remove":[0,0], "capture":[0,0], "defeat":[0,0],
}

def propose(mode, combat, kind, clear, funded):
    if kind == "metropolis" and mode != "expansion":
        return "disabled"
    if kind in ("recruit","promote") and mode != "expansion" and combat != "on":
        return "disabled"
    if kind in ("move","attack","remove","capture","defeat") and combat != "on":
        return "disabled"
    return "blocked" if clear != "clear" else ("short" if funded != "funded" else "allowed")

def harvest(ranks, die):
    return [1 + int(die <= 3), 1 + int(die > 3) + (ranks if die == 6 else 0)]

def winner(turn, own, other):
    if own >= 7 or other == 0:
        return 1
    if turn < 48:
        return 0
    return 3 if own == other else (1 if own > other else 2)

def start(mode, combat):
    if mode not in ("standard","expansion") or combat not in ("off","on"):
        fail("bad profile")
    # specscore:implements feature/local-match#req:intersections
    # Clockwise from north. Key by (y,x) to number shared corners by row.
    cells = [(q,r) for r in range(-2,3) for q in range(-2,3) if magnitude(q+r) <= 2]
    offsets = [(0,-2),(1,-1),(1,1),(0,2),(-1,1),(-1,-1)]
    corners = [[(3*r+dy,2*q+r+dx) for dx,dy in offsets] for q,r in cells]
    points = sorted({point: True for tile in corners for point in tile})
    ids = {point: i for i,point in enumerate(points)}
    coords = [[x,y] for y,x in points]
    tiles = [[ids[point] for point in tile] for tile in corners]
    sides = {}
    for tile in tiles:
        for i,a in enumerate(tile):
            b = tile[(i+1)%6]
            sides[(min(a,b),max(a,b))] = True
    edges = [list(pair) for pair in sorted(sides)]
    sites = [[0,0,[]] for _ in coords]
    sites[22], sites[31] = [1,1,[]], [2,1,[]]
    return {"mode":mode, "combat":combat, "coords":coords, "tiles":tiles, "edges":edges, "sites":sites,
            "roads":[[17,22,1],[31,36,2]], "stock":[0,11,11], "lost":[0,0,0],
            "p":1, "turn":1, "score":[0,1,1], "bank":[[],[1,1],[1,1]],
            "won":0, "die":0, "cost":COST, "menu":[]}

def candidates(s, ask, campaign):
    p, sites = s["p"], s["sites"]
    out = [["wait"],["trade"]]
    ends = {}
    taken = {}
    for a,b,owner in s["roads"]:
        taken[(a,b)] = True
        if p == owner:
            ends[a], ends[b] = True, True
    for i,(owner,base,army) in enumerate(sites):
        if owner == 3-p or (not owner and i not in ends):
            continue
        if not base and i in ends:
            out.append(["settle",i])
        if base == 1 and ask("develop","settlement","city","own"):
            out.append(["city",i])
        if base == 2 and ask("develop","city","metropolis","own"):
            out.append(["metropolis",i])
        if (base or i in ends) and (not army or s["combat"] == "on") and ask("develop","vacant","1","own"):
            out.append(["recruit",i])
        for kid,rank in army:
            if rank < 3 and ask("develop",str(rank),str(rank+1),"own"):
                out.append(["promote",i,kid])
    if s["stock"][p]:
        for a,b in s["edges"]:
            if (a,b) in taken:
                continue
            for i in [a,b]:
                if sites[i][0] == p or (not sites[i][0] and i in ends):
                    out.append(["road",a,b])
                    break
    if s["combat"] == "on":
        out.extend(campaign(s,ask))
    return out

def menu(s, ask, campaign):
    wood,ore = s["bank"][s["p"]]
    moves = []
    for m in candidates(s,ask,campaign):
        w,o = COST[m[0]]
        funded = "funded" if w <= wood and o <= ore else "short"
        if propose(s["mode"],s["combat"],m[0],"clear",funded) == "allowed":
            moves.append(m)
    return moves

def apply_move(s, m, resolve):
    k, p, sites = m[0], s["p"], s["sites"]
    w,o = COST[k]
    bank = s["bank"][p]
    bank[0] -= w
    bank[1] -= o
    if k == "trade":
        bank[1] += 1
    elif k == "road":
        s["stock"][p] -= 1
        s["roads"].append([m[1],m[2],p])
    elif k in ("settle","city","metropolis"):
        sites[m[1]][0] = p
        sites[m[1]][1] += 1
    elif k == "recruit":
        sites[m[1]][0] = p
        sites[m[1]][2].append([s["turn"],1])
    elif k == "promote":
        for unit in sites[m[1]][2]:
            if unit[0] == m[2]:
                unit[1] += 1
    elif k != "wait":
        resolve(s,m)
    s["score"] = [0,0,0]
    for owner,base,_ in sites:
        s["score"][owner] += base
    result = winner(s["turn"],s["score"][p],s["score"][3-p])
    s["won"] = [0,p,3-p,3][result]
    s["menu"] = []
    s["die"] = 0
    if not result:
        s["p"] = 3-p
        s["turn"] += 1

# Backend contract: pass only a private mutable copy, commit only on success.
def play(s, op, arg, ask, campaign, resolve):
    if op == "start" and s == None:
        return start(arg[0],arg[1])
    if s["won"] or type(arg) != "int":
        fail("invalid command")
    if op == "roll" and not s["die"] and 1 <= arg and arg <= 6:
        p = s["p"]
        s["die"] = arg
        ranks = 0
        for owner,_,army in s["sites"]:
            if owner == p:
                for _,rank in army:
                    ranks += rank
        for i,n in enumerate(harvest(ranks,arg)):
            s["bank"][p][i] += n
        s["menu"] = menu(s,ask,campaign)
    elif op == "step" and s["die"]:
        moves = menu(s,ask,campaign)
        if moves != s["menu"] or arg < 0 or arg >= len(moves):
            fail("stale or invalid choice")
        apply_move(s,moves[arg],resolve)
    else:
        fail("wrong phase")
    return s

def magnitude(n):
    return max(n,-n)
