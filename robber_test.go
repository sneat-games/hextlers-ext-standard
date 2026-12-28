package standard

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

const robberFixture = suppliesFixture + `
def start_standard(count=4,choice=["center",0,-1],ext=[],combat="off"):
    return play(None,"start",["standard",combat,count,"place",10,choice,"robber"],yes,campaign,resolve,ext)

def fixture():
    # Three alternating buildings, one bare knight, no occupation at the other vertices.
    s = start_standard()
    s["opening"],s["score"] = 0,[0,1,2,1,1]
    a,b,c,_,e,_ = s["tiles"][0]
    s["sites"][a],s["sites"][b] = [1,1,[]],[4,0,[[1,1]]]
    s["sites"][c],s["sites"][e] = [2,2,[]],[3,1,[]]
    s["bank"] = [[],[0]*6,[0,2,0,0,1,0],[0,0,1,0,0,0],[4]+[0]*5]
    return s

def seven_on_board():
    s = fixture()
    command(s,"roll",[3,4])
    if s["p"] != 1 or s["progressPhase"] != "robber-seven" or s["robber"] != 9:
        fail("missing seven phase")
    return s

def several():
    s = seven_on_board()
    select(s,["progress-robber",0])
    if s["progressPhase"] != "robber-victim" or s["menu"] != [["progress-steal",2],["progress-steal",3]]:
        fail("wrong targets")
    return s

def blind():
    s = several()
    select(s,["progress-steal",2])
    if s["menu"] != [["progress-draw"]] or s["progressRandom"] != [3]:
        fail("wrong private draw")
    return s
`

// specscore:verifies feature/local-match#ac:robber
func TestRobberModel(t *testing.T) {
	compareFixture(t, "robber", robberFixture+`
def vectors():
    rows = []
    for iron in [False,True]:
        for i in range(19):
            s = start_standard(2,["random",i,-1],packs(False,iron))
            if not s["robberOnline"] or s["progressPhase"]:
                fail("wrong opening state")
            after_production_discard(s,None)
            rows.append("%s %s" % (s["robber"],[m[1] for m in s["menu"]]))
    for mask in range(16):
        for p in range(1,5):
            s = fixture()
            s["p"] = p
            s["bank"] = [[]]+[[(mask//(1<<i))%2]+[0]*5 for i in range(4)]
            s["die"] = 7
            after_production_discard(s,None)
            robber_step(s,0)
            rows.append("%s %s" % (robber_targets(s),s["progressPhase"] or "action"))
    s = fixture()
    s["die"],s["robber"] = 7,0
    for wood in range(4):
        for iron in range(4):
            for wool in range(4):
                for sample in range(wood+iron+wool):
                    s["bank"][1],s["bank"][2] = [0,1,0,0,0,0],[wood,0,0,iron,0,wool]
                    robber_draw(s,2)
                    bound = s["progressRandom"][0]
                    s["menu"] = robber_menu(s)
                    robber_step(s,[0,[sample]])
                    rows.append("%s %s" % (bound,s["bank"][1:3]))
    return rows
rows = vectors()
`, 38+64+288)
}

// specscore:verifies feature/local-match#ac:robber
// specscore:verifies feature/local-match#ac:discard
// specscore:verifies feature/local-match#ac:production
func TestRobberTurn(t *testing.T) {
	kernel, err := starlark.ExecFileOptions(&syntax.FileOptions{}, &starlark.Thread{}, "pack/standard.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	const trials = robberFixture + `
def original():
    s = play(None,"start",["standard","off",2,"place",10,["center",0,-1]],yes,None,None)
    for _ in range(8):
        command(s,"step",0)
    s["bank"] = [[],[0]*6,[0]*6]
    command(s,"roll",[1,6])
    if any([k in s for k in ["robber","robberOnline","progressPhase","progressRandom","robberVictim"]]) or s["menu"][0] != ["wait"]:
        fail("legacy replay changed")

def placed():
    for k,target in enumerate(TIPS):
        s = start_standard(2,["corner",k,-1],[],"on")
        if s["robber"] != target:
            fail("wrong corner")
    for kind in [0,1,2,4,5]:
        s = start_standard(2,["replace",0,kind])
        if s["robber"] != -1:
            fail("replacement tile blocked")
    s = start_standard(2,["corner",5,-1],[],"on")
    for _ in range(8):
        command(s,"step",0)
    if s["opening"] or s["robber"] != 18:
        fail("placement moved robber")
    command(s,"roll",[1,6])
    for _ in range(12):
        if s["discard"]:
            command(s,"step",0)
    if s["progressPhase"] != "robber-seven" or s["p"] != 1 or len(s["menu"]) != 18:
        fail("discard did not restore roller")
    target = [i for i,tile in enumerate(s["tiles"]) if i != 18 and any([s["sites"][v][0] == 2 for v in tile])][0]
    select(s,["progress-robber",target])
    if s["progressPhase"] != "robber-draw" or s["robberVictim"] != 2:
        fail("sole rival")
    command(s,"step",[0,[0]])
    command(s,"step",0)
    if s["p"] != 2 or s["robber"] != target or s["turn"] != 2 or s["die"]:
        fail("turn failed to rotate")

def no_victim():
    s = fixture()
    s["bank"][2],s["bank"][3] = [0]*6,[0]*6
    command(s,"roll",[6,1])
    select(s,["progress-robber",0])
    if s["progressPhase"] or s["menu"][0] != ["wait"] or s["robber"] != 0:
        fail("unnecessary theft or stuck turn")
    if s["bank"][4] != [4]+[0]*5 or s["bank"][1] != [0]*6:
        fail("bare knight was robbed")

def outcome():
    s = blind()
    command(s,"step",[0,[2]])
    if s["robber"] != 0 or s["progressPhase"] or "robberVictim" in s or "progressRandom" in s:
        fail("unfinished draw")
    if s["bank"] != [[],[0,0,0,0,1,0],[0,2,0,0,0,0],[0,0,1,0,0,0],[4]+[0]*5]:
        fail("wrong theft",s["bank"])
    if s["p"] != 1 or s["turn"] != 1 or s["die"] != 7 or s["menu"][0] != ["wait"]:
        fail("turn changed")
    command(s,"step",0)
    command(s,"roll",[3,4])
    if s["progressPhase"] != "robber-seven" or ["progress-robber",0] in s["menu"]:
        fail("can stay")
    select(s,["progress-robber",9])
    if s["robber"] != 9:
        fail("cannot move back to desert")

def repeated():
    s = fixture()
    a,_,c,_,e,_ = s["tiles"][0]
    s["sites"][a] = [2,1,[]]
    s["score"][3] = 0
    command(s,"roll",[5,2])
    select(s,["progress-robber",0])
    if s["robberVictim"] != 2 or s["progressRandom"] != [3]:
        fail("one target per seat")

def farm_bonus(s,i):
    if s["farms"][i]:
        s["bank"][s["farms"][i]][s["terrain"][i][0]] += 1

def production(iron):
    ext = packs(True,iron)
    ext[0]["produce"] = farm_bonus
    s = start_standard(2,["random",0,-1] if iron else ["center",0,-1],ext)
    s["opening"],s["score"] = 0,[0,1,2]
    s["sites"][s["tiles"][18][0]] = [1,1,[]]
    s["sites"][s["tiles"][0][0]] = [2,2,[]]
    s["farms"][0] = 2
    s["bank"] = [[],[0]*6,[5]+[0]*5]
    # The first seven in Iron World pays two iron plus Farm. The next
    # seven on the same board is blocked and has no discard obligation.
    play(s,"roll",[6,1],yes,None,None,ext)
    if iron:
        if s["bank"][2] != [5,0,0,3,0,0] or s["discard"] != 4 or s["progressPhase"]:
            fail("iron or prior discard")
        for _ in range(4):
            play(s,"step",0,yes,None,None,ext)
    if s["p"] != 1 or s["progressPhase"] != "robber-seven":
        fail("wrong roller")
    play(s,"step",s["menu"].index(["progress-robber",0]),yes,None,None,ext)
    bound = 4 if iron else 5
    if s["progressRandom"] != [bound]:
        fail("wrong post-discard bound")
    play(s,"step",[0,[bound-1]],yes,None,None,ext)
    play(s,"step",0,yes,None,None,ext)
    s["bank"] = [[],[0]*6,[0]*6]
    pair = [3,4] if iron else [3,5]
    harvest = [0]*6 if iron else [2,1,0,0,0,0]
    play(s,"roll",pair,yes,None,None,ext)
    if s["bank"][2] != harvest or s["discard"]:
        fail("blocked tile paid building or farm")
    if not iron:
        play(s,"step",0,yes,None,None,ext)
        play(s,"roll",[3,4],yes,None,None,ext)
    play(s,"step",s["menu"].index(["progress-robber",1]),yes,None,None,ext)
    if s["robber"] != 1 or s["progressPhase"]:
        fail("did not unblock original tile")
    play(s,"step",0,yes,None,None,ext)
    play(s,"roll",pair,yes,None,None,ext)
    want = [0,0,0,3,0,0] if iron else [7,2,0,0,0,0]
    if s["bank"][2] != want:
        fail("old tile still blocked",s["bank"],want)
`
	for script, want := range map[string]string{
		"original(); placed(); no_victim(); repeated(); outcome(); production(False); production(True)": "",
		`play(None,"start",["expansion","off",2,"place",10,["center",0,-1],"robber"],yes,None,None)`:    "robber profile requires Standard",
		`play(None,"start",["standard","off",2,"place",10,["center",0,-1],"wrong"],yes,None,None)`:      "progress requires placed expansion",
		`command(seven_on_board(),"roll",[3,4])`:                                                        "progress response required",
		`command(several(),"market",[])`:                                                                "progress response required",
		`s=seven_on_board(); s["menu"][0]=["progress-robber",9]; command(s,"step",0)`:                   "stale robber choice",
		`s=several(); s["menu"][1]=["progress-steal",4]; command(s,"step",1)`:                           "stale robber choice",
		`s=blind(); s["bank"][2][1]=1; command(s,"step",[0,[0]])`:                                       "invalid robber phase",
		`s=blind(); s["robberVictim"]=4; command(s,"step",[0,[0]])`:                                     "invalid robber phase",
		`s=seven_on_board(); s["progressRandom"]=[2]; command(s,"step",0)`:                              "stale robber choice",
		`s=seven_on_board(); s["roller"]=2; command(s,"step",0)`:                                        "stale robber choice",
		`command(seven_on_board(),"step",[0,[0]])`:                                                      "stale or invalid progress choice",
		`command(several(),"step",2)`:                                                                   "stale or invalid progress choice",
		`command(blind(),"step",0)`:                                                                     "invalid progress samples",
		`command(blind(),"step",[0,[0,1]])`:                                                             "invalid progress samples",
		`command(blind(),"step",[0,[-1]])`:                                                              "invalid progress sample",
		`command(blind(),"step",[0,[3]])`:                                                               "invalid progress sample",
		`command(blind(),"step",[0,[True]])`:                                                            "invalid progress sample",
		`s=blind();command(s,"step",[0,[0]]);command(s,"step",[0,[0]])`:                                 "invalid command",
	} {
		th := &starlark.Thread{Name: "robber"}
		th.SetMaxExecutionSteps(2000000)
		_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "robber.star", trials+script, kernel)
		if (err != nil) != (want != "") || err != nil && !strings.Contains(err.Error(), want) {
			t.Fatalf("%s, expected %q, got %v", script, want, err)
		}
	}
}
