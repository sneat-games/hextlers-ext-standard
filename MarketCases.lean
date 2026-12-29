import Standard
import Lean.Data.Json

-- Differential inputs run outside the pinned rule file. No vectors are
-- compiled into the game.
#print axioms Market.priority
#print axioms Market.fewerCards
#print axioms Market.conservation
#print axioms Market.stale
#print axioms Market.once
#print axioms Market.noOffer
#print axioms Market.noAssent
#print axioms Market.usedPartner
#print axioms Market.offerCeiling
#print axioms Market.inviteCeiling
#print axioms Market.expiry
#print axioms Market.closedRates

namespace Market
open Lean

def cmd (r : Nat) (c : Command) :=
  let build := fun (name : String) (args : List Json) => toJson ([toJson name,toJson r] ++ args)
  match c with
  | .bank t => build "bank" [toJson t.1,toJson t.2]
  | .invite t ps g n => build "offer" [toJson t.1,toJson t.2,toJson ps,toJson (g,n)]
  | .send t ps => build "offer" [toJson t.1,toJson t.2,toJson ps]
  | .reply p t => build "reply" [toJson p,toJson t.1,toJson t.2]
  | .pass p => build "pass" [toJson p]
  | .accept p => build "accept" [toJson p]
  | .cancel => build "cancel" []

def snapshot (s : State) : Json :=
  let offer := match s.offer with
    | none => Json.null
    | some o =>
      let replies := Json.mkObj (o.replies.map fun (p,t) => (toString p,toJson t))
      Json.mkObj <| (o.flex.toList.map (fun x => ("flex",toJson x))) ++ [("give",toJson o.terms.1),("take",toJson o.terms.2),
        ("peers",toJson o.peers),("replies",replies)]
  toJson [toJson s.rev,toJson s.sent,toJson s.used,offer,toJson s.hands]

def output (row : List Json) : IO Unit := IO.println (toJson row).compress

def run (s : State) (c : Command) (old := false) : IO State := do
  let r := if old then s.rev - 1 else s.rev
  let next := submit s r c
  output [toJson "trade",cmd r c,toJson next.isSome,snapshot (next.getD s)]
  return next.getD s

def initial (h : List Home) : IO State := do
  let enabled := kinds true true
  let s : State := {
    rev := 13, active := 1, trading := true, living := [1,2,3], enabled,
    prices := rates 1 enabled h (ports true),
    hands := [[],[5,4,0,1,2,2,1,0,1],[0,2,2,1,1,1,0,1,1],[2,1,1,2,1,1,1,1,0]] }
  output [toJson "start",toJson (h.map fun (v,p,l) => [v,p,l]),toJson s.prices,snapshot s]
  return s

def units (i n : Nat) := (List.range 9).map fun j => if i == j then n else 0

def cases : IO Unit := do
  for farm in [false,true] do
    for iron in [false,true] do
      for city in [false,true] do
        let enabled := kinds iron city
        let coast := ports iron
        let flat := coast.map fun (a,b,k) => [Int.ofNat a,Int.ofNat b,k]
        output [toJson "ports",toJson farm,toJson iron,toJson city,toJson enabled,toJson flat]
        for (a,b,_) in coast do
          for v in [a,b] do
            for owner in [1,2] do
              for level in [:4] do
                let h := [(v,owner,level)]
                output [toJson "rate",toJson [v,owner,level],toJson (rates 1 enabled h coast)]
                output [toJson "closed",toJson [v,owner,level],toJson (rates 1 enabled h (openCoast true coast))]
  -- Base, generic, specialist and combined ownership. Each accepted
  -- command becomes the next input, even after a rejected command.
  for homes in [[],[(37,1,2)],[(6,1,1)],[(6,1,3),(37,1,2)]] do
    for count in [:6] do
      let s ← initial homes
      let t := (units 0 count,units 1 1)
      let after ← run s (.bank t)
      let _ ← run after (.bank t) true
  for (v,k) in [(15,4),(46,5)] do
    let s ← initial [(v,1,1)]
    let _ ← run s (.bank (units k 3,units 2 1))
    let _ ← run s (.bank (units k 2,units 2 1))
  let port ← initial [(6,1,1)]
  let _ ← run port (.bank (units 0 4,units 1 2))
  let _ ← initial []
  let empty := units 0 0
  let wood := units 0 1
  let stone := units 1 1
  let mixed := ([1,0,0,1,1,0,1,0,1],[0,1,1,0,0,1,0,1,0])
  let direct := (wood,stone)
  for (t,g,r) in [((empty,empty),0,0),((empty,stone),13,0),((wood,empty),0,100),
                  ((empty,stone),2,0),((wood,empty),0,2),(direct,1,1)] do
    let table ← initial []
    let _ ← run table (.invite t [2] g r)
  let s ← initial []
  let invited ← run s (.invite (empty,empty) [2,3] 1 1)
  let _ ← run invited (.accept 2)
  let _ ← run invited (.reply 2 (empty,stone))
  let agreed ← run invited (.reply 2 direct)
  let _ ← run agreed (.accept 2)
  let s ← initial []
  let request := (wood,units 7 2)
  let expensive := (units 0 6,stone)
  for t in [(empty,stone),(wood,empty),(wood,wood),(wood,units 1 100),
            ([1],stone),expensive,(units 2 1,stone)] do
    let _ ← run s (.send t [2])
  for t in [(units 0 4,units 8 2),([2,2,0,0,0,0,0,0,0],units 8 1)] do
    let _ ← run s (.bank t)
  for ps in [[],[0],[1],[2,2],[4]] do
    let _ ← run s (.send direct ps)
  let _ ← run s (.accept 2)
  let _ ← run s .cancel
  let s ← run s (.send request [2,3])
  let _ ← run s (.send direct [2])
  let _ ← run s (.bank (units 0 4,stone))
  let _ ← run s (.accept 2)
  let _ ← run s (.reply 2 request)
  let s ← run s (.reply 2 mixed)
  let _ ← run s (.reply 2 direct)
  let s ← run s (.reply 3 expensive)
  let _ ← run s (.accept 3)
  let _ ← run s (.accept 2) true
  let s ← run s (.accept 2)
  let _ ← run s (.accept 2)
  let _ ← run s (.send direct [2])
  let s ← run s (.send direct [3])
  let _ ← run s (.reply 2 direct)
  let s ← run s (.reply 3 direct)
  let s ← run s (.pass 3)
  let _ ← run s (.accept 3)
  let _ ← run s (.pass 3)
  let _ ← run s (.reply 3 direct)
  let s ← run s .cancel
  let s ← run s (.send direct [3])
  let s ← run s (.pass 3)
  let s ← run s .cancel
  let _ ← run s (.send direct [3])

#eval cases
end Market
