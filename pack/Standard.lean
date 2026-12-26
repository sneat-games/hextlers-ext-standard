-- specscore:formalizes feature/local-match#req:turn
def enabled (exp combat : Bool) (k : String) : Bool :=
  match k with
  | "wait" | "trade" | "road" | "settle" | "city" => true
  | "metropolis" => exp
  | "recruit" | "promote" => exp || combat
  | _ => combat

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

def winner (turn own other : Nat) : Nat :=
  if own ≥ 7 ∨ other = 0 then 1
  else if turn < 48 then 0 else if own > other then 1 else if own < other then 2 else 3

theorem bounded (turn own other : Nat) (h : turn ≥ 48) :
    winner turn own other ≠ 0 := by
  unfold winner
  repeat' first | split | omega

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

def showMap : IO Unit := do
  let vertices := terrain.flatten.eraseDups.mergeSort rowOrder
  let tiles := terrain.map (fun tile => tile.map (fun corner => vertices.idxOf corner))
  let edges := (tiles.flatMap sides).eraseDups.mergeSort fun a b =>
    a.1 < b.1 || (a.1 == b.1 && a.2 ≤ b.2)
  IO.println (vertices.map fun (x,y) => [x,y])
  IO.println tiles
  IO.println (edges.map fun (a,b) => [a,b])
  IO.println ([[22,1],[31,2]] : List (List Nat))
  IO.println ([[17,22,1],[31,36,2]] : List (List Nat))

def main (args : List String) : IO Unit := do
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
          IO.println s!"{t} {a} {b} {winner t a b}"
    return
  for exp in bs do
    for combat in bs do
      for k in kinds do
        for c in bs do
          for f in bs do
            let key := String.intercalate " " [if exp then "expansion" else "standard",
              if combat then "on" else "off", k, if c then "clear" else "blocked",
              if f then "funded" else "short"]
            for s in bs do
              let m := enabled exp combat k
              let d := name (step s m c f)
              let ev := if d == "allowed" then "|local-match#req:turn turn.played " ++ key else ""
              let slot := if s then "ready" else "spent"
              let after := if nextSlot s m c f then "ready" else "spent"
              IO.println s!"{key} {slot}|{d}|{after}{ev}"
