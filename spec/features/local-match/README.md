---
format: https://specscore.org/feature-specification
status: Implementing
---

# Feature: Standard local match

> [SpecsCore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-standard/spec/features/local-match?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-standard/spec/features/local-match?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-standard/spec/features/local-match?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-standard/spec/features/local-match?op=request-change) |
**Status:** Implementing
**Source Ideas:** —

## Summary

Run a game for two to four players on a compact island.

## Problem

A player needs a complete, bounded island match in either preset. The same code must decide and apply each turn locally.

## Behavior

#### REQ: intersections

Terrain occupies 19 pointy hexagons. Settlements, cities, metropolises and knights occupy shared corner intersections. Each road occupies one tile side between adjacent intersections. A side shared by two tiles has one identity and can hold only one road.

Enumerate terrain by increasing axial row `r`, then column `q`, where `max(|q|, |r|, |q+r|) ≤ 2`. From each centre `[2q+r, 3r]`, take clockwise offsets `[0,-2], [1,-1], [1,1], [0,2], [-1,1], [-1,-1]`. Assign unique `coords` a zero-based site ID in increasing y then x order. Each `tiles` entry contains those six IDs. Include the closing side. Sort each endpoint pair in ascending order, deduplicate pairs and sort the resulting `edges` lexicographically. The deterministic fixture without the placement option assigns the first N entries below. Player games and replays use placement instead.

| Seat | Site | Road |
| --- | --- | --- |
| 1 | 22 | 17–22 |
| 2 | 31 | 31–36 |
| 3 | 14 | 9–14 |
| 4 | 39 | 39–44 |

#### REQ: roster

Accept an integer N of two through four seats. A start without a seat count retains two seats. The three-player fixed test fixture is asymmetric, with seats two and three closer together than to seat one. Start with seat one and cycle in seat order. Losing the last habitation eliminates a player. Clear their remaining knights and farms, remove their roads as lost without refunds, and skip their subsequent turns. Other seats keep their property.

#### REQ: victory

Standard defaults to 10 points. Cities & Knights (`expansion`) defaults to 13. Optional packs do not change these defaults. A host may supply an explicit integer from 4 through 30 inclusive as the fifth argument of a placement start, either directly or in the single field `{"untilWon": goal}`. Reject all other explicit values. The lower bound exceeds the largest opening score of three. High targets may be unreachable on a particular island because roads and building sites are finite.

Resolve `goal` once before setup. Keep it through all moves, reject later edits by callbacks and offer no command to alter it. The host freezes the selected mode and target before play and uses the same profile and pinned rule revision for replays. New standalone games pass `{"untilWon": goal}` in place of the integer. Freeze this policy with the goal. After each action a sole leader at or above the target or the last surviving seat wins. Tied leaders continue playing. There is no turn limit. An unfinished game can be abandoned without declaring a winner. Legacy integer or omitted goals retain the turn 24 × N cutoff, highest living score and N + 1 draw marker for tied leaders at an ending. Zero means play continues.

#### REQ: island

A placed start may supply the sixth argument `[policy, ordinal, resource]` after an explicit goal. Require exactly three list entries, an exact lowercase policy string and two integers. Reject booleans. Use the ordinal supplied by the host after it commits the settings and draws any required randomness. No rule samples a new ordinal. The host defaults new games to Random. A four- or five-argument start preserves the original centre for compatibility.

| Policy | Ordinal | Selected tile | Resource |
| --- | --- | --- | --- |
| `random` | 0–18 | Same index as ordinal | −1 |
| `corner` | 0–5 | Index into [0, 2, 7, 11, 16, 18] | −1 |
| `center` | 0 | 9 | −1 |
| `replace` | 0 | 9 | 0 wood, 1 stone, 2 brick, 4 grain or 5 wool |

Apply provider overlays to the base layout first. For Random, Corner or Center, exchange the entire terrain and number pair at index 9 with the selected tile. Keep the desert unnumbered or the iron mountain on seven. Replacement instead makes tile 9 an ordinary resource tile numbered five. Reject replacement with Iron World. Keep the selected number fixed. If two neighbours have equal numbers or both have a six or eight, exchange the numbers of the first pair of other tiles that restores both constraints. Search pairs in ascending index order, smaller index first. Keep resources in place during this repair. Finalize odds before city setup and the placement menu. Preserve the same ordered sites and roads and add no new match state fields.

#### REQ: dealt

A player likes an island they dealt before the game and wants to play that exact board. In place of a policy, the sixth argument may be `["dealt", tiles, ports]`. `tiles` lists all nineteen `[resource, number]` pairs in tile index order. `ports` lists nine payment kinds.

Accept only the ordinary set of pieces. There are four wood, four grain, four wool, three stone, three brick and one desert `[-1,0]`. The numbers are one 2, one 12 and two each of 3 to 6 and 8 to 11. The ports are wood, stone, brick, grain and wool once each and four generic ports of −1. Adjacent tiles must not share a number or both have a six or eight. Reject every other list, wrong length, boolean and non-integer with the same error as any bad island choice. Never repair or reorder a dealt island.

The nine ports replace the eight of the base island. In list order they lie on the edges 16–21, 3–7, 1–4, 6–10, 20–26, 37–42, 49–53, 48–51 and 38–43. Endpoints are written in ascending order. No two ports share a site. Iron World turns the dealt desert into its mountain numbered seven, wherever it lies, and adds no iron port. Everything after the island choice is unchanged. Add no new match state fields.

#### REQ: placement

Start player games and their replays with `[mode,combat,N,"place",goal,island]` on an empty board. For new Standard games append `"robber"` as the seventh argument. The expansion uses its own deck argument. The shorter forms may omit the island or both the island and goal. Take 4 × N free placement steps in pairs. In seat order 1 through N each player places a settlement and then one adjacent unused road. In reverse order N through 1 each player places a second settlement in Standard or a city in the expansion, then another adjacent unused road. Each opening road spends one of fifteen pieces. Rank offered sites by number of adjacent resource tiles, then access to iron, then access to brick, then ascending site ID. Any legal site is selectable. No resource is required, including for the starting city in Iron World.

The [starting cards](#req-starting-cards) decide what a player holds before the first roll. Placing either building or the first road grants no resources. When the second home pays, placing the second road immediately grants one resource from each productive tile adjacent to that home, even for a city. Use the recorded `openingSite` before clearing it or handing over to another player. The desert counts toward neither the site ranking nor the grant. Its corners remain legal sites under the same spacing rule. This placement bonus is independent of the starting bank and later rolls. The fixed test fixtures skip placement and this bonus.

During placement `opening` runs from 1 through 4 × N. Odd steps select a habitation. Even steps select a road incident to the previous building’s site, recorded in `openingSite`. Otherwise the site is −1. Set `opening` to zero when finished. The host submits one index from the current opening menu. Reject stale or invalid choices and all rolls until the last road. Keep the first regular turn unspent. Ignore elimination and victory during setup. After the last road, seat one may roll.

#### REQ: knight-places

Recruit a knight outside only: at a corner without a building that an own road touches. Never recruit at a settlement, city or metropolis, in either preset, with or without Conquestor. A rival's piece closes the corner. An own knight closes it too, except with Conquestor, where several knights can share a corner outside. When no corner is free, offer no recruit until a new road reaches one.

Knights inside a home depend on Conquestor:

| | Without Conquestor | With Conquestor |
| --- | --- | --- |
| Knights in a home | None | Settlement 1, city 2, metropolis 3 |
| Settling on a corner with own knights | After the knight has moved away | With one knight, which then stands inside. With more, after the others have left |

A rival knight on a corner keeps everyone else from settling there. No rule removes a knight to make room. For example, Ann has a home, two roads and a knight at the far end of the second road. Without Conquestor she readies the knight, moves it to the corner between the roads in a later turn, and then builds the settlement. With Conquestor she can build at once, and the knight becomes its garrison.

Conquestor's own rule limits [who can enter a home](https://github.com/sneat-games/hextlers-ext-conquestor/blob/main/spec/features/conquestor-attack/README.md#req-garrison).

#### REQ: chase

In a Cities game with progress decks a knight can chase the robber away. Offer `["chase", vertex, knight]` in the ordinary turn menu when all of these hold:

- The robber stands on a tile, and the knight stands at one of that tile's corners. Before the first barbarian attack there is no robber to chase.
- The knight stands outside. A knight inside a settlement, city or metropolis never chases.
- The knight was ready when the roll resolved and still is. As for moving, a knight readied this turn has to wait for the next turn, and a knight that has moved is inactive.
- With Conquestor the one maneuver of the turn is still free. Chasing uses it, and recruiting closes it. Without Conquestor every ready knight beside the robber can chase once.

The action is free. The knight becomes inactive and stays on its corner. Then continue exactly like the robber on a seven: the same player chooses another tile and one opponent with a building there, and takes one random card. Nobody discards, and nothing is rolled or produced again. The turn goes on with the ordinary menu.

For example, the robber blocks Ben's forest. His knight at a corner of the forest was ready before he rolled. Ben sends the robber to Ann's quarry, takes one of her cards and goes on building. The forest pays again on the next matching roll. With Conquestor, Ben cannot also attack in this turn.

#### REQ: starting-cards

The person who sets up a placed game chooses the starting cards with two independent settings:

- **Cards from your second building.** Placing the second road grants one resource from each productive tile adjacent to the second home.
- **1 of each resource.** Each player starts with one wood, one brick, one stone, one grain, one wool and, in Iron World, one iron.

A start may name the choice in an eighth argument with exactly one field:

| Eighth argument | Second building | 1 of each |
| --- | --- | --- |
| omitted | yes | yes |
| `{"startingCards":"second"}` | yes | no |
| `{"startingCards":"each"}` | no | yes |
| `{"startingCards":"none"}` | no | no |

Hosts offer `second` as the default for new games and always write it. An omitted argument means both, the only rule before Standard pack revision 23, so every recorded start replays unchanged. Both together have no other spelling. Reject every other value, and reject the argument when the seventh is missing.

Apply the choice after the setup of Farm and Iron World. They add their first brick and iron only under **1 of each**. Without it every hand starts empty, including iron. Record a named choice in `startingCards` and leave the field out when the argument is omitted. The choice changes hands only. It does not change menus, prices, terrain, decks or the first seat, and it never grants a commodity.

#### REQ: spacing

New habitations require an empty building site at least two edges from every existing habitation. Apply this to both placement rounds and later settlements for every start mode. Knights alone do not impose spacing. Existing habitations upgrade in place.

#### REQ: turn

After placement, cycle through the surviving seats. Each seat in a placed game has fifteen road pieces in total, including both opening roads. Each lost road continues to count against the limit. The older fixed fixtures retain their supply of twelve. Except on seven, a turn harvests one wood and one ore, plus a white die bonus of wood on 1–3 or ore on 4–6. On a white six add one ore per rank of friendly knights. Choose any number of legal actions from successive fresh menus until End turn, timeout or victory. Pay ordinary resource costs from the active bank. The city provider handles commodity costs for improvements. Use the market to exchange cards. A pass banks the harvest. Grow via one unused adjacent edge from a friendly site or own road end, never through an opponent. Build on a free endpoint of your road, then upgrade to a city in either mode, and to metropolis only in the expansion. Settlement, city and metropolis score one, two and three respectively.

Use the selected Cities & Knights provider for all upgrades. Knights are available in the expansion and also with Conquestor in Standard. Recruit [outside](#req-knight-places), at a free corner on an own road. Promote individually to three. Without combat allow one per corner. With combat use the selected Conquestor campaign and resolver for movement, garrisons, road removal and combined attacks. Controls always re-evaluate the menu. All domain decisions and state changes belong to Starlark. Only accept trusted reachable state. The host checks turn identity and supplies one audited roll per live turn. The fixed test fixtures without placement keep one action per turn.

#### REQ: longest-route

In both placement presets, count each player's longest continuous trail of their own roads. A trail can revisit an intersection and can use each road at most once. At a rival home or knight it can start or end. It cannot pass through that intersection. An active or inactive knight blocks equally. The roads remain in place and may be used on another trail. Friendly homes and knights permit passage.

Award two points for Longest Route. A player needs at least five roads on one trail. A unique leader takes the award. If several players share the qualifying lead, the current holder keeps it only if among those leaders. Leave it vacant on any other tie or when no one qualifies.

Track public facts in `route` with `holder` (seat ID, zero when vacant), `lengths` (one entry per seat after a leading zero), `minimum` (five) and `points` (two). Publish the lengths during placement. Recompute affected lengths after each board change, including occupied or vacated intersections, built and removed roads, progress decisions and elimination. Publish changes after each command, including a road removal followed by a queued free rebuild. Rebuild scores from surviving homes, other public bonuses and the current award before checking victory. Keep the existing timing of queued decisions. Replay with the recorded pack revision.

#### REQ: supplies

Use six slots for every placed resource balance and ordinary price, in storage order wood, stone, brick, iron, grain, wool. Reserve iron at zero unless Iron World is enabled. Keep costs and resources identical between presets. Show wood, brick, stone, grain and wool first, then iron if enabled. Keep the three expansion commodities separate. All opening placements are free.

| Action after placement | Cost |
|---|---|
| Road | 1 wood and 1 brick |
| Settlement | 1 wood, 1 brick, 1 grain and 1 wool |
| City upgrade | 3 stone and 2 grain |
| Metropolis | 2 wood and 4 stone, with city provider permission |
| Recruit knight | 1 wool and 1 stone |
| Promote knight | 1 wool and 1 stone |
| Farm | 1 wood, 1 stone and 1 brick, when enabled |

Iron World adds one iron to the city upgrade and recruitment prices. Promotion never costs iron. Require each ingredient independently. An accepted build spends the exact price once. The existing two-slot schedule remains the projection for fixed fixtures without resource overlays.

#### REQ: ports

The active player needs one stone. Before placing a settlement, they can see which coastal sites would let them pay less wood. In player games expose eight non-overlapping coastal ports in clockwise order. A [dealt island](#req-dealt) replaces this table with its own nine. Each entry in `market.ports` is a pair of ascending site IDs followed by the payment kind, or −1 for generic.

| Edge | Specialty |
|---|---|
| 6–10 | Wood |
| 15–20 | Grain |
| 32–37 | Generic |
| 46–50 | Wool |
| 49–53 | Brick |
| 43–47 | Stone |
| 16–21 | Generic |
| 0–4 | Iron with Iron World, otherwise generic |

Owning a settlement, city or metropolis on either endpoint controls the port. Roads and bare knights grant nothing. Recompute the active seat’s `market.rates` after placement, upgrades, rotation and conquest. Charge the lowest single rate for the **paid** card. A matching specialist charges two. Generic charges three for any enabled kind including commodities. Otherwise charge four. Disabled kinds have rate zero and cannot be traded.

#### REQ: house-rules

A player adds a rule such as *when a seven is rolled, ports close for the rest of that turn*. Standard asks such a rule a question at a named moment and uses the answer. The rule needs no change in Standard.

The host passes the selected house rules to `play` as a list of dictionaries, each with a unique `id` and one function for every moment it answers. Accept them only in games with placement. Store their IDs in `rules` at the start and reject any other list later in the match. A game without house rules has none of the state keys described here and in [rule events](#req-rule-events).

| Moment | Facts given | Answer |
|---|---|---|
| `ports` | `roll`, the current total of the two dice, or zero before the roll | `None` when ports are open. Otherwise the reason as one line of 1 to 60 characters, without control characters or invisible marks. |

Give each rule a fresh dictionary with these facts only. It receives neither the match nor any hand. Reject any other answer. Ask again whenever `market.rates` is recomputed and store `[id, reason]` for every rule that closes ports in `market.closed`, in the order of the list. While any rule closes them, calculate rates as if nobody controlled a port. The four-for-one bank trade stays available. A rate from another source, such as a merchant, still applies. The order of the rules never changes a rate.

#### REQ: rule-events

After a game players want to know what an added rule did. A rule answers questions and records nothing. Standard asks it many times in one turn, so an event from the rule itself would be counted many times.

Record an event the first time a rule closes ports in a turn after the roll, also when that roll wins the game at once. `ruleEvents` holds the events of the latest command only. Each has the `rule` ID, the `moment` `ports`, the `turn` and the `seat` whose turn it is, also while another seat discards or answers a card. `ruleStats` counts for each rule, moment and seat the `turns` with closed ports and in how many of them that seat `held` a port when they closed. Both contain only facts that every player can see. Do not estimate trades that a player might have made. The same commands always give the same events and counts, so a replay needs no other record.

#### REQ: market

After rolling, the active player sends one private offer to one or more living opponents or trades with the bank. Use `play` with operation `market` and a list argument. The host authenticates the active seat except for a reply or pass, where it authenticates the named recipient. The host supplies only trusted state from the last successful command, processes one command at a time and discards any failed transition. Fixed fixtures, setup, pre-roll, pending discards and completed games exclude the market.

`market.rev` starts at zero and advances once per accepted roll, step or market command. Reject stale revisions and malformed commands. `give` and `take` always describe **the active seat’s** side, including counteroffers. Each is a nine-slot list of integers from 0 to 99 in wood, stone, brick, iron, grain, wool, paper, coin and cloth order. Both lists must contain cards except on the flexible sides of an invitation. No kind may appear on both sides. `market.kinds` holds enabled indices in display order. Start with `[0,2,1,4,5]`, append `[3]` for Iron World and `[6,7,8]` for Cities & Knights. Farm does not change tradeable cards. Action cards are excluded.

| Argument | Effect |
|---|---|
| `["bank", rev, give, take]` | Pay one kind at the quoted rate multiplied by the number requested of one different kind. Bank supply is unlimited as in production. |
| `["offer", rev, give, take, peers]` | Publish any valid pair to distinct eligible seats. Check only the sender’s funds. Count one of three sends per turn even if later cancelled. |
| `["reply", rev, peer, give, take]` | Approve the proposed terms or suggest a different pair. Record one reply, checking only what this peer would pay. |
| `["pass", rev, peer]` | Decline or withdraw this peer’s reply. No further response from this peer for that offer. |
| `["accept", rev, peer]` | Settle only this peer’s recorded terms after rechecking both hands. Close the whole offer and mark the partner used. |
| `["cancel", rev]` | Close the entire offer without spending cards or restoring a send. |

Append an optional sixth argument `[anyGive,anyTake]` to a player offer only. Store a copy as `offer.flex`. Use whole counts from 0 to 99 with at least one positive. For a positive count supply nine zeros on that side. Zero requires a concrete basket. The proposer must hold enough enabled cards outside a fixed request, and leave an enabled kind outside any fixed payment. An unspecified quantity may combine kinds. Only exact proposals can be approved unchanged. A flexible invitation requires a concrete counter, which can differ in quantity and never authorizes payment by itself. Every reply, acceptance and bank transaction retains the ordinary exact-card checks.

`market.offer` is `null` until publication. While open it contains `give`, `take`, `peers`, `replies` and the optional `flex` pair. Copy the published terms and each reply. A missing reply key means pending. A string seat key maps to the response pair or `null` for a pass. No second offer or bank exchange while an offer is open. An ordinary move, End turn or timeout invalidates the offer. Clear both `market.sent` and `market.used` on turn rotation. Exclude self, eliminated seats and already settled partners.

Only a bank exchange or confirmed deal transfers cards, invokes the selected resource and city permit hooks with `["trade", peer, give, take]` (peer zero for bank), consumes a `trade` action and earns one ten-second bonus. A veto aborts the whole operation. Costs come from the approved terms. Exclude trades from ordinary menus. Keep the existing turn, dice and production, refresh the menu and conserve each exchanged card between the players. Count one `turn.played` / `standard.actions` for a settlement. The host records all market commands for replay and discloses only completed terms to bystanders during play.

#### REQ: timing

In player matches placement is untimed. A fresh roll starts a 60-second turn after mandatory discards and robber decisions, if any. Each successful regular post-roll action that continues play adds ten seconds to the current deadline. Award nothing for a preview, invalid input, placement, pre-roll action, roll or End turn. The host measures elapsed time and binds commands to the current phase. The pack exposes the clock policy in seconds and processes timeouts as choice zero. Both regular and pre-roll menus must begin with a free `["wait"]`. Fail closed if a provider blocks or charges for this choice.

Each regular post-roll action resolves once and immediately checks the chosen victory goal and last survivor. Otherwise keep the seat and dice, refresh the menu and produce nothing more. Only End turn or its timeout clears the roll and advances to the next surviving seat. Only legacy games compare final scores on End turn at the limit. The ordinary CLI decision slot covers one submitted action, independent of how many actions a player takes.

#### REQ: timber

Emergency Timber belongs to the placed expansion profile without decks. Only a successful event check by the selected city provider can grant it. Keep at most one per seat. Before tile income, invoke `event(s,red,event)` once per expansion roll. The provider sets the card counts and lists only newly granted seats in `awards`, clockwise from the active seat. Fail closed on an invalid card count, duplicate, reordered, missing or spurious grant, grant to an eliminated seat or reduction in card count by the event. Improving a city can change eligibility on a future roll but grants no immediate card.

On rotation use only the seat’s public card count to decide whether to start a five-second window before the automatic roll. Only the acting player sees whether spending is legal. A count of one opens this window even with two or more wood. Choice zero keeps the card. With less than two wood, choice one consumes it for two wood. Reject rolls until the choice or timeout. Resolve the choice once, then roll without changing the seat or turn. No card means no window.

#### REQ: maneuver

Without Conquestor, in a Cities game with progress decks, each knight active when the roll resolves may move once along a chain of owned roads. Friendly homes and knights permit passage. Opposing pieces stop the route. Stop only at an empty intersection, retaining the ID and rank, and deactivate. Spending grain to ready a knight cannot grant another move this turn.

Without Conquestor this is the only ordinary way to move, so a knight never enters a home.

With Conquestor, a placed match allows at most one maneuver per turn across movement, attack, capture, defeat and [chasing the robber](#req-chase). Recruiting also locks all maneuvers for the rest of that turn. Road removal is independent. Clear both locks when rotating. Every recruitment increments a match-wide serial before assigning the knight ID. Keep zero reserved and never reuse an ID.

#### REQ: dice

In a placement game the host submits an audited `roll` with integer faces 1–6 in order. Standard takes `[white, red]`. Cities & Knights takes `[white, red, event]`. Reject missing, extra, scalar, noninteger and out-of-range values. Store the effective faces in `dice` and the effective white plus red total in `die`. Only the deck-enabled expansion can substitute the production pair as described in the progress rule. Before each roll clear `awards`. Resolve the expansion event before tile income, including on seven. End turn and victory clear `dice` and `awards` to empty lists and set `die` to zero.

Number the base terrain in index order using these five rows before resolving the island choice.

```
    8  5 10
   9 11  2  6
  8  4  – 11  3
  12  3  9  6
    4 10  5
```

The nineteen entries in `odds` are ordered like the tiles and count matching ordered pairs out of 36. The dash represents the unnumbered central desert, encoded as terrain `[-1,0]` with zero odds. Iron World replaces it with `[3,7]`, six chances in 36, shown as six dots. The five ordinary replacement choices still use token five. Compute odds after overlays and all island exchanges. For a numbered token `n` the count is `6 − |7 − n|`. Only the iron mountain can have a seven. A seven may border a six or eight. No neighbouring tiles share a number and no two tokens of six or eight share an edge. Neither the host nor the extensions reroll the dice.

#### REQ: discard

In each placed game resolve any city event first. On a seven in Iron World, resolve normal production on the iron mountain exactly once for all seats, including linked Farm and city callbacks, unless the robber blocks it. Without Iron World no tile produces on seven. Never grant the roller’s separate harvest, white-die bonus or knight income on seven. Only after these effects, freeze each surviving seat's debt once. Newly earned iron counts toward the limit and can be discarded immediately. Count resources including iron and commodities, excluding progress cards. If the total exceeds its limit the seat owes half the *entire* total rounded down. Otherwise it owes zero. Store limits by seat in `limits` with a zero sentinel. Use seven in Standard and the city provider’s `limit(s, seat)` in Cities & Knights.

Process affected seats clockwise from the roller. While `discard` is positive, keep the roll, turn and original `roller`. Set `p` to the current responder. Allow only a valid step index for a freshly computed `["discard", kind]` menu, one option per held kind in market IDs, highest quantity first with lower IDs breaking ties. Remove one card, decrement the fixed debt and refresh the menu. Skip eliminated seats. Once no debts remain reset `roller` and `discard` to zero, restore the active seat and resolve any required robber decisions before exposing its regular action menu. Discarding earns no bonus. Hosts give each affected seat one 60-second decision window (`clock.turn`) and, on timeout, repeatedly submit choice zero from each refreshed menu until that seat's debt is cleared. Hosts must keep the queue and other players' options private.

#### REQ: development

Only a placed Standard start with a seventh argument containing the single field `development` enables the private development deck. The host supplies a secret permutation of all 25 indices. Each purchase spends one stone, one grain and one wool, takes the next card and leaves its identity private. Reject an empty supply and keep these cards outside ordinary discard, trade and robbery hands. The earlier Standard opening and automatic Guilds progress draws remain unchanged.

A player may play one previously held action before rolling or in the action phase. Patrol moves the robber without discards. The first to three completed patrols receives two points and retains them on a tie. Roadworks builds up to two legal free roads from stock. Harvest grants two selected resources, including two of the same kind. Levy collects one chosen resource type from living opponents. Charters score one private point each, including on purchase, and appear in the final totals. Record played cards publicly.

#### REQ: robber

Enable the Standard robber when the seventh start argument is either `"robber"` or a single-field object containing the validated `development` permutation. Only the latter also enables the deck. Preserve earlier two- through six-argument starts, including their state shapes and replay semantics. Reject both forms in the expansion, which uses its provider's seven rule. Set `robberOnline` to true, `progressPhase` to the empty string and `robber` to the desert index **after** resolving the island. Start off the board (`-1`) if Iron World or a replacement removes the desert.

On every seven, after production and all discard debts, the original roller must move the robber even if nobody discarded. In `robber-seven` offer `["progress-robber",tile]` in ascending index order, excluding the current position. Any other tile is legal, including the desert. Block only the occupied tile, starting with the next production. A blocked tile pays no adjacent buildings and triggers no production callbacks, including Farm. Moving away restores the old tile's normal production. This leaves the separate active harvest on non-seven rolls unchanged.

Each surviving rival with a settlement or city touching the destination and a nonempty resource hand qualifies once. Exclude the roller, bare knights and empty hands. With no targets, resume the turn. Select a sole target automatically. With several, set `progressPhase` to `robber-victim` and let the roller select one `["progress-steal",seat]` in ascending seat order.

In `robber-draw` privately store `robberVictim` and `progressRandom` containing the one exclusive bound, the victim's resource count after discards. The sole option is `["progress-draw"]`. Only the authority supplies the logged uniform sample in `step` as `[0,[sample]]`. Give every individual card one slot in resource ID order. Transfer exactly the sampled card from victim to roller, then clear the private fields. Never expose a victim's card options to the roller.

During each mandatory phase accept only a step for the current menu. Reject stale menus, invalid indices, unexpected samples, invalid bounds, new rolls and market commands. Index zero selects the first legal option on timeout, with the authority supplying randomness for a draw. Restore an empty `progressPhase` and the regular menu with the same roller, dice and turn. No mandatory choice earns a time bonus.

#### REQ: production

Player games use the two-dice token table. Before applying the island choice, assign fields by zero-based tile index. Wood occupies 0, 6, 7, 10. Stone occupies 1, 3, 13. Brick occupies 4, 5, 11. Grain occupies 2, 12, 15, 18. Wool occupies 8, 14, 16, 17. The centre at index 9 is a desert unless Iron World supplies a single iron mountain there. All five base resources occur on at least two different numbers. Never index a hand with a desert, pay it or invoke a production callback for it. Farm keeps the base layout and starting brick. Keep the active player’s separate white die harvest only on totals other than seven. When the total is seven, the sole matching tile in Iron World is the iron mountain. A settlement earns one iron and a city or metropolis earns two iron. A linked farm adds one for its owner. No commodity replaces iron.

On each matching tile that the robber does not block, count every adjacent building, including several owned by the same seat. A settlement yields one resource in both presets. A Standard city yields two resources. In Cities & Knights a city or metropolis yields one resource from Standard. The city provider grants the second card. Wood gives paper, stone gives coin and wool gives cloth. On brick, grain or iron the second card is another unit of the same resource. A knight alone earns nothing. Call each selected provider’s production effect once per unblocked matching tile. A farm adds one extra resource for its owner regardless of the number of homes on that tile.

Fixed fixtures alone accept a single integer die. Without extras these fixtures retain only the original harvest. With overlays they use number `1 + min(i,18-i) % 6` and pay a single resource per represented owner per matching tile.

#### REQ: extras

Use the host’s selected Farm then Iron World programs, omitting disabled entries. Setup receives a fresh six-slot cost table and bank in placed games or four slots in fixed fixtures. It may set starting balances and prices and returns a disjoint tile-to-resource overlay. In placed games require the empty overlay from Farm and exactly `{9:3}` from Iron World. Reject other overlays, including legacy placements. Extend a four-slot Farm price with two zeros for grain and wool. Reject invalid resource indices, negative or malformed vectors, overlapping overlays and changes to selected IDs during a match. Combine standard and provider offers. For every candidate require each selected provider’s Boolean permit. Ordinary actions additionally require sufficient resources in every slot and Standard availability. Farm actions require Farm enabled. Reject unknown action kinds. Recompute the menu on submission. Debit ordinary resource prices once before applying the move. For a farm action invoke each selected provider’s apply callback once. Keep provider prices and bonuses in their own programs.

#### REQ: city-economy

A Cities & Knights game started with placement requires the city callbacks from the selected development program throughout the game. Standard games and fixed fixtures ignore them. Initialize the city state once after resource overlays. Keep commodities separate from resources. Opening placements grant no commodities. On a regular roll invoke city production once for each matching tile after ordinary production and selected resource effects.

Placed expansion starts without decks use the provider's legacy `event` callback. Use the progress interface for events in starts with decks.

The city provider alone may offer `["wall", vertex]` with a unique integer vertex in bounds. Apply all ordinary provider vetoes and dispatch accepted walls through the city apply callback exactly once, without an additional ordinary debit. Call the city provider's `reconcile(s)` after ordinary actions, including siege, before reading new hand limits. Validate the vertex-indexed `walls` owner array against the surviving cities and metropolises. Wall pricing, placement rules and added protection belong to the [Cities & Knights provider](https://github.com/sneat-games/hextlers-ext-cities-and-knights).

Only the city provider may offer `["improve", track, level]`, using integer track IDs 0–2 and levels 1–5. Reject malformed or duplicate offers and attempts to inject improvements from another source. Require a Boolean city permit on every regular candidate, including metropolises, and all selected resource permits on improvements. Rebuild the menu at submission. An accepted improvement invokes city apply once in place of resource debit, ordinary availability and combat resolution. Use the common scoring, victory and turn transition. The city provider owns guild assignment, prices, rewards, unlocks and progression.

In a deck-enabled match, only the city provider may offer `["activate", vertex, knight]` for a knight. Require an integer vertex in bounds, a positive integer knight ID and a unique vertex and ID pair. Require each selected permit. Submit an accepted offer to the city apply callback exactly once, with activation eligibility, cost and readiness owned by that provider.

Accept integer guild IDs 0–2 for commodities and −1 for resource-only production. Validate each seat’s three nonnegative integer commodity counts and three integer levels from zero through five after every operation. Validate the resource bank even with neither resource pack selected. Reject inconsistent counts or negative balances.

#### REQ: progress-turn

A placed expansion game may append a seventh start argument containing three independent permutations of the integers 0 through 17, in event-face order. Only the exact progress-enabled profile accepts this form. Require the selected city provider's progress hook and bind the profile at setup. Earlier start forms continue using their existing provider behavior and state shape. The authority supplies all shuffled orders and samples for replay.

After the final placement and every rotation, offer an equally timed, private pre-roll choice even when the seat has no eligible card. The safe first choice skips. The provider may let the current seat select production dice before the roll. Accept and validate all three authority dice once. Any override applies only to white and red. Use the resulting pair for production and red-die eligibility and the authority's original event face for the event.

Resolve the event and any progress reactions, including mandatory out-of-turn hand reduction and tied defence rewards, before crediting resources or freezing the seven discard debts. Any post-event production happens once for the original roller, with the established Iron World allowance on seven. The progress provider may inhibit production on a blocked tile. After each post-roll progress transition, call the city reconciliation hook and any selected resource provider's optional `reconcile(s)` hook before refreshing scores, resuming production or publishing a pending response. A pillaged city loses any farm connected to that city according to the Farm provider. Refresh public scores from the board and provider after each accepted event or reaction, including an off-turn scoring reveal while another decision remains. Wait until the full queue resolves and the roller is restored to adjudicate victory. A terminal event skips production and ordinary discards. An action card's effect also checks victory only after its full response queue resolves. Ordinary resource and commodity discard debts remain separate from progress hands; no market or unrelated moves while either queue is open.

##### Progress provider interface

The selected city's optional `progress(s, op, arg)` function governs the hidden deck and hand state, private offers and reactions, event awards, revealed points, positional consequences and temporary bonuses. Its match state uses `progress` for authority-only data, `cards` for seat-indexed public counts, `revealed` for revealed point-card IDs, and `progressPhase` for an outstanding dedicated decision. In a pending decision `p` is the responding seat, the menu belongs only to that seat, and its first entry is a safe timeout choice. A chain may require multiple decisions; each accepted step either reduces a bounded obligation or changes to its bounded successor. Reactions restore the invoking seat before ordinary play resumes. Menus that depend on private holdings are never public. Opening the pre-roll window and leaving a reaction pending must be independent of hidden eligibility for otherwise identical public situations.

A normal post-roll menu adds all currently playable progress cards. A player may play several cards from the same hand and play newly drawn cards. Standard recomputes ordinary offers, costs, vetoes, bank rates and hand limits at every boundary. Removing a card from the progress hand to start its effect does not debit an ordinary resource or make an ordinary move. A card discount changes only the authorized price, and one-shot discounts are consumed only on a successful qualifying move. When ending the turn, the provider may require excess progress cards to be returned first. While awaiting those choices, keep the same turn and original active seat. Finish the turn as soon as the provider resolves them. Use the current board and revealed public points for the victory calculation. Eliminate seats by their last habitation; points cannot extend their survival.

Each hook receives the mutable match state. Operations described as mutations return no consumed value. The selected provider implements the following operations for the match's pinned profile.

| Operation | Argument | Result |
| --- | --- | --- |
| `init` | Three validated permutations | Initialize deck and hand state and public counts. |
| `begin` | `None` | Set the pre-roll flag and menu for the active seat, with `["wait"]` first. |
| `dice` | Raw `[white, red, event]` | Return the effective dice. Keep the event face unchanged. |
| `roll` | Effective `[white, red, event]` | Apply the event and set any pending decision before production. |
| `seven` | `None` | Begin any remaining seven effects after production and after ordinary hand debts clear. |
| `choices` | `None` | Return distinct `["progress-play", cardID]` entries for the ordinary action menu. |
| `step` | `[selectedMove, samples]` | Resolve the private choice and set or clear the pending phase. |
| `end` | `None` | Start required hand reduction or expire turn modifiers. The caller invokes this again after any turn-end reactions complete. |
| `score` | `None` | Add public points to the freshly rebuilt score vector for living seats only. |
| `finish` | Eliminated seat index | Clear that seat's held cards and its temporary or positional effects. |
| `rates` | Current nine-slot market rates | Return a same-width rate vector. Keep disabled entries at zero and reduce enabled prices no lower than two. |
| `price` | `[cityMove, basePrice]` | Return the six-slot city cost. No slot may exceed its base price. |
| `applied` | Accepted ordinary move | Consume applicable bonuses and update any provider tracking after the move succeeds. |
| `block` | Matching production tile index | Return a Boolean. A true result suppresses production on the tile. |

For a decision that needs committed randomness, the city provider sets the private `progressRandom` field to a vector of one to four positive exclusive bounds for the next step. Leave it empty or absent in all other states. The authority submits the selected index with one integer strictly under each corresponding bound. A step without requested randomness accepts only the integer index. The hook receives the selected menu action and its checked sample vector. Reject missing, extra or out-of-range values before applying the effect.

## Acceptance Criteria

### AC: intersections

**Given** either preset with Conquestor on or off, **when** a match starts, **then** Lean and Starlark agree on all coordinates, tile corner lists and edges. The placement board starts empty. Only the fixed test fixtures have predefined openings. All 54 intersections form one connected graph with 72 unique sides. Exactly 36 intersections have three neighbours and 18 have two. In fixed fixtures, pairs 1–2 and 3–4 mirror each other through the centre whenever both seats in the pair play. **When** a player builds a road, **then** one piece is spent and neither player may build over it in either direction.

### AC: island

**Given** both presets with Farm on and off, **when** selecting all 19 random ordinals, all six corner ordinals and Center with and without Iron World, plus all five replacements without Iron World, **then** Lean and Starlark agree on every field, number, odds count and opening site order. Verify the pinned tile, terrain and number counts, city setup order, absence of adjacent equal tokens or pairs from {6, 8}, and compatibility of both omitted-choice starts. Reject malformed choices, replacement with Iron World and a mutation that moves the pinned seven.

### AC: dealt

**Given** three dealt islands in both presets with Farm and Iron World on and off, **when** starting a match, **then** Lean and Starlark agree on every field, number, odds count, opening site order and port. Each port lies on exactly one tile. The Standard robber starts on the dealt desert, or off the board with Iron World. Decks are prepared once the island is final. Later changes to the caller's lists never reach the match. **When** exchanging the numbers of any two tiles, **then** both accept or refuse the same exchanges. Reject missing, surplus, mistyped and unknown pieces, a numbered desert and an unnumbered field.

### AC: placement

**Given** each player count in each preset, **when** choosing the first legal option throughout placement or the last legal option throughout placement, **then** Lean and Starlark agree on the active seat, building or road and ordered options. With no named choice of starting cards, the starting bank stays unchanged through the second home. Placing the second road adds exactly one resource per productive tile touching that home. Compare grants at all 54 sites with and without Iron World. On the centre layout at site 18 grant two brick and, only in Iron World, one iron. Each seat starts regular play with its chosen two homes, their chosen roads and thirteen spare road pieces. Refuse a sixteenth road even when funded. Never refund a lost piece. Scores are two in Standard and three in the expansion. Reject rolls, stale choices and nonincident roads during setup.

### AC: starting-cards

**Given** the four choices with and without Iron World, **when** placing a first or a second home at each of the 54 sites, **then** Lean and Starlark agree on the starting hand and on the cards granted by its road. Prove that a start without a choice keeps the earlier rule, that the hand is empty without **1 of each**, that no card arrives before the second road and that none arrives when the second home does not pay. **Given** Standard with the robber, Standard with development cards and the expansion with decks, each with Farm and Iron World on and off, **when** placing all homes and roads, **then** the choice changes nothing but the hands and the `startingCards` field. Reject unknown, mistyped, missing and surplus fields and a ninth argument.

### AC: spacing

**Given** a site bordering a habitation, **when** placing a building or settling a road end, **then** exclude that site from the legal menu even when the neighbouring habitation belongs to the current player. Verify that a site two edges away can still be selected.

### AC: roster

**Given** two, three or four seats, **when** playing a match, **then** Lean and Starlark agree on the opening, next live seat and outcomes. Reject counts outside that range. Pass-only games draw at 48, 72 and 96 turns respectively. Test seats three and four winning, elimination while others continue, and clearing only the eliminated seat’s property. A 5–3–3 finish goes to seat one. A 5–5–3 finish draws.

### AC: victory

**Given** each mode, **when** a player game starts with the fifth argument omitted, **then** the target is 10 in Standard and 13 in Cities & Knights. Check every integer from 0 through 31 and reject noninteger targets (both bare and inside the tag), malformed tags and malformed profiles. Verify that every accepted goal starts normal placement and remains fixed through play. Reject attempted edits at setup and on a roll.

**Given** each accepted target and two to four players, **when** the leading score is one below, equal to or one above the target, **then** Lean and Starlark agree on play continuing, winner or draw. Include single survivors, tied leaders, ordinary actions and the final End turn. Verify a city upgrade at both defaults and custom targets via the menu. For tagged goals check ties continue, a single survivor wins and play continues well beyond turn 24 × N.

### AC: longest-route

**Given** lines, branches, an alternate path around a blocker, loops and two circuits joined by a road, **when** computing lengths, **then** Lean and Starlark agree. Rival homes and knights stop passage immediately while preserving the roads. Vacating a blocking intersection can restore the full route. Verify the minimum, incumbent ties, an outright successor, vacancy on tied successors and removal of a defeated holder's roads and points.

**Given** a route that qualifies through paid or free road building, **when** it reaches the target with the award, **then** victory uses the updated score after any queued decisions. Removing a road and rebuilding it have separate visible results. Test four seats with fifteen roads each on the standard map under the two-million-step budget.

### AC: supplies

**Given** both presets with each combination of Farm and Iron World, **when** starting a player game, **then** compare all six starting slots, 19 field assignments and ordinary prices with Lean. For the centre layout verify four wood, four grain, four wool, three stone and three brick tiles, each resource on at least two different totals. Verify a single central desert with no income or callbacks, or a single iron mountain producing on seven. Check exact payments and one missing unit of each required ingredient. Reject disabled iron, invalid vector widths and unaffordable builds. Exercise a regular turn spending the new prices and confirm the charged amounts. Recruit and promote a knight without wood, paying one wool and one stone each time and one extra iron only at recruitment in Iron World.

### AC: ports

**Given** every terrain and city combination, **when** testing both endpoints of each port with either owner and levels zero through three, **then** Lean and Starlark agree on enabled cards and rates. Check every port is on one tile only and has unique endpoints. Verify that a matching port wins over a generic one and that a conquered port benefits neither its old owner nor a bare capturing knight.

### AC: house-rules

**Given** a rule that closes ports on a seven, **when** the owner of a wood port rolls a seven, **then** the quoted wood rate is four, a two-for-one trade is refused, a four-for-one trade is accepted and the reason is stored. **When** the turn ends, **then** no reason remains and the next roll other than seven quotes two again.

**Given** two rules of which one or both close ports, **when** listed in either order, **then** the rates are equal and every closing rule is named. For every port, owner, building level and set of enabled cards, Lean and Starlark agree that closed ports leave a rate of four.

**Given** a rule that edits its facts, a duplicate ID, a malformed answer, a list that changes during a match or a game without placement, **when** the match runs, **then** the edit has no effect and each of the others is rejected. A match without house rules keeps byte-identical states.

### AC: rule-events

**Given** a rule that closes ports on a seven, **when** a seat with a port rolls a seven, trades, answers and ends the turn, **then** exactly one event names that rule, turn and seat, and one turn is counted with a held port. **When** a seven makes another seat discard first, **then** the event still names the seat that rolled. **When** a seat without a port rolls it, **then** only the turn is counted.

**Given** a roll of seven that ends the game before anyone moves, **when** the command returns, **then** its event and count are there although no dice remain.

**Given** two closing rules, a rule that closes ports in every turn and a turn without a closing rule, **when** playing on, **then** each closing rule is counted once in each of its turns and the last turn adds nothing.

### AC: market

**Given** two or more players after rolling, **when** comparing Lean and Starlark for exact and incorrect bank prices, multiple recipients, counters, withdrawals, cancellation, stale commands and repeated partners, **then** agree on acceptance, revision, hands, quotas and pending terms. Check two and three lots at every port rate. Exercise flexible requests and payments, both at once, unavailable quantities, empty replies, mandatory assent and exact transfer. Verify the three-offer ceiling, reset on rotation, unchanged hands on rejection and expiration after other moves. Reject inactive phases, out-of-range quantities, disabled kinds, malformed inputs, hidden provider vetoes and injected menu trades. Check all proofs with warnings as errors.

### AC: timing

**Given** a regular action menu, **when** two valid actions succeed, **then** the actor and dice persist, the menu updates and the host may credit ten seconds per continuing action. No duplicate roll or production occurs. Verify free index zero, rejected vetoes, immediate victory, elimination and final-turn adjudication. Compare the clock and turn transitions against Lean.

### AC: timber

**Given** two seats with equal public card counts but different private wood, **when** each starts a turn, **then** their window durations agree. Verify keeping a card across turns, playing it only under the wood threshold, and denying premature rolls.

### AC: knight-places

**Given** a home at each level, a trail of own roads and zero through three knights at its end, **when** offering recruits and settlements with and without Conquestor, **then** Lean and Starlark agree. No home ever accepts a recruit. Without Conquestor one own knight blocks the settlement until it moves away. With Conquestor one knight does not block it and two do. A rival knight blocks both actions. A knight passes an own home and cannot stop there. With no free corner on an own road there is no recruit.

### AC: chase

**Given** every combination of a home, a neighbouring robber, readiness before the roll and readiness now, **when** offering the chase, **then** Lean and Starlark agree on 16 cases and only one permits it. **When** a knight chases, **then** it is inactive, the phase is the robber's choice of a seven, and the hand, turn and dice are unchanged. A knight in a city, one readied this turn, a rival's knight and one beside another tile get no offer, and neither does anyone while the robber waits off the board. With Conquestor a chase uses up the maneuver, and an earlier maneuver or a recruit removes the offer.

### AC: maneuver

**Given** two recruits in a turn, **then** their IDs are distinct and positive. **When** a player moves or recruits, **then** the menu excludes every maneuver until rotation and retains available road removal. Verify rotation resets both flags and preserves the serial.

### AC: dice

**Given** each preset, **when** exercising all 36 white/red pairs with every event face in the expansion, **then** Lean and Starlark agree on the faces, sum, active income and matching tiles. Verify all 19 labels and frequencies with and without Iron World, the absence of adjoining equal numbers and adjoining pairs from {6, 8}, and rejection of malformed rolls. Compare clockwise awards for three active seats and eight grant patterns. Check one event before production, the seven exception, a grant to the next seat, the five-second decision, no card on improvement, and clearing on handover and victory.

### AC: discard

**Given** a seven, **when** testing 160 threshold and survival cases, 64 resource and commodity menus with all possible single-card debits and 96 clockwise seat masks, **then** Lean and Starlark agree. Prove a safe hand owes nothing and the remaining hand rounds up when over the limit. Test event awards, a commodity-only hand, odd totals, fixed debts, rejection of trades, repeat rolls, malformed offers and stale menus, wall safety and restoration of the roller. Verify that only the city provider supplies wall offers and charges for them, including when a vertex number coincides with an improvement track.

**Given** an iron mountain at index 9 or 4, **when** each of the six white and red pairs totals seven, **then** compare the updated iron holdings and complete debt order with Lean. Verify the event precedes production, both city types and a linked farm pay once, a settlement takes a seven-card hand to eight with four owed, and a wall-protected hand at nine becomes ten with five owed when the farm pays. Verify no active harvest even with a white six and a knight. Discard newly received iron, finish the queue, and reject a mutation that calculates debts before production. Verify both presets and all replacement resources pay nothing on seven without Iron World.

### AC: development

**Given** a fresh Standard deck, **when** buying and playing, **then** verify the exact cost and top card, no immediate play, depletion, charter victory, one play per turn, patrol before rolling, leader ties, free roads with limited stock, repeated harvest, levy conservation and rejection of invalid permutations and stale commands.

### AC: robber

**Given** a placed Standard game with the robber enabled, **when** checking 38 island starts and destination lists, 64 active seat and hand masks and 288 individual card draws, **then** Lean and Starlark agree on the start, legal destinations, eligible rivals, next decision, sample bound and both resulting hands. Prove the robber must move, blocks its current tile, restores the old tile, excludes the roller and rejects a sample past the hand.

**Given** a seven with or without discard debts, **when** completing the mandatory menus, **then** verify the original roller resumes with unchanged dice, including with Conquestor. Cover all corner and replacement settings, return to desert, multiple buildings per victim, knights without homes, empty hands, skipped eliminated seats, blocked Farm and iron production, and restoration after moving. Refuse stale choices, duplicate draws, malformed samples and interruptions. Verify the six-argument Standard replay stays free of robber fields and choices.

### AC: production

**Given** a tile with a settlement and city owned by one player and a second city owned by a rival, **when** a roll matches in Standard, **then** credit three resources to the first and two to the rival. With a farm the first player gets one extra. On expansion wood test an owner with a city, metropolis and farm receiving three resources and two commodities while the rival’s city receives one of each. On expansion brick the same homes and farm give five and two brick respectively, with no commodities. A different roll pays nothing for that tile. Verify income in a player game without extras on the first regular roll. Compare 729 corner patterns across two to four seats, both presets and the fixed fixture, on matching and nonmatching rolls. Compare terrain and four-slot affordability against Lean.

### AC: extras

**Given** substitute providers with custom costs, bonuses and vetoes, **when** rolling and spending, **then** use those prices and effects, honor both vetoes and spend one complete price for one turn. Invalid overlays, resource vectors, permits and mismatched provider IDs fail closed. Starting a subsequent plain player game keeps all five base resources. A fixed fixture without extras retains its original two-slot economy.

### AC: city-economy

**Given** each preset and start form, **when** selecting a city provider, **then** only a placement expansion requires and invokes it. Verify the provider decision and improvement format against Lean. Exercise a nonfirst opening site and road, matching tile calls, city vetoes, resource vetoes, one improvement per action, invalid balances and malformed offers. On improvement, preserve ordinary resources except for provider rewards. Reject a missing provider and any improvement offered by a resource pack.

### AC: progress-turn

**Given** a seven-argument placed expansion start with valid orders and a progress-capable city provider, **when** completing placement and rotating turns, **then** the actor always receives one pre-roll window, independent of eligible cards. Verify old starts have no progress state, refuse the new shape for Standard and fixed fixtures, reject missing hooks and malformed permutations, and ensure the legacy single-card event is never called for the deck profile.

**Given** an event that opens another seat's response, **when** the seat selects or times out, **then** no production or resource-debt calculation has occurred before the response, and the original roller receives production exactly once after the reaction. Compare Lean and Starlark phase transitions, including a seven, and reject premature rolls, market commands, stale choices and noncanonical samples. Verify an effective dice change preserves the event face and remains the dice for production and all following actions.

**Given** progress plays in the action phase, **when** playing more than one or ending over the hand limit, **then** keep the actor and dice until the last required decision, apply ordinary cost and bank-rate bonuses once, and rotate once. Verify the scores update during a pending queue and two sequential awards may turn an apparent victory into a draw. Test progress points and board points together, removal of an eliminated hand without counting its progress points, and expiry of one-turn bonuses. Check the exact reachability and success of a complete opening-to-rotation turn in the integrated game.

### AC: rules

**Given** every mode and ordinary action kind, **when** querying availability, **then** Lean agrees with Starlark over 896 profile, eligibility, cost and slot combinations with 80 successes. Exercise harvest, construction, termination, costs and the board invariants with the pinned providers in the host. A missing provider fails closed.

## Open Questions

How should these parameters change after balance trials?

---
*This document follows the https://specscore.org/feature-specification*
