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

-- specscore:formalizes feature/local-match#req:victory
def victoryGoal (expansion : Bool) (requested : Option Nat) : Option Nat :=
  match requested with
  | none => some (if expansion then 13 else 10)
  | some g => if 4 ≤ g ∧ g ≤ 30 then some g else none

theorem goalBounds (expansion : Bool) (requested : Option Nat) (goal : Nat)
    (h : victoryGoal expansion requested = some goal) : 4 ≤ goal ∧ goal ≤ 30 := by
  cases requested with
  | none => cases expansion <;> simp [victoryGoal] at h <;> omega
  | some g =>
    simp [victoryGoal] at h
    omega

-- Lean uses one entry per seat. Starlark reserves a leading zero for vacancy.
-- specscore:formalizes feature/local-match#req:roster
-- specscore:formalizes feature/local-match#req:victory
def winner (turn : Nat) (scores : List Nat) (goal : Nat) : Nat :=
  let high := scores.foldl max 0
  let alive := scores.filter (· > 0)
  if turn < 24 * scores.length ∧ high < goal ∧ alive.length > 1 then 0
  else
    let leaders := (List.range scores.length).filter fun i => scores[i]? == some high
    match leaders with
    | [i] => i + 1
    | _ => scores.length + 1

theorem terminalReason (turn goal : Nat) (scores : List Nat)
    (h : winner turn scores goal ≠ 0) :
    goal ≤ scores.foldl max 0 ∨ turn ≥ 24 * scores.length ∨ (scores.filter (· > 0)).length ≤ 1 := by
  unfold winner at h
  dsimp at h
  split at h
  · contradiction
  · omega

theorem bounded (turn goal : Nat) (scores : List Nat) (h : turn ≥ 24 * scores.length) :
    winner turn scores goal ≠ 0 := by
  unfold winner
  dsimp
  split
  · omega
  · split <;> omega

-- specscore:formalizes feature/local-match#req:victory
-- Placed races have a nonempty board at every adjudication.
def raceWinner (scores : List Nat) (goal : Nat) : Nat :=
  let w := winner 0 scores goal
  if w = scores.length + 1 then 0 else w

theorem raceNoDraw (scores : List Nat) (goal : Nat) :
    raceWinner scores goal ≠ scores.length + 1 := by
  unfold raceWinner
  dsimp
  split <;> omega

theorem raceNeedsVictory (scores : List Nat) (goal : Nat)
    (live : (scores.filter (· > 0)).length > 1)
    (below : scores.foldl max 0 < goal) (n : 2 ≤ scores.length) :
    raceWinner scores goal = 0 := by
  have continuing : winner 0 scores goal = 0 := by
    apply Classical.byContradiction
    intro h
    have := terminalReason 0 goal scores h
    omega
  simp [raceWinner, continuing]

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
      let scores := (List.range n).map fun i => [0,1,5,10][mask / 4^i % 4]!
      let next := (List.range n).map fun i => successor scores (i+1)
      let removed := eliminated (List.replicate n 1) scores
      IO.println s!"{scores} {winner (24*n-1) scores 10} {winner (24*n) scores 10} {next} {removed}"

def cost (k : String) : Nat × Nat :=
  match k with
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

-- Resource credits only. The city provider counts the commodity income.
def buildingCredit (mode : String) (level : Nat) : Nat :=
  if level == 0 then 0 else if mode == "standard" && level == 2 then 2 else 1

def tileCredit (mode : String) (die pip seat : Nat) (corners : List (Nat × Nat)) : Nat :=
  if die != pip then 0 else
  let credits := (corners.map fun (owner,level) =>
    if owner == seat then buildingCredit mode level else 0).sum
  if mode == "fixture" then min credits 1 else credits

theorem anotherHome (mode : String) (pip seat level : Nat) (others : List (Nat × Nat))
    (h : mode ≠ "fixture") :
    tileCredit mode pip pip seat ((seat,level) :: others) =
      buildingCredit mode level + tileCredit mode pip pip seat others := by
  simp [tileCredit, h]

-- specscore:formalizes feature/local-match#req:extras
def affordable (bank price : List Nat) : Bool :=
  bank.length == price.length && (bank.zip price).all (fun (n,cost) => n >= cost)

-- specscore:formalizes feature/local-match#req:supplies
namespace Supplies
-- Resource slots are wood, stone, brick, iron, grain and wool.
def starter (iron : Bool) : List Nat := [1,1,1,if iron then 1 else 0,1,1]

-- A desert cannot be used as an index into a player's hand.
def field (iron : Bool) (i : Nat) : Option Nat :=
  if i == 9 then (if iron then some 3 else none)
  else if [4,5,11].contains i then some 2
  else if [2,12,15,18].contains i then some 4
  else if [8,14,16,17].contains i then some 5
  else if [1,3,13].contains i then some 1
  else some 0

theorem inventory (iron : Bool) :
    let fields := (List.range 19).map (field iron)
    [some 0, some 1, some 2, some 3, some 4, some 5, none].map (fun r => fields.count r) =
      [4,3,3,if iron then 1 else 0,4,4,if iron then 0 else 1] := by
  cases iron <;> decide

def price (iron : Bool) (k : String) : List Nat :=
  let metal := if iron then 1 else 0
  match k with
  | "road" => [1,0,1,0,0,0]
  | "settle" => [1,0,1,0,1,1]
  | "city" => [0,3,0,metal,2,0]
  | "recruit" => [0,1,0,metal,0,1]
  | "promote" => [0,1,0,0,0,1]
  | "farm" => [1,1,1,0,0,0]
  | _ => [(cost k).1,(cost k).2,0,0,0,0]

def showSupplies : IO Unit := do
  for farm in [false,true] do
    for iron in [false,true] do
      IO.println (starter iron)
      IO.println ((List.range 19).map fun i => ((field iron i).map Int.ofNat).getD (-1))
      for k in kinds ++ (if farm then ["farm"] else []) do
        let p := price iron k
        IO.println s!"{k} {p}"
        for i in [:6] do
          let less := p.set i (p[i]! - 1)
          IO.println (affordable less p)
end Supplies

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
        for mode in ["fixture","standard","expansion"] do
          let credits := (List.range n).map fun i => tileCredit mode die 1 (i+1) corners
          IO.println s!"{n} {mask} {die} {mode} {credits}"
  let bits := fun (n : Nat) => (List.range 4).map (fun i => n / 2^i % 2)
  for bank in [:16] do
    for price in [:16] do
      IO.println s!"{bank} {price} {affordable (bits bank) (bits price)}"

-- specscore:formalizes feature/local-match#req:spacing
def spaced (homes : List Nat) (v : Nat) : Bool :=
  !homes.contains v && !edges.any (fun (a,b) =>
    (a == v && homes.contains b) || (b == v && homes.contains a))

-- specscore:formalizes feature/local-match#req:placement
def openingResources (resources : List (Option Nat)) (v : Nat) : List Nat :=
  (tiles.zip resources).filterMap fun (tile,r) =>
    if tile.contains v then r else none

def siteOrder (resources : List (Option Nat)) : List Nat :=
  let weights := (List.range vertices.length).map fun v =>
    let adjacent := openingResources resources v
    let weight := 4 * adjacent.length + (if adjacent.contains 3 then 2 else 0)
                   + (if adjacent.contains 2 then 1 else 0)
    (v,weight)
  (weights.mergeSort fun a b => a.2 > b.2 || (a.2 == b.2 && a.1 ≤ b.1)).map Prod.fst

def incident (v : Nat) (used : List (Nat × Nat)) :=
  edges.filter fun e => (e.1 == v || e.2 == v) && !used.contains e

def remainingRoads (built lost : Nat) : Nat := 15 - (built + lost)

theorem roadLost (built lost : Nat) :
    remainingRoads (built+1) lost = remainingRoads built (lost+1) := by
  unfold remainingRoads
  omega

def openingGrant (roads : Nat) (adjacent : List Nat) :=
  (List.range 6).map fun kind => if roads == 2 then adjacent.count kind else 0

theorem openingBeforeSecondRoad (roads : Nat) (adjacent : List Nat) (h : roads < 2) :
    openingGrant roads adjacent = [0,0,0,0,0,0] := by
  have different : roads ≠ 2 := by omega
  simp [openingGrant, different]
  rfl

-- specscore:formalizes feature/local-match#req:starting-cards
namespace StartingCards
-- `both` is a start without a choice. It has no name in a start or a state.
inductive Choice where | both | second | each | nothing

def label : Choice → String
  | .both => "both" | .second => "second" | .each => "each" | .nothing => "none"

def eachResource : Choice → Bool
  | .both | .each => true
  | .second | .nothing => false

def secondHome : Choice → Bool
  | .both | .second => true
  | .each | .nothing => false

def empty : List Nat := [0,0,0,0,0,0]

def hand (choice : Choice) (iron : Bool) : List Nat :=
  if eachResource choice then Supplies.starter iron else empty

def grant (choice : Choice) (roads : Nat) (adjacent : List Nat) : List Nat :=
  if secondHome choice then openingGrant roads adjacent else empty

theorem recordedStartsUnchanged (iron : Bool) (roads : Nat) (adjacent : List Nat) :
    hand .both iron = Supplies.starter iron ∧ grant .both roads adjacent = openingGrant roads adjacent :=
  ⟨rfl, rfl⟩

theorem emptyHand (choice : Choice) (iron : Bool) (h : eachResource choice = false) :
    hand choice iron = empty := by
  simp [hand, h]

theorem nothingBeforeSecondRoad (choice : Choice) (roads : Nat) (adjacent : List Nat) (h : roads < 2) :
    grant choice roads adjacent = empty := by
  simp only [grant, openingBeforeSecondRoad roads adjacent h, empty, ite_self]

theorem noSecondHomeCards (choice : Choice) (roads : Nat) (adjacent : List Nat)
    (h : secondHome choice = false) : grant choice roads adjacent = empty := by
  simp [grant, h]

def showChoices : IO Unit := do
  for choice in [Choice.both,.second,.each,.nothing] do
    for iron in [false,true] do
      let resources := (List.range 19).map (Supplies.field iron)
      IO.println s!"{label choice} {hand choice iron}"
      for v in [:vertices.length] do
        let adjacent := openingResources resources v
        IO.println s!"{grant choice 1 adjacent} {grant choice 2 adjacent}"
end StartingCards

def showPlacement : IO Unit := do
  for iron in [false,true] do
    let resources := (List.range 19).map (Supplies.field iron)
    let order := siteOrder resources
    for v in [:vertices.length] do
      let grant := openingResources resources v
      IO.println (openingGrant 2 grant)
    for n in [2,3,4] do
      for mode in ["standard","expansion"] do
        for last in [false,true] do
          let seats := (List.range n).map (· + 1)
          let mut homes : List Nat := []
          let mut used : List (Nat × Nat) := []
          for (seat,i) in (seats ++ seats.reverse).zipIdx do
            let kind := if i ≥ n ∧ mode = "expansion" then "city" else "settle"
            let options := order.filter (spaced homes)
            let before := if i ≥ n then 1 else 0
            let v := if last then options.getLast! else options.head!
            let adjacent := openingResources resources v
            IO.println s!"{2*i+1} {seat} {kind} {options} {remainingRoads before 0} {openingGrant before adjacent}"
            homes := v :: homes
            let roads := incident v used
            let pairs := roads.map fun (a,b) => [a,b]
            IO.println s!"{2*i+2} {seat} road {pairs} {remainingRoads (before+1) 0} {openingGrant (before+1) adjacent}"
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

def outcome (turn : Nat) (scores : List Nat) (ended : Bool) (goal : Nat) : Nat :=
  winner (if ended then turn else 0) scores goal

theorem boundedEnd (turn goal : Nat) (scores : List Nat) (h : turn ≥ 24 * scores.length) :
    outcome turn scores true goal ≠ 0 := bounded turn goal scores h

def showGoals : IO Unit := do
  for expansion in [false,true] do
    for request in [none] ++ (List.range 32).map some do
      IO.println ((victoryGoal expansion request).getD 0)
  for goal in [4:31] do
    for n in [2,3,4] do
      for high in [goal-1,goal,goal+1] do
        for other in [0,1,high] do
          let scores := high :: List.replicate (n-1) other
          for ended in [false,true] do
            IO.println (outcome (24*n) scores ended goal)

-- specscore:formalizes feature/local-match#req:timber
def timberChoice (count wood : Nat) : Nat × Bool :=
  (seconds .before (count == 1) false, count == 1 && wood < 2)

theorem privateWood (count a b : Nat) :
    (timberChoice count a).1 = (timberChoice count b).1 := rfl

def useTimber (count wood : Nat) (spend : Bool) : Nat × Nat :=
  if spend && (timberChoice count wood).2 then (0,wood+2) else (count,wood)

-- specscore:formalizes feature/local-match#req:maneuver
def knightStep (active eligible linked emptySite : Bool) : Bool :=
  active && eligible && linked && emptySite

theorem cannotRepeatMove (active linked emptySite : Bool) :
    knightStep active false linked emptySite = false := by simp [knightStep]

theorem mustReachEmptySite (a e linked emptySite : Bool)
    (h : knightStep a e linked emptySite = true) : linked = true ∧ emptySite = true := by
  simp [knightStep] at h
  exact ⟨h.1.2, h.2⟩

def canAct (kind : String) (moved recruited : Bool) : Bool :=
  match kind with
  | "move" | "attack" | "capture" | "defeat" | "chase" => !(moved || recruited)
  | _ => true

theorem cannotMoveThenAttack (recruited : Bool) :
    canAct "attack" true recruited = false := by cases recruited <;> decide

theorem positiveSerial (n : Nat) : n + 1 > n ∧ n + 1 ≠ 0 := by omega

-- specscore:formalizes feature/local-match#req:knight-places
def canRecruit (combat home reached : Bool) (knights : Nat) : Bool :=
  !home && reached && (combat || knights == 0)

def canSettleOver (combat : Bool) (knights : Nat) : Bool :=
  knights ≤ (if combat then 1 else 0)

theorem neverRecruitAtHome (combat reached : Bool) (knights : Nat) :
    canRecruit combat true reached knights = false := by simp [canRecruit]

-- Without Conquestor neither a recruit nor a new home puts a knight inside.
theorem homesStayEmpty (knights : Nat) (h : canSettleOver false knights = true) :
    knights = 0 := by
  simp [canSettleOver] at h
  exact h

theorem settlementFits (combat : Bool) (knights : Nat)
    (h : canSettleOver combat knights = true) : knights ≤ 1 := by
  cases combat <;> simp [canSettleOver] at h <;> omega

def showPlaces : IO Unit := do
  for combat in [false,true] do
    for knights in [:4] do
      IO.println (canSettleOver combat knights)
      for home in [false,true] do
        for reached in [false,true] do
          IO.println (canRecruit combat home reached knights)

-- specscore:formalizes feature/local-match#req:chase
def canChase (home beside rested ready : Bool) : Bool := !home && beside && rested && ready

theorem neverChaseFromHome (beside rested ready : Bool) :
    canChase true beside rested ready = false := by simp [canChase]

theorem noChaseAfterReadying (home beside ready : Bool) :
    canChase home beside false ready = false := by simp [canChase]

theorem chaseSpendsKnight (home beside rested : Bool) :
    canChase home beside rested false = false := by simp [canChase]

def showChases : IO Unit := do
  for home in [false,true] do
    for beside in [false,true] do
      for rested in [false,true] do
        for ready in [false,true] do
          IO.println (canChase home beside rested ready)

def showTurns : IO Unit := do
  let flags := [false,true]
  IO.println [seconds .before true false,seconds .roll true false,seconds .action true false]
  for count in [:2] do
    for wood in [:4] do
      let (time,canPlay) := timberChoice count wood
      let (kept,banked) := useTimber count wood false
      let (spent,updated) := useTimber count wood true
      IO.println [time,if canPlay then 1 else 0,kept,banked,spent,updated]
  for kind in ["move","attack","capture","defeat","chase","remove","recruit","wait"] do
    for moved in flags do
      for recruited in flags do
        IO.println (canAct kind moved recruited)
  for n in [2,3,4] do
    for high in [1,5,10] do
      for other in [0,1,5] do
        let scores := high :: List.replicate (n-1) other
        for t in [1,24*n] do
          for ended in flags do
            IO.println (outcome t scores ended 10)

namespace Market
-- specscore:formalizes feature/local-match#req:ports
-- Display order differs from storage. Goods follow all six resource slots.
def kinds (iron city : Bool) : List Nat :=
  [0,2,1,4,5] ++ (if iron then [3] else []) ++ (if city then [6,7,8] else [])

abbrev Port := Nat × Nat × Int
abbrev Home := Nat × Nat × Nat

def ports (iron : Bool) : List Port :=
  [(6,10,0),(15,20,4),(32,37,-1),(46,50,5),(49,53,2),
   (43,47,1),(16,21,-1),(0,4,if iron then 3 else -1)]

def controls (homes : List Home) (p : Nat) (coast : List Port) (kind : Int) : Bool :=
  coast.any fun (a,b,k) => kind == k && homes.any fun (v,owner,level) =>
    owner == p && (v == a || v == b) && 1 <= level && level <= 3

def price (matching generic : Bool) : Nat :=
  if matching then 2 else if generic then 3 else 4

def rates (active : Nat) (enabled : List Nat) (homes : List Home) (coast : List Port) :=
  let hasPort := controls homes active coast
  (List.range 9).map fun i =>
    if enabled.contains i then price (hasPort i) (hasPort (-1)) else 0

-- specscore:formalizes feature/local-match#req:house-rules
-- A house rule can close every port. It cannot change a single price.
def openCoast (closed : Bool) (coast : List Port) : List Port :=
  if closed then [] else coast

theorem closedRates (active : Nat) (enabled : List Nat) (homes : List Home) (coast : List Port) :
    rates active enabled homes (openCoast true coast) =
      (List.range 9).map fun i => if enabled.contains i then 4 else 0 := rfl

theorem priority (generic : Bool) : price true generic = 2 := rfl
theorem fewerCards (matching generic : Bool) : 1 < price matching generic := by
  cases matching <;> cases generic <;> decide

-- specscore:formalizes feature/local-match#req:market
abbrev Basket := List Nat
abbrev Terms := Basket × Basket

def basket (enabled : List Nat) (b : Basket) : Bool :=
  b.length == 9 && b.any (· > 0) &&
  b.zipIdx.all fun (n,i) => n <= 99 && (n == 0 || enabled.contains i)

def pairs (enabled : List Nat) (t : Terms) : Bool :=
  basket enabled t.1 && basket enabled t.2 &&
  (t.1.zip t.2).all fun (g,r) => g == 0 || r == 0

def bankLot (prices : List Nat) (t : Terms) : Bool :=
  let pay := t.1.zipIdx.filter (·.1 != 0)
  match pay, t.2.filter (· != 0) with
  | [(qty,i)], [count] => qty == (prices[i]?.getD 0) * count
  | _, _ => false

theorem bulkRate (quantity : Nat) :
    bankLot [4] ([4 * (quantity+1),0],[0,quantity+1]) = true := by
  simp [bankLot, List.zipIdx, show 4 * (quantity+1) ≠ 0 by omega]

def balance (held paid received : Nat) := held - paid + received

def adjust (hand give take : Basket) : Basket :=
  (hand.zip (give.zip take)).map fun (h,g,r) => balance h g r

theorem conservation (a b g r : Nat) (h : g ≤ a) (k : r ≤ b) :
    balance a g r + balance b r g = a + b := by unfold balance; omega

def flexible (enabled mine : Basket) (t : Terms) (g r : Nat) : Bool :=
  let side := fun (n : Nat) (b : Basket) =>
    if n == 0 then basket enabled b else n <= 99 && b == List.replicate 9 0
  let spare := (enabled.filter (fun i => t.2[i]?.getD 0 == 0)).map (fun i => mine[i]?.getD 0)
  (g + r > 0) && side g t.1 && side r t.2 && affordable mine t.1 &&
    spare.sum >= g && (r == 0 || enabled.any (fun i => t.1[i]?.getD 0 == 0))

structure Offer where
  terms : Terms
  flex : Option (Nat × Nat) := none
  peers : List Nat
  -- A missing entry is pending. A recorded none is a pass or withdrawal.
  replies : List (Nat × Option Terms) := []

structure State where
  rev : Nat
  active : Nat
  trading : Bool
  living : List Nat
  enabled : List Nat
  prices : List Nat
  hands : List Basket
  used : List Nat := []
  sent : Nat := 0
  offer : Option Offer := none

inductive Command where
  | bank (t : Terms)
  | invite (t : Terms) (seats : List Nat) (give take : Nat)
  | send (t : Terms) (seats : List Nat)
  | reply (p : Nat) (t : Terms)
  | pass (p : Nat)
  | accept (p : Nat)
  | cancel

def eligible (s : State) (p : Nat) : Bool :=
  p != 0 && p != s.active && s.living.contains p && !s.used.contains p

def commit (s : State) (p : Nat) (t : Terms) : State :=
  let after := s.hands.zipIdx.map fun (cards,i) =>
    if i == s.active then adjust cards t.1 t.2
    else if p != 0 && i == p then adjust cards t.2 t.1
    else cards
  {s with hands := after, used := if p == 0 then s.used else s.used ++ [p], offer := none}

def valid (s : State) (c : Command) : Option State := do
  let mine ← s.hands[s.active]?
  match s.offer, c with
  | none, .bank t =>
    guard (pairs s.enabled t && affordable mine t.1 && bankLot s.prices t)
    return commit s 0 t
  | none, .invite t ps g r =>
    guard (s.sent < 3 && !ps.isEmpty && ps.eraseDups == ps && ps.all (eligible s))
    guard (flexible s.enabled mine t g r)
    return {s with sent := s.sent + 1, offer := some {terms := t, peers := ps, flex := some (g,r)}}
  | none, .send t ps =>
    guard (s.sent < 3 && !ps.isEmpty && ps.eraseDups == ps && ps.all (eligible s))
    guard (pairs s.enabled t && affordable mine t.1)
    return {s with sent := s.sent + 1, offer := some {terms := t, peers := ps}}
  | some _, .cancel => return {s with offer := none}
  | some o, .reply p t =>
    guard (eligible s p && o.peers.contains p && (o.replies.lookup p).isNone)
    let theirs ← s.hands[p]?
    guard (pairs s.enabled t && affordable theirs t.2)
    return {s with offer := some {o with replies := (p,some t) :: o.replies}}
  | some o, .pass p =>
    guard (eligible s p && o.peers.contains p && o.replies.lookup p != some none)
    let rest := o.replies.filter (·.1 != p)
    return {s with offer := some {o with replies := (p,none) :: rest}}
  | some o, .accept p =>
    guard (eligible s p && o.peers.contains p)
    let t ← (o.replies.lookup p).join
    let theirs ← s.hands[p]?
    guard (affordable mine t.1 && affordable theirs t.2)
    return commit s p t
  | _, _ => none

-- Input s is a projection of a reachable table with the current port prices.
-- The host selects the actor and supplies the phase and provider consent.
def submit (s : State) (rev : Nat) (c : Command) : Option State :=
  if s.trading && s.active != 0 && s.living.contains s.active && s.rev == rev then
    (valid s c).map fun out => {out with rev := s.rev + 1}
  else none

def ordinary (s : State) (rotate : Bool) : State :=
  {s with rev := s.rev + 1, offer := none, sent := if rotate then 0 else s.sent,
          used := if rotate then [] else s.used}

theorem stale (s : State) (rev : Nat) (c : Command) (h : s.rev ≠ rev) :
    submit s rev c = none := by simp [submit, h]

theorem once (s out : State) (rev : Nat) (c : Command) (h : submit s rev c = some out) :
    submit out rev c = none := by
  apply stale
  unfold submit at h
  split at h
  · rename_i ok
    simp at ok
    cases e : valid s c <;> simp [e] at h
    subst out
    simp [ok.2]
  · contradiction

theorem noOffer (s : State) (rev p : Nat) (h : s.offer = none) :
    submit s rev (.accept p) = none := by
  cases e : s.hands[s.active]? <;> simp [submit, valid, h, e]

theorem noAssent (s : State) (o : Offer) (p : Nat) (openOffer : s.offer = some o)
    (h : (o.replies.lookup p).join = none) : valid s (.accept p) = none := by
  cases e : s.hands[s.active]? <;> simp [valid, openOffer, e, h, guard]

theorem usedPartner (s : State) (p : Nat) (h : p ∈ s.used) :
    eligible s p = false := by simp [eligible, h]

theorem offerCeiling (s : State) (t : Terms) (ps : List Nat) (h : 3 ≤ s.sent) :
    valid s (.send t ps) = none := by
  unfold valid
  cases s.hands[s.active]? <;> cases s.offer <;>
    simp [Nat.not_lt.mpr h, guard]

theorem inviteCeiling (s : State) (t : Terms) (ps : List Nat) (g r : Nat) (h : 3 ≤ s.sent) :
    valid s (.invite t ps g r) = none := by
  unfold valid
  cases s.hands[s.active]? <;> cases s.offer <;>
    simp [Nat.not_lt.mpr h, guard]

theorem expiry (s : State) (rotate : Bool) :
    (ordinary s rotate).offer = none := rfl

end Market

-- specscore:formalizes feature/local-match#req:dice
namespace Dice
def labels (iron : Bool) : List Nat :=
  [8,5,10, 9,11,2,6, 8,4,if iron then 7 else 0,11,3, 12,3,9,6, 4,10,5]

theorem productive (iron : Bool) :
    ((Supplies.starter iron).zipIdx.all fun (qty,r) =>
      let tokens := (labels iron).zipIdx.filterMap fun (n,i) =>
        if Supplies.field iron i == some r then some n else none
      qty == 0 || (if r == 3 then tokens == [7] else tokens.eraseDups.length ≥ 2)) = true := by
  cases iron <;> decide

def faces := [1,2,3,4,5,6]
def ways (total : Nat) : Nat :=
  (faces.flatMap fun w => faces.filter (fun r => w + r == total)).length

theorem odds :
    (List.range 11).map (fun i => ways (2+i)) = [1,2,3,4,5,6,5,4,3,2,1] := by decide

theorem noSeven : 7 ∉ labels false ∧ 7 ∉ (labels false).set 9 5 := by decide

theorem ironSeven : (labels true).count 7 = 1 ∧ (labels true)[9]! = 7 ∧ ways 7 = 6 := by decide

theorem centre : ways ((labels false)[9]!) = 0 ∧ ways ((labels true)[9]!) = 6 := by decide

def legal (cities : Bool) (dice : List Nat) : Bool :=
  dice.length == (if cities then 3 else 2) && dice.all (fun n => faces.contains n)

-- Retain the white face for active harvest. The red face combines with
-- white for production and reaches the event provider unchanged.
def result (cities : Bool) (dice : List Nat) : Option (List Nat) :=
  if legal cities dice then
    match dice with
    | [w,r] => some [w,w+r]
    | [w,r,e] => some [w,w+r,r,e]
    | _ => none
  else none

theorem eventDoesNotChangeTotal (w r e : Nat) (hw : w ∈ faces)
    (hr : r ∈ faces) (he : e ∈ faces) :
    result true [w,r,e] = some [w,w+r,r,e] ∧ result false [w,r] = some [w,w+r] := by
  simp [result, legal, hw, hr, he]

-- specscore:formalizes feature/local-match#req:timber
-- The city provider decides who qualifies. Standard checks that the
-- report names exactly the new cards in clockwise order.
def grants (p : Nat) (scores old cards : List Nat) : Option (List Nat) := do
  let n := scores.length - 1
  guard (cards.length == n+1 && cards.head? == some 0 && cards.all (· ≤ 1))
  let order := (List.range n).map (fun i => (p-1+i) % n + 1)
  let changed := order.filter fun i => old[i]? != cards[i]?
  guard (changed.all fun i => scores[i]?.getD 0 > 0 && cards[i]? == some 1)
  return changed

theorem oneSlot (p : Nat) (scores old cards seats : List Nat)
    (h : grants p scores old cards = some seats) : cards.all (· ≤ 1) = true := by
  cases e : cards.all (· ≤ 1) with
  | false =>
    simp [grants, guard, e] at h
    contradiction
  | true => rfl

def showRolls : IO Unit := do
  for iron in [false,true] do
    IO.println (labels iron)
    IO.println ((labels iron).map ways)
  for cities in [false,true] do
    for white in faces do
      for red in faces do
        for event in (if cities then faces else [0]) do
          let dice := [white,red] ++ (if cities then [event] else [])
          let resolved := (result cities dice).getD []
          let total := resolved[1]!
          let paid := (labels false).zipIdx.filterMap (fun (t,i) => if t == total then some i else none)
          let (wood,stone) := if total == 7 then (0,0) else harvest 0 0 2 resolved[0]!
          let income := fun (kind : Nat) =>
            (paid.filter (fun i => Supplies.field false i == some kind && tiles[i]!.contains 6)).length
          let credits := [wood+income 0,stone+income 1] ++ [2,3,4,5].map income
          IO.println s!"{dice} {resolved} {credits} {paid}"
  for p in [1,2,3] do
    for mask in [:8] do
      let cards := 0 :: (List.range 3).map fun i => mask / 2^i % 2
      IO.println ((grants p [0,1,1,1] [0,0,0,0] cards).getD [])

end Dice

-- specscore:formalizes feature/local-match#req:island
namespace Island

def tips := [0,2,7,11,16,18]
def resources : List Int := [0,1,2,4,5]

-- The host supplies the committed ordinal. Negative indices never wrap.
def target (iron : Bool) (policy : String) (ordinal resource : Int) : Option Nat :=
  if ordinal < 0 then none
  else if policy == "replace" then
    if !iron && ordinal == 0 && resources.contains resource then some 9 else none
  else if resource != -1 then none
  else if policy == "center" && ordinal == 0 then some 9
  else if policy == "corner" then tips[ordinal.toNat]?
  else if policy == "random" && ordinal < 19 then some ordinal.toNat
  else none

theorem noIronReplacement (n r : Int) : target true "replace" n r = none := by
  simp [target]

theorem randomRange (n : Int) (lo : 0 ≤ n) (hi : n < 19) :
    target false "random" n (-1) = some n.toNat := by
  simp [target, Int.not_lt.mpr lo, hi]

def swapAt [Inhabited α] (xs : List α) (a b : Nat) :=
  (xs.set a xs[b]!).set b xs[a]!

-- Recover neighbours geometrically, independently of the Starlark table.
def pairs := (List.range 19).flatMap fun i =>
  ((List.range 19).filter (i < ·)).map fun j => (i,j)

def neighbors := pairs.filter fun (i,j) =>
  (tiles[i]!.filter (tiles[j]!.contains ·)).length == 2

def safe (labels : List Nat) := neighbors.all fun (a,b) =>
  let x := labels[a]!
  let y := labels[b]!
  x != y && !([6,8].contains x && [6,8].contains y)

def repair (labels : List Nat) (pinned : Nat) : Option (List Nat) :=
  if safe labels then some labels else
  pairs.findSome? fun (a,b) =>
    let candidate := swapAt labels a b
    if a != pinned && b != pinned && safe candidate then some candidate else none

def showIslands : IO Unit := do
  for iron in [false,true] do
    let choices := (List.range 19).map (fun i => ("random",i,(-1 : Int))) ++
                   (List.range 6).map (fun i => ("corner",i,-1)) ++ [("center",0,-1)] ++
                   (if iron then [] else resources.map (fun r => ("replace",0,r)))
    for (policy,n,r) in choices do
      let some i := target iron policy n r | throw (IO.userError "missing target")
      let fields := (List.range 19).map (Supplies.field iron)
      let fields := swapAt (if r == -1 then fields else fields.set 9 (some r.toNat)) 9 i
      let base := if r == -1 then Dice.labels iron else (Dice.labels false).set 9 5
      let labels := swapAt base 9 i
      let some pips := repair labels i | throw (IO.userError "unrepairable board")
      IO.println (fields.map fun k => (k.map Int.ofNat).getD (-1))
      IO.println pips
      IO.println (pips.map Dice.ways)
      IO.println (siteOrder fields)

end Island

-- specscore:formalizes feature/local-match#req:discard
namespace Discard

def due (hand : List Nat) (limit : Nat) (alive : Bool) :=
  if alive && hand.sum > limit then hand.sum / 2 else 0

theorem safe (hand : List Nat) (limit : Nat) (alive : Bool) (h : hand.sum ≤ limit) :
    due hand limit alive = 0 := by
  simp [due, Nat.not_lt.mpr h]

theorem half (hand : List Nat) (limit : Nat) (h : limit < hand.sum) :
    hand.sum - due hand limit true = (hand.sum + 1) / 2 := by
  simp [due, h]
  omega

def menu (hand : List Nat) : List Nat :=
  let items := hand.zipIdx.filter fun (count,_) => count > 0
  let before := fun a b : Nat × Nat => decide (a.1 > b.1 ∨ (a.1 = b.1 ∧ a.2 ≤ b.2))
  (items.mergeSort before).map Prod.snd

def pay (hand : List Nat) (kind : Nat) : List Nat :=
  hand.modify kind (· - 1)

def queue (roller : Nat) (debts : List Nat) : List (List Nat) :=
  let seats := (List.range debts.length).map Nat.succ
  let order := seats.drop (roller-1) ++ seats.take (roller-1)
  order.filterMap fun p =>
    let remaining := debts[p-1]?.getD 0
    if remaining > 0 then some [p,remaining] else none

-- specscore:formalizes feature/local-match#req:production
-- Input levels describe one seat's buildings on the iron mountain.
-- The Farm provider determines whether a farm is linked to a surviving city.
def ironIncome (levels : List Nat) (linked : Bool) : Nat :=
  (levels.map fun level => min level 2).sum + (if linked then 1 else 0)

-- specscore:formalizes feature/local-match#req:discard
def ironDue (before limit : Nat) (levels : List Nat) (linked : Bool) :=
  due [before, ironIncome levels linked] limit true

theorem ironBeforeDebt : ironDue 7 7 [1] false = 4 := by decide

theorem farmBeforeDebt : ironDue 6 9 [2,1] false = 0 ∧ ironDue 6 9 [2,1] true = 5 := by decide

def showIronSeven : IO Unit := do
  for cities in [false,true] do
    for level in (if cities then [2,3] else [2]) do
      for limit in (if cities then [7,9] else [7]) do
        for farm in [false,true] do
          for target in [4,9] do
            for white in Dice.faces do
              let income := [ironIncome [level,1] farm, ironIncome [1] false]
              let debts := [ironDue (limit-3) limit [level,1] farm, ironDue 7 7 [1] false]
              IO.println s!"{target} {[white,7-white]} {income} {queue 2 debts}"

def examples : IO Unit := do
  for limit in [7,9,11,13] do
    for alive in [false,true] do
      for count in [:20] do
        IO.println (due [count] limit alive)
  for wood in [:4] do
    for iron in [:4] do
      for cloth in [:4] do
        let hand := [wood,0,0,iron,0,0,0,0,cloth]
        let choices := menu hand
        let after := choices.map (pay hand)
        IO.println s!"{choices} {after}"
  for n in [2,3,4] do
    for roller in [1:n+1] do
      for mask in [:2^n] do
        let debts := (List.range n).map fun i => if mask / 2^i % 2 = 1 then 4+i else 0
        IO.println (queue roller debts)

end Discard

-- specscore:formalizes feature/local-match#req:progress-turn
namespace ProgressTurn

inductive Phase where
  | before | roll | event | discard | robber | action | endResponse
  deriving DecidableEq

def phaseName : Phase → String
  | .before => "before"
  | .roll => "roll"
  | .event => "event"
  | .discard => "discard"
  | .robber => "robber"
  | .action => "action"
  | .endResponse => "end"

def openTurn (_eligible : Bool) : Phase := .before

def afterDebt (robbery : Bool) : Phase := if robbery then .robber else .action

def afterEvent (seven owes robbery : Bool) : Phase :=
  if !seven then .action else if owes then .discard else afterDebt robbery

def afterRoll (pending seven owes robbery : Bool) : Phase :=
  if pending then .event else afterEvent seven owes robbery

def afterEnd (overCap : Bool) : Phase := if overCap then .endResponse else .before

def afterCap : Phase := .before

def actionable (p : Phase) : Bool := p == .action

def effective (chosen : Option (Nat × Nat)) (white red event : Nat) : Nat × Nat × Nat :=
  match chosen with
  | none => (white, red, event)
  | some (w, r) => (w, r, event)

theorem beforeIsPublic (a b : Bool) : openTurn a = openTurn b := rfl

theorem eventFirst (seven owes robbery : Bool) :
    afterRoll true seven owes robbery = .event := rfl

theorem discardBeforeRobbery : afterEvent true true true = .discard := rfl

theorem noEarlyAction :
    !actionable .before && !actionable .roll && !actionable .event &&
      !actionable .discard && !actionable .robber && !actionable .endResponse := by decide

theorem preserveEvent (chosen : Option (Nat × Nat)) (white red event : Nat) :
    (effective chosen white red event).2.2 = event := by
  cases chosen with
  | none => rfl
  | some p => cases p; rfl

theorem enforceCap : afterEnd true = .endResponse ∧ afterCap = .before := by decide

def publishOutcome (pending : Bool) (scores : List Nat) (goal : Nat) : Nat :=
  if pending then 0 else winner 0 scores goal

theorem pendingHasNoWinner (scores : List Nat) (goal : Nat) :
    publishOutcome true scores goal = 0 := rfl

theorem queuedPointMayChangeWinner :
    publishOutcome false [3,13,12] 13 = 2 ∧ publishOutcome false [3,13,13] 13 = 4 := by decide

def examples : IO Unit := do
  for pending in [false, true] do
    for seven in [false, true] do
      for owes in (if seven then [false, true] else [false]) do
        for robbery in (if seven then [false, true] else [false]) do
          let first := afterRoll pending seven owes robbery
          let following := afterEvent seven owes robbery
          let debt := afterDebt (seven && robbery)
          IO.println s!"{phaseName first} {phaseName following} {phaseName debt} {phaseName .action}"
  IO.println s!"{phaseName (openTurn false)} {phaseName .roll} {phaseName (afterEnd true)} {phaseName afterCap}"
  for extraSeat in [[], [3]] do
    for laterPoint in [false, true] do
      let during := [3, 13, 12] ++ extraSeat
      let after := [3, 13, if laterPoint then 13 else 12] ++ extraSeat
      IO.println s!"{during} {publishOutcome true during 13}"
      IO.println s!"{after} {publishOutcome false after 13}"

end ProgressTurn

-- specscore:formalizes feature/local-match#req:robber
namespace Robber

def start (fields : List (Option Nat)) := fields.idxOf? none

def destinations (size : Nat) (old : Option Nat) : List Nat :=
  (List.range size).filter fun tile => some tile != old

theorem mustMove (size old : Nat) : old ∉ destinations size (some old) := by
  simp [destinations]

def payout (robber : Option Nat) (tile income : Nat) : Nat :=
  if some tile == robber then 0 else income

theorem blocked (tile income : Nat) : payout (some tile) tile income = 0 := by
  simp [payout]

theorem restored (old tile income : Nat) (h : old ≠ tile) :
    payout (some tile) old income = income := by
  simp [payout, h]

-- Hands are indexed from one, with a sentinel at zero. Enumerating seats
-- instead of corners gives each eligible neighbour exactly one menu entry.
def victims (actor : Nat) (scores : List Nat) (hands : List (List Nat))
    (corners : List (Nat × Nat)) : List Nat :=
  (List.range hands.length).filter fun p =>
    p > 0 && p != actor && scores[p]?.getD 0 > 0 && (hands[p]?.getD []).sum > 0 &&
      corners.any (fun (seat,level) => seat == p && level > 0)

theorem noSelf (p : Nat) (scores : List Nat) (hands : List (List Nat))
    (corners : List (Nat × Nat)) : p ∉ victims p scores hands corners := by
  simp [victims]

def phase (targets : List Nat) : String :=
  match targets with
  | [] => "action"
  | [_] => "robber-draw"
  | _ => "robber-victim"

-- Expand the multiset for the oracle only. The rule program instead
-- walks the six cumulative counts without allocating a list of cards.
def cards (hand : List Nat) : List Nat :=
  hand.zipIdx.flatMap fun (count,kind) => List.replicate count kind

def takeOne (receiver victim : List Nat) (sample : Nat) : Option (List (List Nat)) := do
  let k ← (cards victim)[sample]?
  guard (k < receiver.length)
  return [receiver.modify k (· + 1), victim.modify k (· - 1)]

theorem noSamplePastEnd (receiver victim : List Nat) (sample : Nat)
    (h : (cards victim).length ≤ sample) : takeOne receiver victim sample = none := by
  simp [takeOne, List.getElem?_eq_none h]

theorem weighted : cards [0,2,0,1,0,3] = [1,1,3,5,5,5] := by decide

def examples : IO Unit := do
  for i in [:19] do
    let fields := Island.swapAt ((List.range 19).map (Supplies.field false)) 9 i
    let pos := start fields
    IO.println s!"{(pos.map Int.ofNat).getD (-1)} {destinations 19 pos}"
  for i in [:19] do
    let fields := Island.swapAt ((List.range 19).map (Supplies.field true)) 9 i
    let pos := start fields
    IO.println s!"{(pos.map Int.ofNat).getD (-1)} {destinations 19 pos}"
  for mask in [:16] do
    for p in [1,2,3,4] do
      let hands := [[]] ++ (List.range 4).map (fun i => [mask / 2^i % 2])
      let targets := victims p [0,1,2,1,1] hands [(1,1),(4,0),(2,2),(0,0),(3,1),(0,0)]
      IO.println s!"{targets} {phase targets}"
  for wood in [:4] do
    for iron in [:4] do
      for wool in [:4] do
        let victim := [wood,0,0,iron,0,wool]
        for sample in [:victim.sum] do
          let some pair := takeOne [0,1,0,0,0,0] victim sample | throw (IO.userError "bad draw")
          IO.println s!"{victim.sum} {pair}"

end Robber

-- specscore:formalizes feature/local-match#req:dealt
-- An island dealt outside the game. The host supplies every tile and port.
namespace Dealt

def sites : List (Nat × Nat) :=
  [(16,21),(3,7),(1,4),(6,10),(20,26),(37,42),(49,53),(48,51),(38,43)]

def fields : List Int := [-1,0,0,0,0,1,1,1,2,2,2,4,4,4,4,5,5,5,5]
def numbers : List Nat := [0,2,3,3,4,4,5,5,6,6,8,8,9,9,10,10,11,11,12]
def payments : List Int := [-1,-1,-1,-1,0,1,2,4,5]

def legal (kinds : List Int) (labels : List Nat) (ports : List Int) : Bool :=
  kinds.mergeSort (· ≤ ·) == fields && labels.mergeSort (· ≤ ·) == numbers &&
  ports.mergeSort (· ≤ ·) == payments &&
  (kinds.zip labels).all (fun (k,n) => (k == -1) == (n == 0)) && Island.safe labels

abbrev Board := List (Option Nat) × List Nat × List Market.Port

def resolve (iron : Bool) (kinds : List Int) (labels : List Nat) (ports : List Int) : Option Board :=
  if !legal kinds labels ports then none else some
    (kinds.map (fun k => if k < 0 then (if iron then some 3 else none) else some k.toNat),
     labels.map (fun n => if n == 0 && iron then 7 else n),
     (sites.zip ports).map fun ((a,b),k) => (a,b,k))

-- No home can stand on two ports.
theorem disjointPorts : (sites.flatMap fun (a,b) => [a,b]).Nodup := by decide

theorem refusesIllegal (iron : Bool) (kinds : List Int) (labels : List Nat) (ports : List Int)
    (h : legal kinds labels ports = false) : resolve iron kinds labels ports = none := by
  simp [resolve, h]

def examples : List (List Int × List Nat × List Int) :=
  [([5,1,2,4,0,4,0,0,5,2,1,5,4,1,4,2,0,5,-1],[4,6,3,10,11,4,9,8,12,5,11,6,9,10,3,5,2,8,0],[-1,-1,4,-1,1,0,-1,2,5]),
   ([2,2,0,1,2,4,0,1,-1,4,4,0,1,5,4,0,5,5,5],[8,10,6,12,11,9,4,2,0,5,11,3,9,3,4,10,8,5,6],[-1,1,4,0,-1,-1,-1,5,2]),
   ([4,4,4,1,2,0,0,1,5,1,5,2,-1,0,2,4,0,5,5],[11,12,9,4,6,5,10,8,3,11,4,8,0,10,9,3,5,2,6],[-1,0,2,-1,1,-1,5,-1,4])]

def coastal (site : Nat × Nat) : Bool :=
  ((tiles.flatMap sides).filter (· == site)).length == 1

def showDealt : IO Unit := do
  IO.println (sites.all coastal)
  for (kinds,labels,ports) in examples do
    for iron in [false,true] do
      let some (land,pips,market) := resolve iron kinds labels ports | throw (IO.userError "illegal example")
      IO.println (land.map fun k => (k.map Int.ofNat).getD (-1))
      IO.println pips
      IO.println (pips.map Dice.ways)
      IO.println (siteOrder land)
      IO.println (market.map fun (a,b,k) => [Int.ofNat a,Int.ofNat b,k])
    -- Exchanging any two numbers is legal exactly when no tiles then clash.
    IO.println (Island.pairs.map fun (a,b) =>
      if (resolve false kinds (Island.swapAt labels a b) ports).isSome then 1 else 0)

end Dealt

namespace LongestRoute

abbrev Road := Nat × Nat
abbrev OwnedRoad := Nat × Nat × Nat

def high (values : List Nat) : Nat := values.foldl max 0

-- Specification by deletion: take one road, then consider every continuation
-- in the remaining graph. A rival site ends an arriving trail.
-- specscore:formalizes feature/local-match#req:longest-route
def extend (blocked : List Nat) : Nat → List Road → Nat → Nat
  | 0, _, _ => 0
  | fuel + 1, remaining, point =>
    if point ∈ blocked then 0 else
    high (remaining.filterMap fun (a,b) =>
      if point == a then some (1 + extend blocked fuel (remaining.erase (a,b)) b)
      else if point == b then some (1 + extend blocked fuel (remaining.erase (a,b)) a)
      else none)

def length (roads : List OwnedRoad) (sites : List Nat) (seat : Nat) : Nat :=
  let owned := roads.filterMap fun (a,b,p) => if p == seat then some (a,b) else none
  let blocked := (List.range sites.length).filter fun i => sites[i]! != 0 && sites[i]! != seat
  high (owned.flatMap fun (a,b) =>
    let remaining := owned.erase (a,b)
    [1 + extend blocked remaining.length remaining a, 1 + extend blocked remaining.length remaining b])

def holder (lengths : List Nat) (incumbent : Nat) : Nat :=
  let top := high lengths
  if top < 5 then 0
  else if lengths[incumbent]?.getD 0 = top then incumbent
  else match (List.range lengths.length).filter (fun p => lengths[p]! == top) with
  | [p] => p
  | _ => 0

theorem blockedEndsTrail (blocked : List Nat) (fuel : Nat) (roads : List Road) (point : Nat)
    (occupied : point ∈ blocked) : extend blocked fuel roads point = 0 := by
  cases fuel <;> simp [extend, occupied]

theorem incumbentKeepsQualifyingLead (lengths : List Nat) (incumbent : Nat)
    (qualifies : 5 ≤ high lengths) (leads : lengths[incumbent]?.getD 0 = high lengths) :
    holder lengths incumbent = incumbent := by
  simp [holder, Nat.not_lt_of_ge qualifies, leads]

def line (pieces : Nat) : List OwnedRoad := (List.range pieces).map fun i => (i,i+1,1)

def loops : List OwnedRoad :=
  line 5 ++ [(0,5,1),(5,6,1),(6,7,1),(7,8,1),(8,9,1),(9,10,1),(10,11,1),(6,11,1)]

theorem connectedLoopsUseTheirBridge : length loops (List.replicate 12 0) 1 = 13 := by decide

theorem vacantWithTiedSuccessors : holder [0,4,6,6] 1 = 0 := by decide

def examples : IO Unit := do
  let contested := [0,0,0,2,0,0,0,0,0,0,0,0]
  let empty := List.replicate 12 0
  for (roads,sites,seat) in [(line 6,empty,1),(line 6,contested,1),
      (line 4 ++ [(2,9,1)],empty,1),(line 5 ++ [(0,5,1),(2,9,1)],empty,1),
      (loops,empty,1),(loops,contested,1),([],empty,1),
      (line 6 ++ [(6,7,2),(7,8,2)],empty,2)] do
    IO.println (roads.map fun (a,b,p) => [a,b,p])
    IO.println sites
    IO.println s!"{seat} {length roads sites seat}"
  for a in [3:8] do
    for b in [3:8] do
      for c in [3:8] do
        for incumbent in [:4] do
          IO.println s!"{a} {b} {c} {incumbent} {holder [0,a,b,c] incumbent}"

end LongestRoute

def main (args : List String) : IO Unit := do
  if args == ["longest-route"] then
    return ← LongestRoute.examples
  if args == ["dealt"] then
    return ← Dealt.showDealt
  if args == ["robber"] then
    return ← Robber.examples
  if args == ["progress"] then
    return ← ProgressTurn.examples
  if args == ["iron-seven"] then
    return ← Discard.showIronSeven
  if args == ["islands"] then
    return ← Island.showIslands
  if args == ["discard"] then
    return ← Discard.examples
  if args == ["race"] then
    for goal in [4:31] do
      for n in [2,3,4] do
        for high in [goal-1,goal,goal+1] do
          for other in [0,1,high] do
            IO.println (raceWinner (high :: List.replicate (n-1) other) goal)
    return
  if args == ["goals"] then
    return ← showGoals
  if args == ["supplies"] then
    return ← Supplies.showSupplies
  if args == ["dice"] then
    return ← Dice.showRolls
  if args == ["chase"] then
    return ← showChases
  if args == ["knight-places"] then
    return ← showPlaces
  if args == ["turns"] then
    return ← showTurns
  if args == ["city"] then
    return ← showCity
  if args == ["placement"] then
    return ← showPlacement
  if args == ["starting-cards"] then
    return ← StartingCards.showChoices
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
          IO.println s!"{t} {a} {b} {winner t [a,b] 10}"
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
