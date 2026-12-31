# specscore:implements feature/local-match#req:turn
COST = {
    "wait":[0,0], "trade":[0,0], "road":[1,0], "settle":[2,1], "city":[1,3],
    "metropolis":[2,4], "recruit":[1,1], "promote":[0,2], "move":[0,0],
    "attack":[0,0], "remove":[0,0], "capture":[0,0], "defeat":[0,0],
}

def propose(mode, combat, farm, kind, clear, funded):
    if (kind == "farm" and farm != "on") or (kind != "farm" and kind not in COST):
        return "disabled"
    if kind == "metropolis" and mode != "expansion":
        return "disabled"
    if kind in ("recruit","promote") and mode != "expansion" and combat != "on":
        return "disabled"
    if kind in ("move","attack","remove","capture","defeat") and combat != "on":
        return "disabled"
    return "blocked" if clear != "clear" else ("short" if funded != "funded" else "allowed")

def harvest(ranks, die):
    return [1 + int(die <= 3), 1 + int(die > 3) + (ranks if die == 6 else 0)]

# specscore:implements feature/local-match#req:roster
# specscore:implements feature/local-match#req:victory
def winner(turn, scores, goal):
    seats = len(scores)-1
    living = [p for p in range(1,seats+1) if scores[p] > 0]
    high = max(scores)
    if len(living) > 1 and high < goal and turn < 24*seats:
        return 0
    leaders = [p for p in living if scores[p] == high]
    return leaders[0] if len(leaders) == 1 else seats+1

# specscore:implements feature/local-match#req:victory
def race_winner(scores, goal):
    # Evaluate immediate victory only. A shared lead leaves play open.
    if not any(scores):
        fail("no surviving seat")
    result = winner(0,scores,goal)
    return 0 if result == len(scores) else result

# In a classic game only the player on turn can win. The last seat alive wins
# in every turn. There is no draw and no turn limit.
def turn_winner(scores, goal, seat):
    living = [p for p in range(1,len(scores)) if scores[p] > 0]
    if not living:
        fail("no surviving seat")
    if len(living) == 1:
        return living[0]
    return seat if scores[seat] >= goal else 0

def next_seat(scores, p):
    seats = len(scores)-1
    for i in range(seats):
        other = (p+i)%seats+1
        if scores[other]:
            return other
    fail("no surviving seats")

def eliminated(before, after):
    return [p for p in range(1,len(before)) if before[p] > 0 and after[p] == 0]

def eliminate(s, seat):
    for i,(owner,_,_) in enumerate(s["sites"]):
        if owner == seat:
            s["sites"][i] = [0,0,[]]
    if s.get("farm",False):
        for i,owner in enumerate(s["farms"]):
            if owner == seat:
                s["farms"][i] = 0
    roads = [r for r in s["roads"] if r[2] != seat]
    s["lost"][seat] += len(s["roads"])-len(roads)
    s["roads"] = roads
    if classic(s):
        # The cards of a player who left go back to the bank.
        hold(s,seat,[0]*CARDS)

# specscore:implements feature/local-match#req:longest-route
ROUTE_MINIMUM = 5
ROUTE_POINTS = 2

def route_edge(sites,a,b,p):
    # Site ownership represents either a home or a knight of any readiness.
    return (a,b,sites[a][0] not in (0,p),sites[b][0] not in (0,p))

def route_networks(s):
    if "route" not in s:
        return None
    networks = [[] for _ in s["score"]]
    sites = s["sites"]
    for a,b,p in s["roads"]:
        networks[p].append(route_edge(sites,a,b,p))
    return networks

def route_length(roads,sites,seat):
    return longest_trail([route_edge(sites,a,b,seat) for a,b,p in roads if p == seat])

def longest_trail(network):
    if not network:
        return 0
    outgoing, frontier = {},{}
    for i,(a,b,block_a,block_b) in enumerate(network):
        road = 1 << i
        if not block_a:
            outgoing.setdefault(a,[]).append((b,road))
        if not block_b:
            outgoing.setdefault(b,[]).append((a,road))
        # Either end can start or terminate a trail even when occupied.
        frontier[(a,road)], frontier[(b,road)] = True,True
    # A vertex can occur again, but its used edges cannot. Paths with the
    # same endpoint and used edges have exactly the same continuations.
    for length in range(1,len(network)):
        following = {}
        for endpoint,used in frontier:
            for other,road in outgoing.get(endpoint,()):
                if not (used & road):
                    following[(other,used | road)] = True
        if not following:
            return length
        frontier = following
    return len(network)

def route_holder(lengths,incumbent):
    high = max(lengths)
    if high < ROUTE_MINIMUM:
        return 0
    if lengths[incumbent] == high:
        return incumbent
    leaders = [p for p,length in enumerate(lengths) if length == high]
    return leaders[0] if len(leaders) == 1 else 0

def refresh_routes(s,previous):
    current = route_networks(s)
    if current == None or current == previous:
        return
    route = s["route"]
    for p in range(1,len(current)):
        if previous == None or current[p] != previous[p]:
            route["lengths"][p] = longest_trail(current[p])
    route["holder"] = route_holder(route["lengths"],route["holder"])

def start(mode, combat, seats=2):
    if type(seats) != "int" or seats < 2 or seats > 4:
        fail("bad seat count")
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
    for i,v in enumerate([22,31,14,39][:seats]):
        sites[v] = [i+1,1,[]]
    roads = [[17,22,1],[31,36,2],[9,14,3],[39,44,4]][:seats]
    return {"mode":mode, "combat":combat, "goal":13 if mode == "expansion" else 10, "coords":coords, "tiles":tiles, "edges":edges, "sites":sites,
            "roads":roads, "stock":[0]+[11]*seats, "lost":[0]*(seats+1),
            "p":1, "turn":1, "score":[0]+[1]*seats, "bank":[[]]+[[1,1] for _ in range(seats)],
            "won":0, "die":0, "cost":COST, "menu":[]}

# specscore:implements feature/local-match#req:spacing
def blocked_sites(s):
    blocked = {}
    sites = s["sites"]
    for edge in s["edges"]:
        a = edge[0]
        b = edge[1]
        if sites[a][1] or sites[b][1]:
            blocked[a], blocked[b] = True, True
    return blocked

# specscore:implements feature/local-match#req:dice
TOKENS = [8,5,10, 9,11,2,6, 8,4,0,11,3, 12,3,9,6, 4,10,5]

# specscore:implements feature/local-match#req:supplies
# Stable slots: wood, stone, brick, iron, grain, wool. Commodities follow.
RESOURCES = 6
CARDS = RESOURCES + 3
# The central desert has no resource slot and no production token.
FIELDS = [0,1,4, 1,2,2,0, 0,5,-1,0,2, 4,1,5,4, 5,5,4]

def placed_prices():
    prices = {k: price + [0,0,0,0] for k,price in COST.items()}
    prices["road"] = [1,0,1,0,0,0]
    prices["settle"] = [1,0,1,0,1,1]
    prices["city"] = [0,3,0,0,2,0]
    prices["recruit"] = [0,1,0,0,0,1]
    prices["promote"] = [0,1,0,0,0,1]
    return prices

# specscore:implements feature/local-match#req:starting-cards
# A start without a choice deals both, one of each resource and the cards of
# the second home. Games recorded before the choice existed replay that way.
STARTING_CARDS = ("second","each","none")

def starting_cards(option):
    # Earlier games had both kinds without a name. The classic rules name them.
    names = STARTING_CARDS+("both",) if type(option) == "dict" and "classic" in option else STARTING_CARDS
    if type(option) != "dict" or option.get("startingCards") not in names:
        fail("bad starting cards")
    return option["startingCards"]

# specscore:implements feature/local-match#req:classic
# New games name the classic rules in their options. Every rule that differs
# from an earlier release asks classic(s), so a start without it is unchanged.
START_OPTIONS = ("startingCards","classic","bonusCards","first","ironPort")

def start_options(option):
    starting_cards(option)
    if any([key not in START_OPTIONS for key in option]):
        fail("bad start options")
    if "classic" in option and option["classic"] != True:
        fail("bad classic rules")
    if "bonusCards" in option and (option["bonusCards"] != True or "classic" not in option):
        fail("bad bonus cards")
    if "first" in option and "classic" not in option:
        fail("bad first player")
    if "ironPort" in option and "classic" not in option:
        fail("bad iron port")
    return option

def classic(s):
    return s.get("classic",False)

# specscore:implements feature/local-match#req:bonus-cards
# Every earlier game pays them. A classic game does only if its host says so.
def bonus_cards(s):
    return not classic(s) or s.get("bonusCards",False)

def second_home_pays(s):
    return s.get("startingCards","both") in ("second","both")

def deal_starting_cards(s,choice):
    s["startingCards"] = choice
    # Farm and Iron World have already added their own first card.
    if choice not in ("each","both"):
        s["bank"] = [[]]+[[0]*RESOURCES for _ in s["score"][1:]]

# specscore:implements feature/local-match#req:placement
def base_terrain(placed=False):
    if placed:
        return [[FIELDS[i],pip] for i,pip in enumerate(TOKENS)]
    # Single-die terrain is confined to the fixed, non-placement fixtures.
    return [[i%2,1+min(i,18-i)%6] for i in range(19)]

# specscore:implements feature/local-match#req:island
TIPS = [0,2,7,11,16,18]

def island_choice(choice,iron):
    if type(choice) != "list" or len(choice) != 3:
        fail("bad start island")
    policy, ordinal, resource = choice
    if type(policy) != "string" or type(ordinal) != "int" or type(resource) != "int":
        fail("bad start island")
    if resource == -1:
        if policy == "random" and 0 <= ordinal and ordinal < 19:
            return ordinal,-1
        if policy == "corner" and 0 <= ordinal and ordinal < len(TIPS):
            return TIPS[ordinal],-1
        if policy == "center" and ordinal == 0:
            return 9,-1
    elif policy == "replace" and ordinal == 0 and not iron and resource in (0,1,2,4,5):
        return 9,resource
    fail("bad start island")

# A dealt island brings all nineteen tiles and its own nine ports.
DEALT_PORTS = [[16,21],[3,7],[1,4],[6,10],[20,26],[37,42],[49,53],[48,51],[38,43]]
DEALT_FIELDS = [-1]+[0]*4+[1]*3+[2]*3+[4]*4+[5]*4
DEALT_TOKENS = sorted(TOKENS)

def integers(values,count):
    return type(values) == "list" and len(values) == count and all([type(v) == "int" for v in values])

def is_dealt(choice):
    return type(choice) == "list" and len(choice) == 3 and type(choice[0]) == "string" and choice[0] == "dealt"

def dealt_island(s,choice):
    _, fields, kinds = choice
    if type(fields) != "list" or len(fields) != 19 or not all([integers(row,2) for row in fields]) or not integers(kinds,9):
        fail("bad start island")
    if (sorted([k for k,_ in fields]) != DEALT_FIELDS or sorted([n for _,n in fields]) != DEALT_TOKENS or
        any([(k == -1) != (n == 0) for k,n in fields]) or sorted(kinds) != [-1,-1,-1,-1,0,1,2,4,5]):
        fail("bad start island")
    for i,(_,n) in enumerate(fields):
        for j in range(i):
            m = fields[j][1]
            if (n == m or (n in (6,8) and m in (6,8))) and any([v in s["tiles"][i] for v in s["tiles"][j]]):
                fail("bad start island")
    lay_island(s,fields)
    return [site+[kinds[i]] for i,site in enumerate(DEALT_PORTS)]

def lay_island(s,fields):
    # Iron World turns the desert into its mountain, wherever it was dealt.
    s["terrain"] = [[3,7] if k == -1 and s["iron"] else [k,n] for k,n in fields]
    s["odds"] = [6-magnitude(7-pip) if pip else 0 for _,pip in s["terrain"]]

# specscore:implements feature/local-match#req:classic-island
# Both rings run counterclockwise from the right corner of the island.
OUTER_RING = [11,6,2,1,0,3,7,12,16,17,18,15]
INNER_RING = [10,5,4,8,13,14]
SPIRAL_TOKENS = [5,2,6,3,8,10, 9,12,11,4,8,10, 9,4,5,6,3,11]

# The shore runs clockwise. Each of its six pieces covers five edges and holds
# its ports at fixed edges, so moving a piece also moves its ports.
SHORE = [3,0,4,1,5, 2,6,10,15,20, 26,32,37,42,46, 50,53,49,52,48, 51,47,43,38,33, 27,21,16,11,7]
SHORE_PIECES = [[(0,-1),(3,5)],[(2,-1)],[(0,-1),(3,2)],[(2,0)],[(0,-1),(3,4)],[(2,1)]]

def shore_ports(pieces):
    ports = []
    for i,piece in enumerate(pieces):
        for edge,kind in SHORE_PIECES[piece]:
            at = 5*i+edge
            ports.append(sorted([SHORE[at],SHORE[(at+1)%30]])+[kind])
    return ports

# specscore:implements feature/local-match#req:iron-port
def iron_ports(ports,option):
    # The host draws which of the four general ports trades iron.
    if type(option) != "int" or option < 0 or option > 3:
        fail("bad iron port")
    general = [i for i,port in enumerate(ports) if port[2] == -1]
    return [port[:2]+[3] if i == general[option] else port for i,port in enumerate(ports)]

def spiral_labels(desert,corner):
    path = OUTER_RING[2*corner:]+OUTER_RING[:2*corner]+INNER_RING[corner:]+INNER_RING[:corner]+[9]
    labels = [0]*19
    for n,tile in enumerate([i for i in path if i != desert]):
        labels[tile] = SPIRAL_TOKENS[n]
    return labels

INTRO_FIELDS = {
    "standard": [[-1,0],[4,8],[5,11], [2,6],[5,3],[0,4],[1,9], [0,10],[4,5],[2,12],[0,11],[5,5], [4,2],[2,9],[1,4],[0,8], [1,6],[4,3],[5,10]],
    "expansion": [[2,6],[1,2],[2,5], [0,3],[1,9],[-1,0],[0,10], [0,8],[4,4],[2,11],[5,3],[4,8], [5,10],[4,5],[1,6],[5,4], [4,9],[5,12],[0,11]],
}
INTRO_SHORE = {"standard":[0,1,2,3,4,5], "expansion":[5,3,1,4,0,2]}
# First home and the far end of its road, then the second pair, for each seat.
INTRO_HOMES = [[39,43,9,13],[31,36,40,44],[19,14,17,22],[41,45,29,34]]

def is_classic_island(choice):
    return type(choice) == "list" and len(choice) > 0 and type(choice[0]) == "string" and choice[0] in ("shuffled","intro")

def shuffle_of(values,count):
    return integers(values,count) and sorted(values) == list(range(count))

def classic_island(s,choice):
    if not classic(s):
        fail("bad start island")
    if choice[0] == "intro":
        if len(choice) != 3 or not integers(choice[1:],2) or choice[1] not in (0,1) or choice[2] != -1:
            fail("bad start island")
        if choice[1] and s["mode"] != "standard":
            fail("introductory homes need Standard")
        lay_island(s,INTRO_FIELDS[s["mode"]])
        return shore_ports(INTRO_SHORE[s["mode"]])
    if (len(choice) != 4 or not shuffle_of(choice[1],19) or type(choice[2]) != "int" or
        choice[2] < 0 or choice[2] > 5 or not shuffle_of(choice[3],6)):
        fail("bad start island")
    kinds = [DEALT_FIELDS[piece] for piece in choice[1]]
    labels = spiral_labels(kinds.index(-1),choice[2])
    lay_island(s,[[k,labels[i]] for i,k in enumerate(kinds)])
    return shore_ports(choice[3])

def place_intro_homes(s):
    # The ordinary placement supplies the cards, the stock and the route.
    n = len(s["score"])-1
    for _ in range(4*n):
        i = 2 if s["opening"] > 2*n else 0
        home,end = INTRO_HOMES[s["p"]-1][i:i+2]
        place(s,["road"]+sorted([home,end]) if s["opening"]%2 == 0 else ["settle",home])

# specscore:implements feature/local-match#req:first-player
def first_seat(seat,seats):
    if type(seat) != "int" or seat < 1 or seat > seats:
        fail("bad first player")
    return seat

# First legal pair in index order, excluding the chosen tile. Lean finds
# these pairs by search. Both the blank and the unique seven may border
# any ordinary number, so moving either requires the same repairs.
TOKEN_REPAIRS = {3:(0,9),4:(0,9),10:(0,4),11:(0,9),16:(0,9)}

def arrange_island(s,target,resource):
    terrain = s["terrain"]
    if resource != -1:
        terrain[9] = [resource,5]
    terrain[9],terrain[target] = terrain[target],terrain[9]
    if target in TOKEN_REPAIRS:
        a,b = TOKEN_REPAIRS[target]
        terrain[a][1],terrain[b][1] = terrain[b][1],terrain[a][1]
    s["odds"] = [6-magnitude(7-pip) if pip else 0 for _,pip in terrain]

# specscore:implements feature/local-match#req:timing
CLOCK = {"pre":5, "turn":60, "bonus":10}

def safe_menu(moves):
    if not moves or moves[0] != ["wait"]:
        fail("missing safe wait")
    return moves

def turn_outcome(turn,scores,ended,goal):
    # The final comparison is deferred until End. Immediate wins still count.
    return winner(turn if ended else 0,scores,goal)

# specscore:implements feature/local-match#req:timber
def public_window(cards):
    return cards == 1

def before_menu(cards,wood):
    if not public_window(cards):
        return []
    return safe_menu([["wait"],["timber"]] if wood < 2 else [["wait"]])

def decide_before(s,index):
    p = s["p"]
    moves = before_menu(s["cards"][p],s["bank"][p][0])
    if moves != s["menu"] or index < 0 or index >= len(moves):
        fail("stale or invalid pre-roll choice")
    if moves[index][0] == "timber":
        s["cards"][p] = 0
        s["bank"][p][0] += min(2,bank_supply(s)[0]) if classic(s) else 2
    s["before"], s["menu"] = False,[]

# specscore:implements feature/local-match#req:maneuver
MANEUVERS = ("move","attack","capture","defeat","chase","displace")

def maneuver_allowed(kind,maneuvered,recruited):
    return kind not in MANEUVERS or (not maneuvered and not recruited)

def rotate(s, city=None):
    s["p"] = next_seat(s["score"],s["p"])
    s["turn"] += 1
    if "opening" in s:
        s["maneuvered"], s["recruited"] = False,False
        p = s["p"]
        if "development" in s:
            development_turn(s)
        elif "progressActor" in s:
            begin_progress_turn(s,city)
        else:
            s["before"] = public_window(s["cards"][p])
            if s["before"]:
                s["menu"] = before_menu(s["cards"][p],s["bank"][p][0])
    if classic(s):
        # Points from another player's turn count as soon as the own turn starts.
        s["won"] = classic_result(s)
        if s["won"]:
            s["before"],s["menu"] = False,[]

def begin_placement(s):
    n = len(s["score"])-1
    s["sites"] = [[0,0,[]] for _ in s["coords"]]
    s["score"] = [0]*(n+1)
    s["roads"] = []
    s["stock"] = [0]+[15]*n
    s["route"] = {"holder":0,"lengths":[0]*(n+1),"minimum":ROUTE_MINIMUM,"points":ROUTE_POINTS}
    s["dice"], s["awards"] = [],[]
    s["opening"], s["openingSite"] = 1,-1
    s["clock"], s["before"], s["cards"] = CLOCK,False,[0]*(n+1)
    s["serial"], s["maneuvered"], s["recruited"] = 0,False,False

def placement_menu(s):
    if s["opening"] % 2 == 0:
        used = {(a,b): True for a,b,_ in s["roads"]}
        return [["road",a,b] for a,b in s["edges"] if s["openingSite"] in (a,b) and (a,b) not in used]
    second = s["opening"] > 2*(len(s["score"])-1)
    kind = "city" if second and s["mode"] == "expansion" else "settle"
    blocked = blocked_sites(s)
    resources = [[] for _ in s["sites"]]
    for i,tile in enumerate(s["tiles"]):
        resource = s["terrain"][i][0]
        if resource >= 0:
            for v in tile:
                resources[v].append(resource)
    order = [(-len(r),0 if 3 in r else 1,0 if 2 in r else 1,v)
             for v,r in enumerate(resources) if v not in blocked]
    return [[kind,key[3]] for key in sorted(order)]

def place(s,m):
    p, n = s["p"], len(s["score"])-1
    if m[0] == "road":
        s["roads"].append([m[1],m[2],p])
        s["stock"][p] -= 1
        # Every opening road touches its new home, so settlement spacing
        # keeps later opposing homes off both of that road's endpoints.
        if s["opening"] > 2*n:
            s["route"]["lengths"][p] = route_length(s["roads"],s["sites"],p)
            for i,tile in enumerate(s["tiles"]):
                resource = s["terrain"][i][0]
                if resource >= 0 and s["openingSite"] in tile and second_home_pays(s):
                    s["bank"][p][resource] += 1
        else:
            s["route"]["lengths"][p] = 1
        s["openingSite"] = -1
    else:
        v = m[1]
        base = 2 if m[0] == "city" else 1
        s["sites"][v] = [p,base,[]]
        s["score"][p] += base
        s["openingSite"] = v
    if s["opening"] == 4*n:
        s["opening"], s["p"], s["menu"] = 0,s.get("first",1),[]
    else:
        s["opening"] += 1
        pair = (s["opening"]-1)//2
        order = pair if pair < n else 2*n-1-pair
        s["p"] = (s.get("first",1)-1+order)%n+1
        s["menu"] = placement_menu(s)

# specscore:implements feature/local-match#req:knight-places
# Knights stand at corners. Only Conquestor lets one share a corner or a home.
def can_recruit(combat, home, reached, knights):
    return not home and reached and (combat or not knights)

# The new settlement takes in one knight with Conquestor and none without.
def can_settle_over(combat, knights):
    return knights <= int(combat)

# specscore:implements feature/local-match#req:pieces
SETTLEMENTS = 5
CITIES = 4

def pieces_left(s,p):
    # A lost city without a settlement piece keeps its city piece, on its side.
    lost = s.get("lostCities",[])
    homes, cities = 0,0
    for v,site in enumerate(s["sites"]):
        if site[0] == p and site[1]:
            if site[1] == 1 and v not in lost:
                homes += 1
            else:
                cities += 1
    return [SETTLEMENTS-homes,CITIES-cities]

def can_upgrade(cities,own_lost,this_lost):
    # A city on its side stands up again before any other home is upgraded.
    return this_lost if own_lost else cities > 0

def stand_lost_cities(s):
    if "lostCities" in s:
        s["lostCities"] = [v for v in s["lostCities"] if s["sites"][v][1] == 1]

def candidates(s, ask, campaign):
    p, sites = s["p"], s["sites"]
    homes_left, cities_left = pieces_left(s,p) if classic(s) else [1,1]
    lost = [v for v in s.get("lostCities",[]) if sites[v][0] == p]
    blocked = blocked_sites(s)
    out = [["wait"]]
    # Vertex IDs are in [0,n). A directed pair fits in one integer, with
    # the same endpoint order as the board. Only our own network can extend.
    n = len(sites)
    ends = [False] * n
    taken = {}
    for road in s["roads"]:
        a = road[0]
        b = road[1]
        taken[a*n+b] = True
        if road[2] == p:
            ends[a] = True
            ends[b] = True
    extend = [False] * n
    combat = s["combat"] == "on"
    for i in range(n):
        site = sites[i]
        owner = site[0]
        if owner != p and (owner or not ends[i]):
            continue
        extend[i] = True
        base = site[1]
        army = site[2]
        if not base and ends[i] and i not in blocked and homes_left > 0 and can_settle_over(combat,len(army)):
            out.append(["settle",i])
        if base == 1 and can_upgrade(cities_left,bool(lost),i in lost) and ask("develop","settlement","city","own"):
            out.append(["city",i])
        if base == 2 and ask("develop","city","metropolis","own"):
            out.append(["metropolis",i])
        if can_recruit(combat,base,ends[i],len(army)) and ask("develop","vacant","1","own"):
            out.append(["recruit",i])
        for kid,rank in army:
            if rank < 3 and ask("develop",str(rank),str(rank+1),"own"):
                out.append(["promote",i,kid])
    if s["stock"][p]:
        for edge in s["edges"]:
            a = edge[0]
            b = edge[1]
            if (extend[a] or extend[b]) and a*n+b not in taken:
                out.append(["road",a,b])
    if s["combat"] == "on":
        out.extend(campaign(s,ask))
    return out

# specscore:implements feature/local-match#req:production
# specscore:implements feature/local-match#req:extras
def configure(s, extras, ids):
    s["farm"] = "farm" in ids
    s["iron"] = "iron-world" in ids
    placed = "opening" in s
    s["terrain"] = base_terrain(placed)
    starter = [1,1,1,int(s["iron"]),1,1] if placed else [1,1,0,0]
    s["bank"] = [[]]+[starter[:] for _ in s["score"][1:]]
    s["cost"] = placed_prices() if placed else {k: price + [0,0] for k,price in COST.items()}
    claimed = {}
    for ext in extras:
        overlay = ext["setup"](s)
        if placed and overlay != ({9:3} if ext["id"] == "iron-world" else {}):
            fail("invalid resource overlay")
        # Farm declares its price in the original four slots.
        if placed and ext["id"] == "farm":
            price = s["cost"].get("farm")
            if type(price) == "list" and len(price) == 4:
                s["cost"]["farm"] = price + [0,0]
        for i,resource in overlay.items():
            if type(i) != "int" or i < 0 or i >= len(s["tiles"]) or i in claimed:
                fail("invalid or overlapping terrain")
            if (type(resource) != "int" or resource < 0 or resource >= len(starter) or
                (placed and resource == 3 and not s["iron"])):
                fail("invalid resource")
            claimed[i] = True
            if placed:
                # Only Iron World may replace the unnumbered desert.
                s["terrain"][i] = [resource,7]
            else:
                s["terrain"][i][0] = resource
    check_resources(s)

def check_resources(s):
    if len(s["bank"]) != len(s["score"]) or s["bank"][0] != []:
        fail("invalid seats")
    placed = "opening" in s
    width = RESOURCES if placed else (4 if s.get("farm",False) or s.get("iron",False) else 2)
    for vector in s["cost"].values() + s["bank"][1:]:
        if type(vector) != "list" or len(vector) != width:
            fail("invalid resource vector")
        for n in vector:
            if type(n) != "int" or n < 0:
                fail("invalid resource vector")
        if placed and not s["iron"] and vector[3] != 0:
            fail("invalid resource vector")

# specscore:implements feature/local-match#req:city-economy
def uses_city(mode, placed):
    return mode == "expansion" and placed

def city_provider(s, city):
    if not uses_city(s["mode"],"opening" in s):
        return None
    hooks = ["setup","produce","offers","permit","apply","event","limit","reconcile"]
    if type(city) != "dict" or any([type(city.get(h)) != "function" for h in hooks]):
        fail("missing city provider")
    return city

def check_city(s):
    walls = s.get("walls")
    if type(walls) != "list" or len(walls) != len(s["sites"]):
        fail("invalid walls")
    for i in range(len(walls)):
        owner = walls[i]
        if (type(owner) != "int" or owner < 0 or owner >= len(s["score"]) or
            (owner and (s["sites"][i][0] != owner or s["sites"][i][1] not in (2,3)))):
            fail("invalid wall owner")
    for key in ["goods","levels"]:
        rows = s.get(key)
        if type(rows) != "list" or len(rows) != len(s["score"]) or rows[0] != []:
            fail("invalid city seats")
        for row in rows[1:]:
            if type(row) != "list" or len(row) != 3:
                fail("invalid city vector")
            for n in row:
                if type(n) != "int" or n < 0 or (key == "levels" and n > 5):
                    fail("invalid city balance")
    guilds = s.get("guilds")
    if type(guilds) != "list" or len(guilds) != len(s["tiles"]) or any([type(n) != "int" or n not in (-1,0,1,2) for n in guilds]):
        fail("invalid guilds")

def improvement(m,sites=0):
    # Classic levels four and five may name the city that gets the metropolis.
    return (type(m) == "list" and (len(m) == 3 or (len(m) == 4 and type(m[3]) == "int" and m[3] >= 0 and m[3] < sites)) and
            m[0] == "improve" and type(m[1]) == "int" and m[1] in (0,1,2) and
            type(m[2]) == "int" and m[2] >= 1 and m[2] <= 5)

def new_improvement(m,sites,tracks):
    # One plain offer per track, or one for each city that can be chosen.
    if not improvement(m,sites):
        return False
    known = tracks.setdefault(m[1],[])
    if known and (len(m) != 4 or not all([len(other) == 4 and other[2] == m[2] and other[3] != m[3] for other in known])):
        return False
    known.append(m)
    return True

def new_card_choice(m,classic_game,known):
    if type(m) != "list" or not m or type(m[0]) != "string":
        return False
    if m == ["progress-barter"]:
        key = ""
        if not classic_game:
            return False
    else:
        if len(m) != 2 or m[0] != "progress-play" or type(m[1]) != "string" or not m[1]:
            return False
        key = m[1]
    if key in known:
        return False
    known[key] = True
    return True

# specscore:implements feature/local-match#req:progress-turn
def progress_orders(orders):
    if type(orders) != "list" or len(orders) != 3:
        fail("invalid progress orders")
    for order in orders:
        if (type(order) != "list" or len(order) != 18 or
            any([type(i) != "int" for i in order]) or sorted(order) != list(range(18))):
            fail("invalid progress order")
    return [order[:] for order in orders]

def begin_progress_turn(s,city):
    s["progressActor"] = s["p"]
    city["progress"](s,"begin",None)
    if s["before"] != True or s.get("progressPhase") or s["p"] != s["progressActor"]:
        fail("invalid progress turn")
    safe_menu(s["menu"])

def check_progress(s):
    cards = s.get("cards")
    phase = s.get("progressPhase")
    bounds = s.get("progressRandom",[])
    if type(s.get("progress")) != "dict" or type(phase) != "string":
        fail("invalid progress state")
    if (type(cards) != "list" or len(cards) != len(s["score"]) or cards[0] != 0 or
        any([type(n) != "int" or n < 0 or n > 54 for n in cards])):
        fail("invalid progress counts")
    if (type(bounds) != "list" or len(bounds) > 4 or
        any([type(n) != "int" or n <= 0 for n in bounds]) or (bounds and not phase)):
        fail("invalid progress random bounds")
    if phase:
        p, moves = s["p"], s.get("menu")
        if (type(p) != "int" or p <= 0 or p >= len(cards) or not s["score"][p] or
            type(moves) != "list" or not moves or
            any([type(m) != "list" or not m or type(m[0]) != "string" for m in moves])):
            fail("invalid progress response")

def sampled_choice(s,arg):
    bounds = s.get("progressRandom",[])
    samples = []
    if bounds:
        if type(arg) != "list" or len(arg) != 2 or type(arg[1]) != "list" or len(arg[1]) != len(bounds):
            fail("invalid progress samples")
        arg,samples = arg
        if any([type(n) != "int" or n < 0 or n >= bounds[i] for i,n in enumerate(samples)]):
            fail("invalid progress sample")
    if type(arg) != "int" or arg < 0 or arg >= len(s["menu"]):
        fail("stale or invalid progress choice")
    return [s["menu"][arg][:],samples[:]]

def progress_step(s,arg,city):
    city["progress"](s,"step",sampled_choice(s,arg))

# specscore:implements feature/local-match#req:timber
def award_cards(s,city,red,event):
    p, seats, before = s["p"], len(s["score"])-1, s["cards"][:]
    city["event"](s,red,event)
    cards, awards = s.get("cards"), s.get("awards")
    if (type(cards) != "list" or len(cards) != seats+1 or cards[0] != 0 or
        any([type(n) != "int" or n not in (0,1) for n in cards]) or
        type(awards) != "list" or any([type(seat) != "int" for seat in awards])):
        fail("invalid event cards")
    granted = []
    for i in range(seats):
        seat = (p+i-1)%seats+1
        if cards[seat] != before[seat]:
            if not s["score"][seat] or cards[seat] != 1:
                fail("invalid grant")
            granted.append(seat)
    if awards != granted:
        fail("wrong awards")

def valid_dice(arg,expected):
    return (type(arg) == "list" and len(arg) == expected and
            all([type(face) == "int" and face >= 1 and face <= 6 for face in arg]))

# specscore:implements feature/local-match#req:dice
def roll(s,arg,city):
    if "opening" not in s:
        if type(arg) != "int" or arg < 1 or arg > 6:
            fail("wrong phase")
        s["die"] = arg
        return arg
    expected = 3 if city != None else 2
    if not valid_dice(arg,expected):
        fail("invalid dice")
    progress = "progressActor" in s
    if progress:
        dice = city["progress"](s,"dice",arg[:])
        if not valid_dice(dice,expected) or dice[2] != arg[2]:
            fail("invalid progress dice")
    else:
        dice = arg
    white, red = dice[:2]
    s["dice"], s["die"], s["awards"] = dice[:], white+red, []
    if progress:
        s["progressRoller"] = s["p"]
        city["progress"](s,"roll",dice[:])
    elif city != None:
        award_cards(s,city,red,dice[2])
    return white

# specscore:implements feature/local-match#req:bank
RESOURCE_CARDS = 19
COMMODITY_CARDS = 12

def bank_supply(s):
    # Every card is in a hand or in the bank, so the hands say what is left.
    left = [RESOURCE_CARDS]*RESOURCES + [COMMODITY_CARDS]*3
    for p in range(1,len(s["bank"])):
        for i,n in enumerate(wallet(s,p)):
            left[i] -= n
    return left

def share(left, claims):
    # One kind of card. The bank pays all claims, one player what is left, or nobody.
    total = 0
    for n in claims:
        total += n
    if total <= left:
        return claims[:]
    alone = len([n for n in claims if n]) == 1
    return [left if n and alone else 0 for n in claims]

def produce(s, extras, city=None):
    if not classic(s):
        tile_income(s,extras,city)
        return
    left = bank_supply(s)
    seats = range(1,len(s["bank"]))
    before = [wallet(s,p)[:] for p in seats]
    tile_income(s,extras,city)
    after = [wallet(s,p) for p in seats]
    claims = [[after[j][i]-hand[i] for j,hand in enumerate(before)] for i in range(CARDS)]
    paid = [share(left[i],claims[i]) for i in range(CARDS)]
    s["shortage"] = [i for i in range(CARDS) if paid[i] != claims[i]]
    for j,hand in enumerate(before):
        hold(s,j+1,[n+paid[i][j] for i,n in enumerate(hand)])

# specscore:implements feature/local-match#req:production
def tile_income(s, extras, city=None):
    for i,(resource,pip) in enumerate(s["terrain"]):
        if resource >= 0 and pip == s["die"]:
            if "progressActor" in s:
                blocked = city["progress"](s,"block",i)
                if type(blocked) != "bool":
                    fail("invalid production block")
                if blocked:
                    continue
            elif s.get("robber") == i:
                # The robber stops the whole tile, including Farm and iron.
                continue
            if "opening" in s:
                for v in s["tiles"][i]:
                    seat, level, _ = s["sites"][v]
                    if level:
                        s["bank"][seat][resource] += 2 if s["mode"] == "standard" and level == 2 else 1
            else:
                # Preserve the fixed fixture's one payment per owner.
                owners = {s["sites"][v][0]: True for v in s["tiles"][i] if s["sites"][v][1] > 0}
                for seat in owners:
                    s["bank"][seat][resource] += 1
            # Farm runs once per matching tile. The city provider counts its
            # own eligible buildings when paying the guild commodity.
            for ext in extras:
                ext["produce"](s,i)
            if city != None:
                city["produce"](s,i)

def affordable(bank, price):
    return len(bank) == len(price) and all([n <= bank[i] for i,n in enumerate(price)])

# specscore:implements feature/local-match#req:ports
def new_market(s,city=None,dealt=None,rules=[]):
    iron = s["iron"]
    kinds = [0,2,1,4,5] + ([3] if iron else []) + ([6,7,8] if "goods" in s else [])
    # Clockwise, with disjoint endpoints. A disabled specialty becomes generic.
    ports = dealt or [[6,10,0],[15,20,4],[32,37,-1],[46,50,5],[49,53,2],
             [43,47,1],[16,21,-1],[0,4,3 if iron else -1]]
    market = {"rev":0,"ports":ports,"kinds":kinds,"used":[],"sent":0,"offer":None}
    if rules:
        market["closed"] = closed_ports(s,rules)
    market["rates"] = port_rates(s,market,city)
    if classic(s):
        market["supply"],market["proposed"] = bank_shows(s),[0]*len(s["score"])
    return market

# specscore:implements feature/local-match#req:house-rules
# A house rule gets a fresh copy of these facts and answers. It never receives
# the match, so it cannot change it or look at a hand.
def plain_line(text):
    # Refuse control characters and the invisible marks that reorder text.
    points = [ord(c) for c in text.codepoints()]
    return (points != [] and len(points) <= 60 and " ".join(text.split()) == text and
            not any([n < 32 or (n >= 127 and n < 160) or (n >= 0x200B and n < 0x2070) or n in (0xAD,0x061C,0x180E,0xFEFF) or
                     (n >= 0xFFF9 and n <= 0xFFFB) or (n >= 0xE0000 and n < 0xE0080) for n in points]))

def closed_ports(s,rules):
    closed = []
    for rule in rules:
        if "ports" in rule:
            why = rule["ports"]({"roll":s["die"]})
            if why != None:
                if type(why) != "string" or not plain_line(why):
                    fail("invalid ports answer from "+rule["id"])
                closed.append([rule["id"],why])
    return closed

# specscore:implements feature/local-match#req:rule-events
# The game asks a rule many times in one turn. Only Standard records what came
# of it: once for each rule and turn, for the seat whose turn it is.
def start_notes(s,rules):
    seats = len(s["score"])
    s["ruleNoted"],s["ruleEvents"] = [0,[]],[]
    s["ruleStats"] = {rule["id"]: {"ports":{"turns":[0]*seats,"held":[0]*seats}} for rule in rules if "ports" in rule}

def note_rules(s):
    if s["ruleNoted"][0] != s["turn"]:
        s["ruleNoted"] = [s["turn"],[]]
    noted = s["ruleNoted"][1]
    if not s["die"]:
        return
    # A pending discard or card choice can hand the move to another seat.
    seat = s.get("progressActor",0) or s["roller"] or s["p"]
    held = any([s["sites"][v][0] == seat and s["sites"][v][1] in (1,2,3)
                for a,b,_ in s["market"]["ports"] for v in (a,b)])
    for id,_ in s["market"]["closed"]:
        if id not in noted:
            noted.append(id)
            s["ruleEvents"].append({"rule":id,"moment":"ports","turn":s["turn"],"seat":seat})
            stats = s["ruleStats"][id]["ports"]
            stats["turns"][seat] += 1
            stats["held"][seat] += int(held)

def rule_ids(rules):
    ids = [rule["id"] for rule in rules]
    if any([type(i) != "string" or not i for i in ids]) or len({i:True for i in ids}) != len(ids):
        fail("bad house rules")
    return ids

def port_rates(s,market,city=None):
    controlled = {}
    # One closing rule is enough. Other sources of a rate still apply below.
    for a,b,kind in ([] if market.get("closed") else market["ports"]):
        for i in [a,b]:
            owner,level,_ = s["sites"][i]
            if owner == s["p"] and level in (1,2,3):
                controlled[kind] = True
    regular = 3 if -1 in controlled else 4
    rates = [0]*CARDS
    for kind in market["kinds"]:
        rates[kind] = 2 if kind in controlled else regular
    if s.get("progressActor",0):
        adjusted = city["progress"](s,"rates",rates[:])
        if (type(adjusted) != "list" or len(adjusted) != len(rates) or
            any([type(n) != "int" or not (n >= 2 and n <= rates[i] if rates[i] else n == 0)
                 for i,n in enumerate(adjusted)])):
            fail("invalid progress rates")
        return adjusted
    return rates

# specscore:implements feature/local-match#req:market
def valid_basket(kinds,basket):
    return (type(basket) == "list" and len(basket) == CARDS and
            all([type(n) == "int" and 0 <= n and n <= 99 and (i in kinds or n == 0)
                 for i,n in enumerate(basket)]) and any(basket))

def valid_pair(kinds,give,take):
    return (valid_basket(kinds,give) and valid_basket(kinds,take) and
            not any([give[i] and take[i] for i in kinds]))

# An invitation can leave either basket unspecified. Only a concrete
# reply can be accepted. Never read recipients' hands to form the offer.
def flexible_terms(kinds, mine, give, take, flex):
    if (type(flex) != "list" or len(flex) != 2 or not any(flex) or
        not all([type(n) == "int" and n >= 0 and n <= 99 for n in flex])):
        return False
    for basket, count in [(give, flex[0]), (take, flex[1])]:
        if count:
            if basket != [0]*CARDS or not all([type(n) == "int" for n in basket]):
                return False
        elif not valid_basket(kinds, basket):
            return False
    spare = 0
    for i in kinds:
        if not take[i]:
            spare += mine[i]
    return (affordable(mine, give) and spare >= flex[0] and
            (not flex[1] or any([not give[i] for i in kinds])))

def bank_price(rates,give,take):
    paid = [i for i,n in enumerate(give) if n]
    requested = [n for n in take if n]
    return (len(paid) == 1 and len(requested) == 1 and
            give[paid[0]] == rates[paid[0]] * requested[0])

def wallet(s,p):
    return s["bank"][p] + (s["goods"][p] if "goods" in s else [0]*3)

# specscore:implements feature/local-match#req:discard
def set_limits(s,city):
    limits = [7 if city == None else city["limit"](s,p) for p in range(1,len(s["score"]))]
    if any([type(n) != "int" or n < 0 for n in limits]):
        fail("invalid hand limit")
    s["limits"] = [0]+limits

def due(hand, limit, alive):
    total = 0
    for n in hand:
        total += n
    return total//2 if alive and total > limit else 0

def discard_menu(hand):
    # Index zero is always a safe timeout choice. Reprice the largest
    # pile after each card, with lowest resource ID breaking ties.
    return [["discard",k] for _,k in sorted([(-n,k) for k,n in enumerate(hand) if n])]

def respond(s):
    if s["queue"]:
        s["p"],s["discard"] = s["queue"].pop(0)
    else:
        s["p"],s["roller"],s["discard"] = s["roller"],0,0

def seven(s):
    # Freeze all debts once, before the first choice can shrink a hand.
    roller, n = s["p"],len(s["score"])-1
    s["roller"],s["queue"] = roller,[]
    for i in range(n):
        p = (roller+i-1)%n + 1
        count = due(wallet(s,p),s["limits"][p],s["score"][p] > 0)
        if count:
            s["queue"].append([p,count])
    respond(s)

def discard_one(s,index):
    p = s["p"]
    moves = discard_menu(wallet(s,p))
    if moves != s["menu"] or index < 0 or index >= len(moves):
        fail("stale or invalid discard")
    k = moves[index][1]
    if k < RESOURCES:
        s["bank"][p][k] -= 1
    else:
        s["goods"][p][k-RESOURCES] -= 1
    s["discard"] -= 1
    if not s["discard"]:
        respond(s)

def transfer(s,p,give,take):
    hold(s,p,[n-give[i]+take[i] for i,n in enumerate(wallet(s,p))])

def hold(s,p,cards):
    s["bank"][p] = cards[:RESOURCES]
    if "goods" in s:
        s["goods"][p] = cards[RESOURCES:]

# An exact number would tell what the others hold. Three means three or more.
def bank_shows(s):
    return [min(3,left) for left in bank_supply(s)]

def eligible(s,peer):
    return (type(peer) == "int" and peer > 0 and peer < len(s["score"]) and
            peer != s["p"] and s["score"][peer] > 0 and (classic(s) or peer not in s["market"]["used"]))

# Enough for people. It only stops a flood of offers.
def offer_limit(s):
    return 10 if classic(s) else 3

# specscore:implements feature/local-match#req:proposals
def propose_trade(s,peer,give,take):
    market = s["market"]
    offer = market["offer"]
    if (not classic(s) or not eligible(s,peer) or (offer != None and not offer.get("proposed")) or
        market["proposed"][peer] >= offer_limit(s) or
        not valid_pair(market["kinds"],give,take) or not affordable(wallet(s,peer),take)):
        fail("unavailable proposal")
    if offer == None:
        offer = {"proposed":True,"peers":[],"replies":{}}
        market["offer"] = offer
    withdraw_proposal(offer,peer)
    offer["peers"].append(peer)
    offer["replies"][str(peer)] = [give[:],take[:]]
    first_proposal(offer)
    market["proposed"][peer] += 1

def withdraw_proposal(offer,peer):
    if peer in offer["peers"]:
        offer["peers"].remove(peer)
        offer["replies"].pop(str(peer))

def first_proposal(offer):
    give, take = offer["replies"][str(offer["peers"][0])]
    offer["give"],offer["take"] = give[:],take[:]

# The host authenticates the active seat, or the addressed peer for a reply/pass.
# Responses, including counters, use the active seat's point of view.
def trade(s,arg,extras,city):
    if ("market" not in s or s["opening"] or s["before"] or not s["die"] or
        not s["score"][s["p"]] or type(arg) != "list" or len(arg) < 2):
        fail("trade unavailable")
    market, p = s["market"], s["p"]
    cmd, rev = arg[:2]
    sizes = {"bank":4,"offer":6 if len(arg) == 6 else 5,"reply":5,"pass":3,"accept":3,"cancel":2,"propose":5}
    if type(cmd) != "string" or sizes.get(cmd) != len(arg) or type(rev) != "int" or rev != market["rev"]:
        fail("invalid or stale trade")
    offer, kinds = market["offer"], market["kinds"]
    peer = 0
    if cmd == "propose":
        propose_trade(s,arg[2],arg[3],arg[4])
        return
    proposed = offer != None and offer.get("proposed",False)
    if cmd in ("bank","offer"):
        give, take = arg[2:4]
        mine = wallet(s,p)
        valid = (flexible_terms(kinds,mine,give,take,arg[5]) if len(arg) == 6 else
                 valid_pair(kinds,give,take) and affordable(mine,give))
        # Proposals of others never keep the active player from trading.
        if (offer != None and not proposed) or not valid:
            fail("unavailable terms")
        if cmd == "offer":
            peers = arg[4]
            if (market["sent"] >= offer_limit(s) or type(peers) != "list" or not peers or
                not all([eligible(s,i) for i in peers]) or len({i:True for i in peers}) != len(peers)):
                fail("unavailable audience")
            market["sent"] += 1
            market["offer"] = {"give":give[:],"take":take[:],"peers":peers[:],"replies":{}}
            if len(arg) == 6:
                market["offer"]["flex"] = arg[5][:]
            return
        if not bank_price(port_rates(s,market,city),give,take):
            fail("wrong bank price")
        if classic(s) and not affordable(bank_supply(s),take):
            fail("the bank has too few cards")
    else:
        if offer == None:
            fail("no current offer")
        if cmd == "cancel":
            market["offer"] = None
            return
        peer = arg[2]
        if not eligible(s,peer) or peer not in offer["peers"]:
            fail("unavailable peer")
        replies, key = offer["replies"], str(peer)
        if cmd == "pass" and proposed:
            withdraw_proposal(offer,peer)
            if offer["peers"]:
                first_proposal(offer)
            else:
                market["offer"] = None
            return
        if cmd == "pass":
            if key in replies and replies[key] == None:
                fail("already declined")
            replies[key] = None
            return
        if cmd == "reply":
            give, take = arg[3:]
            if key in replies or not valid_pair(kinds,give,take) or not affordable(wallet(s,peer),take):
                fail("unavailable reply")
            replies[key] = [give[:],take[:]]
            return
        # Confirmation cannot substitute new terms. Either party may now be short.
        if replies.get(key) == None:
            fail("no assent")
        give, take = replies[key]
        if not affordable(wallet(s,p),give) or not affordable(wallet(s,peer),take):
            fail("trade unavailable")
    # Only settlement incurs a turn action and invokes other providers' vetoes.
    for ext in extras + ([city] if city != None else []):
        if ext["permit"](s,["trade",peer,give[:],take[:]]) != True:
            fail("trade blocked")
    transfer(s,p,give,take)
    if peer:
        transfer(s,peer,take,give)
        if peer not in market["used"]:
            market["used"].append(peer)
    if peer or not proposed:
        market["offer"] = None

# specscore:implements feature/local-match#req:maneuver
# Only a knight that is ready when the roll resolves can act in this turn.
def rest_knights(s):
    s["mobile"] = dict(s["progress"]["active"])

# One entry per corner with a rested knight: the corner, those knights and,
# in walking order, the free corners and the rival corners at the end of a way.
def knight_walks(s):
    if not s.get("mobile"):
        return []
    p, sites = s["p"], s["sites"]
    active = s["progress"]["active"]
    roads = {}
    for a,b,owner in s["roads"]:
        if owner == p:
            roads.setdefault(a,[]).append(b)
            roads.setdefault(b,[]).append(a)
    walks = []
    for src in range(len(sites)):
        if sites[src][0] != p or src not in roads:
            continue
        ready = [unit for unit in sites[src][2] if str(unit[0]) in s["mobile"] and active.get(str(unit[0]))]
        if not ready:
            continue
        seen, queue, free, rivals = {src: True}, [src], [], []
        for i in range(len(roads)):
            if i >= len(queue):
                break
            for dst in roads[queue[i]]:
                if dst in seen:
                    continue
                seen[dst] = True
                if sites[dst][0] not in (0,p):
                    rivals.append(dst)
                    continue
                queue.append(dst)
                if not sites[dst][0]:
                    free.append(dst)
        walks.append((src,ready,free,rivals))
    return walks

def knight_routes(s):
    if s["combat"] != "off":
        return []
    return [["move",src,dst,kid] for src,ready,free,_ in knight_walks(s) for dst in free for kid,_ in ready]

# specscore:implements feature/local-match#req:displace
# A rested knight outside takes the corner of one lone, weaker rival knight.
def can_displace(home, rank, standing, guards):
    return not home and not standing and len(guards) == 1 and rank > guards[0]

def knight_displacements(s):
    if not classic(s):
        return []
    sites = s["sites"]
    return [["displace",src,dst,kid] for src,ready,_,rivals in knight_walks(s) for dst in sorted(rivals) for kid,rank in ready
            if can_displace(sites[src][1],rank,sites[dst][1],[guard for _,guard in sites[dst][2]])]

# The attacker leaves its corner first. The rival then moves its own knight.
def displace_knight(s, m, city):
    _,src,dst,kid = m
    sites = s["sites"]
    army = sites[src][2]
    unit = army.pop([one[0] for one in army].index(kid))
    if not army:
        sites[src][0] = 0
    rival, guard = sites[dst][0], sites[dst][2][0]
    sites[dst] = [s["p"],0,[unit]]
    spend_knight(s,kid)
    city["progress"](s,"displaced",[rival,dst,guard])

def retreat_pending(s):
    return classic(s) and s.get("progressPhase") == "retreat"

# specscore:implements feature/local-match#req:chase
# Only a knight outside that was ready before the roll can chase.
def can_chase(home, beside, rested, ready):
    return not home and beside and rested and ready

def robber_chases(s):
    if not s.get("robberOnline") or s["robber"] < 0 or not s.get("mobile"):
        return []
    active, sites = s["progress"]["active"], s["sites"]
    beside = s["tiles"][s["robber"]]
    return [["chase",v,kid] for v in sorted(beside) if sites[v][0] == s["p"] for kid,_ in sites[v][2]
            if can_chase(sites[v][1],True,str(kid) in s["mobile"],active.get(str(kid),False))]

def spend_knight(s, kid):
    s["progress"]["active"].pop(str(kid))
    s["mobile"].pop(str(kid))
    if s["combat"] == "on":
        s["maneuvered"] = True

# The rest is the robber of a seven: another tile, then one card.
def chase_robber(s, m, city):
    spend_knight(s,m[2])
    city["progress"](s,"seven",None)

def menu(s, ask, campaign, extras, city=None):
    if s.get("discard",0):
        return discard_menu(wallet(s,s["p"]))
    bank = s["bank"][s["p"]]
    options = candidates(s,ask,campaign)
    for ext in extras:
        options.extend(ext["offers"](s))
    if any([m[0] == "improve" for m in options]):
        fail("improvement outside city offers")
    if any([m[0] in ("wall","discard","activate","chase","displace") or m[0].startswith("progress-") for m in options]):
        fail("reserved offer")
    if any([m[0] == "trade" for m in options]):
        fail("trades require market commands")
    if city != None:
        tracks, vertices, activations = {},{},{}
        for m in city["offers"](s):
            if new_improvement(m,len(s["sites"]) if classic(s) else 0,tracks):
                pass
            elif (type(m) == "list" and len(m) == 2 and m[0] == "wall" and
                  type(m[1]) == "int" and m[1] >= 0 and m[1] < len(s["sites"]) and m[1] not in vertices):
                vertices[m[1]] = True
            elif ("progressActor" in s and type(m) == "list" and len(m) == 3 and m[0] == "activate" and
                  type(m[1]) == "int" and m[1] >= 0 and m[1] < len(s["sites"]) and
                  type(m[2]) == "int" and m[2] > 0 and (m[1],m[2]) not in activations):
                activations[(m[1],m[2])] = True
            else:
                fail("invalid city offer")
            options.append(m)
    routes = knight_routes(s)
    options.extend(routes)
    if city != None:
        options.extend(robber_chases(s))
        options.extend(knight_displacements(s))
    moves = []
    farm = "on" if s.get("farm",False) else "off"
    for m in options:
        # A permit may veto its candidate, never rewrite its action or source.
        permits = [ext["permit"](s,m[:]) for ext in extras]
        if city != None:
            permits.append(city["permit"](s,m[:]))
        if any([type(p) != "bool" for p in permits]):
            fail("invalid permit")
        if m[0] in ("improve","wall","activate"):
            if all(permits):
                moves.append(m)
            continue
        if m[0] in ("chase","displace"):
            if all(permits) and maneuver_allowed(m[0],s["maneuvered"],s["recruited"] and s["combat"] == "on"):
                moves.append(m)
            continue
        if m[0] == "move" and s["combat"] == "off":
            if m in routes and all(permits):
                moves.append(m)
            continue
        if not maneuver_allowed(m[0],s.get("maneuvered",False),s.get("recruited",False)):
            continue
        price = action_price(s,m,city)
        if m[0] == "wait" and any(price):
            fail("wait must be free")
        funded = "funded" if affordable(bank,price) else "short"
        clear = "clear" if all(permits) else "blocked"
        if propose(s["mode"],s["combat"],farm,m[0],clear,funded) == "allowed":
            moves.append(m)
    if "progressActor" in s:
        cards = city["progress"](s,"choices",None)
        if type(cards) != "list":
            fail("invalid progress choices")
        known = {}
        for m in cards:
            if not new_card_choice(m,classic(s),known):
                fail("invalid progress choice")
            moves.append(m)
    if "development" in s:
        moves.extend(development_choices(s,False))
    return safe_menu(moves)

def action_price(s,m,city):
    price = s["cost"][m[0]]
    if m[0] == "city" and "progressActor" in s:
        discount = city["progress"](s,"price",[m[:],price[:]])
        if (type(discount) != "list" or len(discount) != len(price) or
            any([type(n) != "int" or n < 0 or n > price[i] for i,n in enumerate(discount)])):
            fail("invalid progress price")
        return discount
    return price

def apply_ordinary(s, m, resolve, extras, city=None):
    k, p, sites = m[0], s["p"], s["sites"]
    bank = s["bank"][p]
    for i,n in enumerate(action_price(s,m,city)):
        bank[i] -= n
    if k == "road":
        s["stock"][p] -= 1
        s["roads"].append([m[1],m[2],p])
    elif k in ("settle","city","metropolis"):
        sites[m[1]][0] = p
        sites[m[1]][1] += 1
    elif k == "recruit":
        sites[m[1]][0] = p
        if "opening" in s:
            s["serial"] += 1
            s["recruited"] = True
        sites[m[1]][2].append([s.get("serial",s["turn"]),1])
    elif k == "promote":
        for unit in sites[m[1]][2]:
            if unit[0] == m[2]:
                unit[1] += 1
    elif k == "move" and s["combat"] == "off":
        _,src,dst,kid = m
        home = sites[src]
        army = home[2]
        unit = army.pop([u[0] for u in army].index(kid))
        if not home[1] and not army:
            home[0] = 0
        sites[dst] = [p,0,[unit]]
        s["progress"]["active"].pop(str(kid))
        s["mobile"].pop(str(kid))
    elif k == "farm":
        for ext in extras:
            ext["apply"](s,m)
    elif k != "wait":
        resolve(s,m)
        if "opening" in s and k in MANEUVERS:
            s["maneuvered"] = True

def apply_move(s, m, resolve, extras, city=None, goal=None, previous_routes=None):
    if goal == None:
        goal = s["goal"]
    if m[0] in ("improve","wall","activate"):
        city["apply"](s,m)
    elif m[0] != "wait":
        apply_ordinary(s,m,resolve,extras,city)
        if city != None:
            city["reconcile"](s)
    if m[0] != "wait" and "progressActor" in s:
        city["progress"](s,"applied",m[:])
    refresh_scores(s,city,previous_routes)
    finish_move(s,city,m[0] == "wait" or "opening" not in s,goal)

def refresh_scores(s,city,previous_routes):
    before = s["score"]
    stand_lost_cities(s)
    s["score"] = [0]*len(before)
    for owner,base,_ in s["sites"]:
        s["score"][owner] += base
    progress = "progressActor" in s
    for seat in eliminated(before,s["score"]):
        eliminate(s,seat)
        if progress:
            city["progress"](s,"finish",seat)
    if progress:
        board = s["score"][:]
        city["progress"](s,"score",None)
        if (type(s["score"]) != "list" or len(s["score"]) != len(board) or s["score"][0] != 0 or
            any([type(n) != "int" or n < board[p] or (n and not board[p]) for p,n in enumerate(s["score"])])):
            fail("invalid progress score")
    # Between a displacement and the retreat one knight stands nowhere.
    if not retreat_pending(s):
        refresh_routes(s,previous_routes)
    if "development" in s:
        development_army(s)
    if "route" in s and s["route"]["holder"]:
        s["score"][s["route"]["holder"]] += ROUTE_POINTS

def finish_move(s,city,ended,goal):
    if type(s["goal"]) != "int" or s["goal"] != goal:
        fail("changed victory goal")
    if classic(s):
        s["won"] = classic_result(s)
    elif "development" in s:
        s["won"] = development_result(s,ended,goal)
    else:
        s["won"] = race_winner(s["score"],goal) if s.get("untilWon") else turn_outcome(s["turn"],s["score"],ended,goal)
    s["menu"] = []
    if ended or s["won"]:
        s["die"] = 0
        if "opening" in s:
            s["dice"], s["awards"] = [],[]
        if not s["won"]:
            rotate(s,city)

# specscore:implements feature/local-match#req:development
# Only a new, explicitly committed Standard game has this state. The host
# supplies the secret permutation. No command accepts a requested draw.
DEVELOPMENT_PILE = ["patrol"]*14 + ["charter"]*5 + ["roadworks","harvest","levy"]*2
DEVELOPMENT_PRICE = [0,1,0,0,1,1]

def development_start(s,order):
    if (type(order) != "list" or len(order) != len(DEVELOPMENT_PILE) or
        any([type(i) != "int" for i in order]) or sorted(order) != list(range(len(order)))):
        fail("bad development order")
    s["development"] = {
        "pile":[DEVELOPMENT_PILE[i] for i in order],
        "hands":[[] for _ in s["score"]], "played":[], "new":[], "used":False,
        "army":[0]*len(s["score"]), "leader":0, "effect":"", "left":0,
    }

def development_choices(s,before):
    d,p = s["development"],s["p"]
    moves = [["wait"]] if before else []
    if not before and d["pile"] and affordable(s["bank"][p],DEVELOPMENT_PRICE):
        moves.append(["development-buy"])
    if not d["used"]:
        # A second, newly acquired copy does not lock an older one.
        ready = d["hands"][p][:]
        for card in d["new"]:
            ready.remove(card)
        for card in {c:True for c in ready if c != "charter"}:
            moves.append(["development-play",card])
    return moves

def development_turn(s):
    d = s["development"]
    d["new"],d["used"] = [],False
    s["before"] = s["cards"][s["p"]] > 0
    if s["before"]:
        s["menu"] = development_choices(s,True)

def development_army(s):
    d = s["development"]
    army = [power if s["score"][p] else 0 for p,power in enumerate(d["army"])]
    high = max(army)
    leader = d["leader"]
    if high < 3:
        leader = 0
    elif army[leader] != high:
        leaders = [i for i,n in enumerate(army) if n == high]
        leader = leaders[0] if len(leaders) == 1 else 0
    d["leader"] = leader
    if leader:
        s["score"][leader] += 2

def concealed_totals(s):
    # Keep concealed points out of public scores until the game ends.
    totals = s["score"][:]
    if "development" in s:
        for seat,hand in enumerate(s["development"]["hands"]):
            if totals[seat]:
                totals[seat] += len([card for card in hand if card == "charter"])
    return totals

def classic_result(s):
    totals = concealed_totals(s)
    won = turn_winner(totals,s["goal"],s["p"])
    if won:
        s["score"] = totals
    return won

def development_result(s,ended,goal):
    totals = concealed_totals(s)
    won = race_winner(totals,goal) if s.get("untilWon") else turn_outcome(s["turn"],totals,ended,goal)
    if won:
        s["score"] = totals
    return won

def development_effect_menu(s,ask,campaign,extras):
    d = s["development"]
    if d["effect"] == "roadworks":
        return [["progress-build",m[1],m[2]] for m in candidates(s,ask,campaign)
                if m[0] == "road" and all([ext["permit"](s,m[:]) == True for ext in extras])]
    if d["effect"] in ("harvest","levy"):
        left = bank_supply(s) if d["effect"] == "harvest" and classic(s) else [1]*CARDS
        return [["development-resource",kind] for kind in s["market"]["kinds"] if left[kind] > 0]
    fail("invalid development effect")

def development_continue(s,ask,campaign,extras,previous_routes):
    d = s["development"]
    refresh_scores(s,None,previous_routes)
    if d["left"]:
        moves = development_effect_menu(s,ask,campaign,extras)
        if moves:
            s["progressPhase"],s["menu"] = "development-"+d["effect"],moves
            return
    d["effect"],d["left"],s["progressPhase"] = "",0,""
    finish_move(s,None,False,s["goal"])

def development_play(s,m,ask,campaign,extras,previous_routes):
    d,p = s["development"],s["p"]
    hand = d["hands"][p]
    s["before"] = False
    if m == ["wait"]:
        s["menu"] = []
        return
    if m == ["development-buy"]:
        for i,n in enumerate(DEVELOPMENT_PRICE):
            s["bank"][p][i] -= n
        card = d["pile"].pop(0)
        hand.append(card)
        d["new"].append(card)
    else:
        card = m[1]
        hand.remove(card)
        d["played"].append([p,card])
        d["used"],d["effect"] = True,card
        if card == "patrol":
            d["army"][p] += 1
            s["progressPhase"] = "robber-seven"
            s["menu"] = robber_menu(s)
        else:
            d["left"] = 1 if card == "levy" else 2
    s["cards"][p] = len(hand)
    if d["effect"] != "patrol":
        development_continue(s,ask,campaign,extras,previous_routes)

def development_step(s,arg,ask,campaign,extras,previous_routes):
    d,p = s["development"],s["p"]
    if d["effect"] == "patrol":
        robber_step(s,arg)
        if s["progressPhase"]:
            return
    else:
        if (d["left"] < 1 or s["progressPhase"] != "development-"+d["effect"] or
            s["menu"] != development_effect_menu(s,ask,campaign,extras) or
            type(arg) != "int" or arg < 0 or arg >= len(s["menu"])):
            fail("stale development choice")
        move = s["menu"][arg]
        kind = move[1]
        if d["effect"] == "roadworks":
            s["stock"][p] -= 1
            s["roads"].append([move[1],move[2],p])
        elif d["effect"] == "harvest":
            s["bank"][p][kind] += 1
        else:
            for seat in range(1,len(s["score"])):
                if seat != p and s["score"][seat]:
                    s["bank"][p][kind] += s["bank"][seat][kind]
                    s["bank"][seat][kind] = 0
        d["left"] -= 1
    development_continue(s,ask,campaign,extras,previous_routes)

# specscore:implements feature/local-match#req:robber
# The placed Standard profile uses the same private menu and random sample
# envelope as Cities. It has no progress deck, card effects or city hooks.
def robber_start(s):
    desert = [i for i,(resource,_) in enumerate(s["terrain"]) if resource == -1]
    s["robber"] = desert[0] if desert else -1
    s["robberOnline"],s["progressPhase"] = True,""

def robber_targets(s):
    owners = {}
    for v in s["tiles"][s["robber"]]:
        owner,base,_ = s["sites"][v]
        if base:
            owners[owner] = True
    return [p for p in range(1,len(s["score"])) if p in owners and p != s["p"] and s["score"][p] and any(s["bank"][p])]

def robber_bound(s,p):
    total = 0
    for count in s["bank"][p]:
        total += count
    return total

def robber_menu(s):
    phase = s["progressPhase"]
    if phase == "robber-seven":
        return [["progress-robber",i] for i in range(len(s["tiles"])) if i != s["robber"]]
    if s["robber"] < 0:
        fail("missing robber destination")
    eligible = robber_targets(s)
    if phase == "robber-victim" and len(eligible) > 1:
        return [["progress-steal",p] for p in eligible]
    if phase == "robber-draw":
        victim = s["robberVictim"]
        if victim in eligible and s.get("progressRandom") == [robber_bound(s,victim)]:
            return [["progress-draw"]]
    fail("invalid robber phase")

def robber_draw(s,victim):
    s["robberVictim"] = victim
    s["progressRandom"] = [robber_bound(s,victim)]
    s["progressPhase"] = "robber-draw"

def robber_transfer(s,sample):
    # Each individual card occupies one slot in resource ID order.
    hand = s["bank"][s["robberVictim"]]
    for k,count in enumerate(hand):
        if sample < count:
            hand[k] -= 1
            s["bank"][s["p"]][k] += 1
            return
        sample -= count
    fail("invalid robber draw")

def robber_step(s,arg):
    if (s["mode"] != "standard" or s.get("robberOnline") != True or
        (s["die"] != 7 and s.get("development",{}).get("effect") != "patrol") or
        s["discard"] or s["queue"] or s["roller"] or
        type(s["robber"]) != "int" or s["robber"] < -1 or s["robber"] >= len(s["tiles"]) or
        (s["progressPhase"] != "robber-draw" and ("progressRandom" in s or "robberVictim" in s)) or
        s["menu"] != robber_menu(s)):
        fail("stale robber choice")
    move,samples = sampled_choice(s,arg)
    if move[0] == "progress-robber":
        s["robber"] = move[1]
        eligible = robber_targets(s)
        if len(eligible) == 1:
            robber_draw(s,eligible[0])
        else:
            s["progressPhase"] = "robber-victim" if eligible else ""
    elif move[0] == "progress-steal":
        robber_draw(s,move[1])
    else:
        robber_transfer(s,samples[0])
        s.pop("progressRandom")
        s.pop("robberVictim")
        s["progressPhase"] = ""
    if s["progressPhase"]:
        s["menu"] = robber_menu(s)

def after_production_discard(s,city):
    if "progressActor" in s:
        city["progress"](s,"seven",None)
        if not s["progressPhase"] and s["p"] != s["progressActor"]:
            fail("progress did not restore turn")
    elif s.get("robberOnline"):
        s["progressPhase"] = "robber-seven"
        s["menu"] = robber_menu(s)

def pay_bonus(s,p,white):
    ranks = 0
    for owner,_,army in s["sites"]:
        if owner == p:
            for _,rank in army:
                ranks += rank
    # The buildings come first when the bank of a classic game runs short.
    left = bank_supply(s) if classic(s) else None
    for i,n in enumerate(harvest(ranks,white)):
        if left != None and n > left[i]:
            n = left[i]
            s["shortage"] = sorted({kind:True for kind in s["shortage"]+[i]})
        s["bank"][p][i] += n

def after_roll(s,white,extras,city):
    if "progressActor" in s:
        rest_knights(s)
    p = s["p"]
    if s["die"] == 7:
        # Count debts once, after the event and any iron income.
        if s["iron"]:
            produce(s,extras,city)
        set_limits(s,city)
        seven(s)
        if not s["discard"]:
            after_production_discard(s,city)
    else:
        if "terrain" in s:
            judged = classic(s) and "progressActor" in s
            before = hand_sizes(s) if judged else []
            produce(s,extras,city)
            gained = [n-before[i] for i,n in enumerate(hand_sizes(s))] if judged else []
        if bonus_cards(s):
            pay_bonus(s,p,white)
        if "terrain" in s and judged:
            # Only what production paid counts. A choice may now be due.
            city["progress"](s,"relief",gained)

def hand_sizes(s):
    sizes = [0]*len(s["score"])
    for p in range(1,len(sizes)):
        for n in wallet(s,p):
            sizes[p] += n
    return sizes

def wins_on_roll(s,goal):
    # No answer of these phases can take a point from the player on turn. A
    # retreat can still cut a route, and a pillage can still take a city.
    harmless = ("draw","discard","reward")
    if (not classic(s) or not s["progressRoller"] or s["progressPhase"] not in harmless or
        any([entry[0] not in harmless for entry in s["progress"]["queue"]])):
        return False
    return turn_winner(s["score"],goal,s["progressActor"]) == s["progressActor"]

def advance_progress(s,extras,city,goal,previous_routes):
    if s["die"]:
        city["reconcile"](s)
        for ext in extras:
            if "reconcile" in ext:
                ext["reconcile"](s)
    # Reveal points and board changes now. Wait for every queued decision
    # before adjudicating victory or paying production.
    refresh_scores(s,city,previous_routes)
    if wins_on_roll(s,goal):
        s["p"],s["progressPhase"],s["menu"] = s["progressActor"],"",[]
        s["progress"]["queue"],s["progress"]["pending"] = [],None
    if s["progressPhase"]:
        return
    if s["p"] != s["progressActor"]:
        fail("progress did not restore turn")
    if s["progressRoller"]:
        s["progressRoller"] = 0
        finish_move(s,city,False,goal)
        if not s["won"]:
            after_roll(s,s["dice"][0],extras,city)
    elif s["progressEnd"]:
        city["progress"](s,"end",None)
        if not s["progressPhase"]:
            s["progressEnd"] = False
            finish_move(s,city,True,goal)
    elif not s["before"]:
        if s["die"]:
            finish_move(s,city,False,goal)
        else:
            s["menu"] = []

# specscore:implements feature/local-match#req:victory
# Backend contract: pass only a private mutable copy, commit only on success.
def play(s, op, arg, ask, campaign, resolve, extras=[], city=None, rules=[]):
    ids = [ext["id"] for ext in extras]
    house = rule_ids(rules)
    if ids not in ([],["farm"],["iron-world"],["farm","iron-world"]):
        fail("bad extras")
    if op == "start" and s == None:
        if type(arg) != "list" or len(arg) not in (2,3,4,5,6,7,8) or (len(arg) >= 4 and arg[3] != "place"):
            fail("bad start")
        s = start(arg[0],arg[1],arg[2] if len(arg) >= 3 else 2)
        placing = len(arg) >= 4
        options = start_options(arg[7]) if len(arg) == 8 else {}
        if "classic" in options:
            s["classic"] = True
        if "bonusCards" in options:
            s["bonusCards"] = True
        # Games without house rules keep exactly the state they always had.
        if house:
            if not placing:
                fail("house rules need a placed game")
            s["rules"] = house
            start_notes(s,rules)
        if len(arg) >= 5:
            target = arg[4]
            if type(target) == "dict" and target.keys() == ["untilWon"]:
                target = target["untilWon"]
                s["untilWon"] = True
            if type(target) != "int" or target < 4 or target > 30:
                fail("bad victory goal")
            s["goal"] = target
        race = s.get("untilWon")
        goal = s["goal"]
        development = len(arg) >= 7 and type(arg[6]) == "dict" and arg[6].keys() == ["development"]
        robber = development or (len(arg) >= 7 and arg[6] == "robber")
        if robber and s["mode"] != "standard":
            fail("robber profile requires Standard")
        progress = len(arg) >= 7 and not robber
        if progress and s["mode"] != "expansion":
            fail("progress requires placed expansion")
        if placing:
            shuffled = len(arg) >= 6 and is_classic_island(arg[5])
            dealt = shuffled or (len(arg) >= 6 and is_dealt(arg[5]))
            target,resource = island_choice(arg[5],"iron-world" in ids) if len(arg) >= 6 and not dealt else (9,-1)
            begin_placement(s)
            if "first" in options:
                s["first"] = first_seat(options["first"],len(s["score"])-1)
                s["p"] = s["first"]
        if extras or "opening" in s:
            configure(s,extras,ids)
        if len(arg) == 8:
            deal_starting_cards(s,options["startingCards"])
        if placing:
            if shuffled:
                ports = classic_island(s,arg[5])
            elif dealt:
                ports = dealt_island(s,arg[5])
            else:
                arrange_island(s,target,resource)
                ports = shore_ports(range(6)) if classic(s) else None
            if classic(s) and s["iron"]:
                ports = iron_ports(ports,options.get("ironPort"))
                s["ironPort"] = options["ironPort"]
            elif "ironPort" in options:
                fail("bad iron port")
            if robber:
                robber_start(s)
            if development:
                development_start(s,arg[6]["development"])
        city = city_provider(s,city)
        if city != None:
            city["setup"](s)
            check_city(s)
            check_resources(s)
        if progress:
            if type(city.get("progress")) != "function":
                fail("missing progress provider")
            s["progressActor"],s["progressRoller"],s["progressEnd"] = 0,0,False
            s["progressPhase"] = ""
            city["progress"](s,"init",progress_orders(arg[6]))
            check_progress(s)
        if placing:
            homes = shuffled and arg[5][0] == "intro" and arg[5][1] == 1
            if homes:
                place_intro_homes(s)
            s["market"] = new_market(s,city,ports,rules)
            s["roller"],s["discard"],s["queue"] = 0,0,[]
            set_limits(s,city)
            s["menu"] = [] if homes else placement_menu(s)
        if type(s["goal"]) != "int" or s["goal"] != goal or s.get("untilWon") != race:
            fail("changed victory goal")
        return s
    goal = s["goal"]
    race = s.get("untilWon")
    city = city_provider(s,city)
    progress = "progressActor" in s
    if progress and (city == None or type(city.get("progress")) != "function"):
        fail("missing progress provider")
    if s.get("farm",False) != ("farm" in ids) or s.get("iron",False) != ("iron-world" in ids):
        fail("changed extras")
    if s.get("rules",[]) != house:
        fail("changed house rules")
    if s["won"] or (op not in ("market","roll") and type(arg) != "int" and
        not (s.get("progressPhase") and op == "step")):
        fail("invalid command")
    before_turn = s["turn"]
    tracks_route = (op == "step" or (op == "roll" and progress)) and not s.get("opening",0) and not s.get("discard",0)
    # A retreat ends with a full count, because the displacement had none.
    previous_routes = route_networks(s) if tracks_route and not retreat_pending(s) else None
    if rules:
        s["ruleEvents"] = []
    if s.get("progressPhase"):
        if op != "step":
            fail("progress response required")
        if progress:
            progress_step(s,arg,city)
            advance_progress(s,extras,city,goal,previous_routes)
        elif s.get("development",{}).get("effect"):
            development_step(s,arg,ask,campaign,extras,previous_routes)
        else:
            robber_step(s,arg)
    elif s.get("discard",0):
        if op != "step":
            fail("discard required")
        discard_one(s,arg)
        if not s["discard"]:
            after_production_discard(s,city)
    elif op == "market":
        trade(s,arg,extras,city)
    elif s.get("opening",0):
        if op != "step":
            fail("placement required")
        choices = placement_menu(s)
        if choices != s["menu"] or arg < 0 or arg >= len(choices):
            fail("stale or invalid placement")
        place(s,choices[arg])
        if progress and not s["opening"]:
            begin_progress_turn(s,city)
    elif s.get("before",False):
        if op != "step":
            fail("pre-roll choice required")
        if progress:
            progress_step(s,arg,city)
            advance_progress(s,extras,city,goal,previous_routes)
        elif "development" in s:
            choices = development_choices(s,True)
            if s["menu"] != choices or arg < 0 or arg >= len(choices):
                fail("stale development choice")
            development_play(s,choices[arg],ask,campaign,extras,previous_routes)
        else:
            decide_before(s,arg)
    elif op == "roll" and not s["die"]:
        if classic(s):
            s["shortage"] = []
        white = roll(s,arg,city)
        if rules:
            # Ask now. A roll can win the game at once and clear the dice.
            s["market"]["closed"] = closed_ports(s,rules)
            note_rules(s)
        if progress:
            advance_progress(s,extras,city,goal,previous_routes)
        else:
            after_roll(s,white,extras,city)
    elif op == "step" and s["die"]:
        moves = menu(s,ask,campaign,extras,city)
        if moves != s["menu"] or arg < 0 or arg >= len(moves):
            fail("stale or invalid choice")
        m = moves[arg]
        if "development" in s and m[0] in ("development-buy","development-play"):
            development_play(s,m,ask,campaign,extras,previous_routes)
        elif progress and m[0] in ("progress-play","progress-barter"):
            progress_step(s,arg,city)
            advance_progress(s,extras,city,goal,previous_routes)
        elif m[0] == "chase":
            chase_robber(s,m,city)
            advance_progress(s,extras,city,goal,previous_routes)
        elif m[0] == "displace":
            displace_knight(s,m,city)
            advance_progress(s,extras,city,goal,previous_routes)
        elif progress and m[0] == "wait":
            s["progressEnd"] = True
            advance_progress(s,extras,city,goal,previous_routes)
        else:
            apply_move(s,m,resolve,extras,city,goal,previous_routes)
    else:
        fail("wrong phase")
    if "market" in s:
        set_limits(s,city)
        market = s["market"]
        market["rev"] += 1
        if op != "market":
            market["offer"] = None
            if before_turn != s["turn"]:
                market["used"], market["sent"] = [],0
                if classic(s):
                    market["proposed"] = [0]*len(s["score"])
            if rules:
                market["closed"] = closed_ports(s,rules)
            market["rates"] = port_rates(s,market,city)
        if classic(s):
            market["supply"] = bank_shows(s)
        if rules:
            note_rules(s)
    if extras or city != None or "market" in s:
        check_resources(s)
    if city != None:
        check_city(s)
    if progress:
        check_progress(s)
    if s["die"] and not s.get("progressPhase"):
        s["menu"] = menu(s,ask,campaign,extras,city)
    if type(s["goal"]) != "int" or s["goal"] != goal or s.get("untilWon") != race:
        fail("changed victory goal")
    return s

def magnitude(n):
    return max(n,-n)
