package standard

import (
	"fmt"
	"strings"
	"testing"
)

// specscore:verifies feature/local-match#ac:classic
func TestStartingCardNames(t *testing.T) {
	names := model(t, "starting-names")[3:]
	if len(names) != 8 {
		t.Fatal(len(names))
	}
	for _, row := range names {
		var classic, accepted bool
		var name string
		if _, err := fmt.Sscan(row, &classic, &name, &accepted); err != nil {
			t.Fatal(err)
		}
		option := `{"startingCards":"` + name + `"}`
		if classic {
			option = `{"startingCards":"` + name + `","classic":True}`
		}
		err := startingCards(t, fmt.Sprintf(`play(None,"start",profile("standard")+[%s],yes,None,None)`, option))
		if (err == nil) != accepted {
			t.Fatal(row, err)
		}
	}
}

// specscore:verifies feature/local-match#ac:classic
func TestBothStartingCards(t *testing.T) {
	const script = `
def check():
    for mode in ["standard","expansion"]:
        for iron in [False,True]:
            old = placed(mode,False,iron,None)
            ext,city = packs(False,iron),selected_city()
            s = play(None,"start",profile(mode)+[dict({"startingCards":"both","classic":True},**({"ironPort":0} if iron else {}))],yes,None,None,ext,city)
            if s["bank"][1:] != [[1,1,1,int(iron),1,1]]*3 or s["startingCards"] != "both":
                fail("wrong first hands",mode,iron,s["bank"])
            for _ in range(12):
                play(s,"step",0,yes,None,None,ext,city)
            if s["bank"] != old["bank"]:
                fail("wrong hands after placement",mode,iron,s["bank"],old["bank"])
check()
`
	if err := startingCards(t, script); err != nil {
		t.Fatal(err)
	}
}

// specscore:verifies feature/local-match#ac:classic
func TestClassicStart(t *testing.T) {
	const script = `
def check():
    for mode,seventh in [("standard",None),("standard",{"development":list(range(25))}),("expansion",None)]:
        for choice in ["second","each","none"]:
            start = lambda options: play(None,"start",profile(mode,seventh)+[options],yes,None,None,[],selected_city())
            old,new = start({"startingCards":choice}),start({"startingCards":choice,"classic":True})
            if "classic" in old or classic(old) or not classic(new) or new["classic"] != True or new["startingCards"] != choice:
                fail("wrong classic marker",mode,choice)
            bonus = start({"startingCards":choice,"classic":True,"bonusCards":True})
            if [bonus_cards(g) for g in (old,new,bonus)] != [True,False,True] or "bonusCards" in old or "bonusCards" in new or bonus["bonusCards"] != True:
                fail("wrong bonus cards",mode,choice)
check()
`
	if err := startingCards(t, script); err != nil {
		t.Fatal(err)
	}
	for option, want := range map[string]string{
		`{"classic":True}`:                                             "bad starting cards",
		`{"startingCards":"second","classic":False}`:                   "bad classic rules",
		`{"startingCards":"second","classic":1}`:                       "bad classic rules",
		`{"startingCards":"second","classic":"yes"}`:                   "bad classic rules",
		`{"startingCards":"second","bonusCards":True}`:                 "bad bonus cards",
		`{"startingCards":"second","classic":True,"bonusCards":False}`: "bad bonus cards",
		`{"startingCards":"second","rules":"classic"}`:                 "bad start options",
	} {
		err := startingCards(t, fmt.Sprintf(`play(None,"start",profile("standard")+[%s],yes,None,None)`, option))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: %v", option, err)
		}
	}
}
