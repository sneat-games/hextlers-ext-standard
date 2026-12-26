-- specscore:formalizes feature/local-match#req:turn
def enabled (exp combat farm : Bool) (k : String) : Bool :=
  match k with
  | "wait" | "trade" | "road" | "settle" | "city" => true
  | "metropolis" => exp
  | "recruit" | "promote" => exp || combat
  | "move" | "attack" | "remove" | "capture" | "defeat" => combat
  | "farm" => farm
  | _ => false

inductive Decision where | allowed | spent | disabled | blocked | short
  deriving DecidableEq

def name : Decision → String
  | .allowed => "allowed" | .spent => "spent" | .disabled => "disabled"
  | .blocked => "blocked" | .short => "short"

def step (openSlot mode clear funded : Bool) : Decision :=
  if !openSlot then .spent else if !mode then .disabled else
  if !clear then .blocked else if !funded then .short else .allowed

theorem success (s m c f : Bool) :
    step s m c f = .allowed ↔ s ∧ m ∧ c ∧ f := by
  cases s <;> cases m <;> cases c <;> cases f <;> simp [step]

def nextSlot (s m c f : Bool) := s && step s m c f != .allowed

theorem rejection (s m c f : Bool) :
    step s m c f ≠ .allowed → nextSlot s m c f = s := by
  cases s <;> cases m <;> cases c <;> cases f <;> simp [nextSlot, step]

theorem once (s m c f : Bool) :
    step s m c f = .allowed → step (nextSlot s m c f) m c f = .spent := by
  cases s <;> cases m <;> cases c <;> cases f <;> simp [nextSlot, step]

#print axioms success
#print axioms rejection
#print axioms once

def harvest (wood ore ranks die : Nat) : Nat × Nat :=
  (wood + 1 + (if die ≤ 3 then 1 else 0),
   ore + 1 + (if die > 3 then 1 else 0) + (if die = 6 then ranks else 0))

-- specscore:formalizes feature/local-match#req:roster
-- Lean uses one entry per seat. Starlark reserves a leading zero for vacancy.
def winner (turn : Nat) (scores : List Nat) : Nat :=
  let high := scores.foldl max 0
  let alive := scores.filter (· > 0)
  if turn < 24 * scores.length ∧ high < 7 ∧ alive.length > 1 then 0
  else
    let leaders := (List.range scores.length).filter fun i => scores[i]? == some high
    match leaders with
    | [i] => i + 1
    | _ => scores.length + 1

theorem bounded (turn : Nat) (scores : List Nat) (h : turn ≥ 24 * scores.length) :
    winner turn scores ≠ 0 := by
  unfold winner
  dsimp
  split
  · omega
  · split <;> omega

def successor (scores : List Nat) (seat : Nat) : Nat :=
  let order := scores.drop seat ++ scores.take seat
  (seat + order.findIdx (· > 0)) % scores.length + 1

def eliminated (before after : List Nat) : List Nat :=
  ((before.zip after).zipIdx.filterMap fun ((old,now),i) =>
    if old > 0 ∧ now = 0 then some (i+1) else none)

def openings := [[22,1],[31,2],[14,3],[39,4]]
def initialRoads := [[17,22,1],[31,36,2],[9,14,3],[39,44,4]]

def showRoster : IO Unit := do
  for n in [2,3,4] do
    IO.println (openings.take n)
    IO.println (initialRoads.take n)
    -- Distinguish an eliminated seat, two live ranks, and the win threshold.
    for mask in [1:4^n] do
      let scores := (List.range n).map fun i => [0,1,5,7][mask / 4^i % 4]!
      let next := (List.range n).map fun i => successor scores (i+1)
      let removed := eliminated (List.replicate n 1) scores
      IO.println s!"{scores} {winner (24*n-1) scores} {winner (24*n) scores} {next} {removed}"

def cost (k : String) : Nat × Nat :=
  match k with
  | "trade" => (2,0)
  | "road" => (1,0)
  | "settle" => (2,1)
  | "city" => (1,3)
  | "metropolis" => (2,4)
  | "recruit" => (1,1)
  | "promote" => (0,2)
  | _ => (0,0)

def kinds := ["wait","trade","road","settle","city","metropolis","recruit","promote",
              "move","attack","remove","capture","defeat"]

-- specscore:formalizes feature/local-match#req:intersections
abbrev Point := Int × Int

-- Enumerate each row of pointy hexagons from west to east.
def terrain : List (List Point) :=
  let axis : List Int := [-2,-1,0,1,2]
  axis.flatMap fun r =>
    (axis.filter fun q => (q+r).natAbs ≤ 2).map fun q =>
      let x := 2*q+r
      let y := 3*r
      [(x,y-2),(x+1,y-1),(x+1,y+1),(x,y+2),(x-1,y+1),(x-1,y-1)]

def rowOrder (a b : Point) : Bool :=
  a.2 < b.2 || (a.2 == b.2 && a.1 ≤ b.1)

def sides (tile : List Nat) : List (Nat × Nat) :=
  (tile.zip (tile.drop 1 ++ tile.take 1)).map fun (a,b) => (min a b, max a b)

def vertices := terrain.flatten.eraseDups.mergeSort rowOrder
def tiles := terrain.map (fun tile => tile.map (fun corner => vertices.idxOf corner))
def edges := (tiles.flatMap sides).eraseDups.mergeSort fun a b =>
  a.1 < b.1 || (a.1 == b.1 && a.2 ≤ b.2)

def showMap : IO Unit := do
  IO.println (vertices.map fun (x,y) => [x,y])
  IO.println tiles
  IO.println (edges.map fun (a,b) => [a,b])
  IO.println (openings.take 2)
  IO.println (initialRoads.take 2)

-- specscore:formalizes feature/local-match#req:production
def terrainEntry (i : Nat) : List Nat := [i % 2, 1 + (min i (18-i)) % 6]

-- A corner contributes its seat only for a habitation. Presence, not the
-- number or level of homes, determines the tile credit for that seat.
def tileCredit (die pip seat : Nat) (corners : List (Nat × Nat)) : Nat :=
  if die = pip ∧ corners.any (fun (owner,base) => owner == seat && base > 0) then 1 else 0

-- specscore:formalizes feature/local-match#req:extras
def affordable (bank price : List Nat) : Bool :=
  bank.length == price.length && (bank.zip price).all (fun (n,cost) => n >= cost)

def showProduction : IO Unit := do
  IO.println ((List.range 19).map terrainEntry)
  -- Each corner is vacant, has a bare knight, or has one of two rotating home owners.
  for n in [2,3,4] do
    for mask in [:729] do
      let corners := (List.range 6).map fun i =>
        let home := mask / 3^i % 3
        if home == 0 then (if i % 2 == 0 then 0 else 1 + i % n,0)
        else (1 + (i+home-1) % n,1 + i % 3)
      for die in [1,2] do
        let credits := (List.range n).map fun i => tileCredit die 1 (i+1) corners
        IO.println s!"{n} {mask} {die} {credits}"
  let bits := fun (n : Nat) => (List.range 4).map (fun i => n / 2^i % 2)
  for bank in [:16] do
    for price in [:16] do
      IO.println s!"{bank} {price} {affordable (bits bank) (bits price)}"

-- specscore:formalizes feature/local-match#req:spacing
def spaced (homes : List Nat) (v : Nat) : Bool :=
  !homes.contains v && !edges.any (fun (a,b) =>
    (a == v && homes.contains b) || (b == v && homes.contains a))

-- specscore:formalizes feature/local-match#req:placement
def siteOrder (resources : List Nat) : List Nat :=
  let weights := (List.range vertices.length).map fun v =>
    let adjacent := (tiles.zip resources).filterMap fun (tile,r) =>
      if tile.contains v then some r else none
    let weight := 4 * adjacent.length + (if adjacent.contains 3 then 2 else 0)
                   + (if adjacent.contains 2 then 1 else 0)
    (v,weight)
  (weights.mergeSort fun a b => a.2 > b.2 || (a.2 == b.2 && a.1 ≤ b.1)).map Prod.fst

def incident (v : Nat) (used : List (Nat × Nat)) :=
  edges.filter fun e => (e.1 == v || e.2 == v) && !used.contains e

def showPlacement : IO Unit := do
  -- Compare ordinary terrain and a synthetic overlay supplied by the test.
  for overlay in [false,true] do
    let resources := (List.range 19).map fun i =>
      if overlay && i == 7 then 2 else if overlay && i == 3 then 3 else i % 2
    let order := siteOrder resources
    for n in [2,3,4] do
      for mode in ["standard","expansion"] do
        for last in [false,true] do
          let seats := (List.range n).map (· + 1)
          let mut homes : List Nat := []
          let mut used : List (Nat × Nat) := []
          for (seat,i) in (seats ++ seats.reverse).zipIdx do
            let kind := if i ≥ n ∧ mode = "expansion" then "city" else "settle"
            let options := order.filter (spaced homes)
            IO.println s!"{2*i+1} {seat} {kind} {options}"
            let v := if last then options.getLast! else options.head!
            homes := v :: homes
            let roads := incident v used
            let pairs := roads.map fun (a,b) => [a,b]
            IO.println s!"{2*i+2} {seat} road {pairs}"
            used := (if last then roads.getLast! else roads.head!) :: used

-- specscore:formalizes feature/local-match#req:city-economy
def usesCity (mode : String) (placed : Bool) : Bool :=
  mode == "expansion" && placed

def improvement (kind : String) (track level : Nat) : Bool :=
  kind == "improve" && track < 3 && level > 0 && level ≤ 5

-- Eligibility and prices are computed by the selected development provider.
-- Only its well-formed offers with unanimous permission spend a turn.
def admitted (cityOffer cityPermit farmPermit ironPermit : Bool) : Bool :=
  cityOffer && cityPermit && farmPermit && ironPermit

def showCity : IO Unit := do
  let flags := [false,true]
  for mode in ["standard","expansion"] do
    for placed in flags do
      IO.println (usesCity mode placed)
  for kind in ["improve","metropolis"] do
    for track in [:4] do
      for level in [:7] do
        IO.println (improvement kind track level)
  for offer in flags do
    for city in flags do
      for farm in flags do
        for iron in flags do
          IO.println (admitted offer city farm iron)

-- specscore:formalizes feature/local-match#req:timing
-- One CLI slot admits one command. A placed player can submit another
-- command after a successful nonterminal operation without rolling again.
inductive Phase where | placement | before | roll | action | finish

def seconds (phase : Phase) (accepted terminal : Bool) : Nat :=
  if !accepted || terminal then 0 else
  match phase with
  | .before => 5
  | .roll => 60
  | .action => 10
  | .placement | .finish => 0

theorem bonusOnlyOnSuccess (ok done : Bool) :
    seconds .action ok done = 10 ↔ ok ∧ ¬ done := by
  cases ok <;> cases done <;> decide

theorem noBonusOnExit : seconds .finish true false = 0 := by decide

def outcome (turn : Nat) (scores : List Nat) (ended : Bool) : Nat :=
  winner (if ended then turn else 0) scores

theorem boundedEnd (turn : Nat) (scores : List Nat) (h : turn ≥ 24 * scores.length) :
    outcome turn scores true ≠ 0 := bounded turn scores h

-- specscore:formalizes feature/local-match#req:timber
def timberChoice (count wood : Nat) : Nat × Bool :=
  (seconds .before (count == 1) false, count == 1 && wood < 2)

theorem privateWood (count a b : Nat) :
    (timberChoice count a).1 = (timberChoice count b).1 := rfl

def useTimber (count wood : Nat) (spend : Bool) : Nat × Nat :=
  if spend && (timberChoice count wood).2 then (0,wood+2) else (count,wood)

-- specscore:formalizes feature/local-match#req:maneuver
def canAct (kind : String) (moved recruited : Bool) : Bool :=
  match kind with
  | "move" | "attack" | "capture" | "defeat" => !(moved || recruited)
  | _ => true

theorem cannotMoveThenAttack (recruited : Bool) :
    canAct "attack" true recruited = false := by cases recruited <;> decide

theorem positiveSerial (n : Nat) : n + 1 > n ∧ n + 1 ≠ 0 := by omega

def showTurns : IO Unit := do
  let flags := [false,true]
  IO.println [seconds .before true false,seconds .roll true false,seconds .action true false]
  for count in [:2] do
    for wood in [:4] do
      let (time,canPlay) := timberChoice count wood
      let (kept,banked) := useTimber count wood false
      let (spent,updated) := useTimber count wood true
      IO.println [time,if canPlay then 1 else 0,kept,banked,spent,updated]
  for kind in ["move","attack","capture","defeat","remove","recruit","wait"] do
    for moved in flags do
      for recruited in flags do
        IO.println (canAct kind moved recruited)
  for n in [2,3,4] do
    for high in [1,5,7] do
      for other in [0,1,5] do
        let scores := high :: List.replicate (n-1) other
        for t in [1,24*n] do
          for ended in flags do
            IO.println (outcome t scores ended)

def main (args : List String) : IO Unit := do
  if args == ["turns"] then
    return ← showTurns
  if args == ["city"] then
    return ← showCity
  if args == ["placement"] then
    return ← showPlacement
  if args == ["roster"] then
    return ← showRoster
  if args == ["production"] then
    return ← showProduction
  if args == ["map"] then
    return ← showMap
  let bs := [true,false]
  if args == ["economy"] then
    for k in kinds do
      IO.println s!"{k} {(cost k).1} {(cost k).2}"
    for ranks in [:49] do
      for die in [1:7] do
        let pair := harvest 0 0 ranks die
        IO.println s!"{ranks} {die} {pair.1} {pair.2}"
    for t in [1,47,48] do
      for a in [:9] do
        for b in [:9] do
          IO.println s!"{t} {a} {b} {winner t [a,b]}"
    return
  for farm in bs do
    for exp in bs do
      for combat in bs do
        for k in kinds ++ ["farm"] do
          for c in bs do
            for f in bs do
              let key := String.intercalate " " [if exp then "expansion" else "standard",
                if combat then "on" else "off", if farm then "on" else "off", k, if c then "clear" else "blocked",
                if f then "funded" else "short"]
              for s in bs do
                let m := enabled exp combat farm k
                let d := name (step s m c f)
                let ev := if d == "allowed" then "|local-match#req:turn turn.played " ++ key else ""
                let slot := if s then "ready" else "spent"
                let after := if nextSlot s m c f then "ready" else "spent"
                IO.println s!"{key} {slot}|{d}|{after}{ev}"
