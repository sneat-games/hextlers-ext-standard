# Hextlers · Standard

Two to four players race to 10 points in Standard or 13 in Cities & Knights. The host can choose a different target before play. The [match contract](spec/features/local-match/README.md) covers both presets. The Cities & Knights module provides development primitives including cities in Standard. The expansion adds knights, commodities and improvement tracks that unlock metropolises. Conquestor enables armies in either mode.

The island has 19 terrain hexagons. The base island has four forests, four pastures, four grain fields, three hills, three stone mountains and an unnumbered desert. Iron World replaces the desert with one iron mountain numbered seven. Build settlements and cities on the 54 intersections where tile edges meet. Roads follow those edges, with 72 possible segments. Keep at least two road segments between habitations during placement and regular play.

The [script](pack/standard.star) exports the manifest action and its companion play function. Call play on a private copy of reachable state with a Boolean lookup for resolved development and duel actions and the selected Conquestor campaign and resolver if enabled. Resolve the roll once, then complete any required discards and robber decisions. Play any number of legal actions until victory, End turn or timeout. Roads can reach opponents but cannot extend through their sites. A knight can occupy a bare road end. It has to leave before its owner settles there, except with Conquestor.

## Island choice

New games default to Random. The host commits the settings and supplies an ordinal. For example, `["standard","off",4,"place",10,["corner",1,-1],"robber"]` puts the desert or iron mountain on tile 2. Random uses one of all 19 tiles. Corner uses one of the six tips. Center fixes the special tile in the middle. Replaced with adds a productive field in the middle on five, with stone as the suggested resource. Replacement excludes Iron World.

To play an island dealt elsewhere, pass `["dealt", tiles, ports]` with all nineteen tiles and nine ports. The [dealt island contract](spec/features/local-match/README.md#req-dealt) says which boards are accepted.

The [island contract](spec/features/local-match/README.md#req-island) lists the accepted values and how to reproduce a layout. Run `lean --run pack/Standard.lean islands` to see terrain, tokens, odds and opening site order for every choice.

## Opening placement

Start a new Standard game with `["standard", combat, seatCount, "place", goal, island, "robber"]`. For replays, preserve the original arguments. Older starts of up to six arguments have no Standard robber. The expansion accepts deck orders in the seventh position. For a game without a turn limit use `{"untilWon": 13}` as the goal, with any whole target from 4 to 30. A tie continues play until there is one winner or play is abandoned. With finite roads and sites, high targets can be unreachable. Omitting the island keeps the centre layout. Omitting both trailing arguments also uses the mode’s default goal with the legacy turn limit. For example, `["expansion","off",3,"place",{"untilWon":12}]` starts a three-player Cities & Knights game to 12 points. Save the original argument list for replay with the same profile and provider revision. The returned state stores the integer `goal` and optional boolean `untilWon` separately. Place a settlement and a connecting road in seat order. In reverse order place another home and its road. In Standard this second home is a settlement. In Cities & Knights it is a city, free even in Iron World. Both opening roads count toward your 15 pieces. You have 13 spare roads after placement. Lost roads stay out of supply.

Standard pack revision 24 adds the [classic rules](spec/features/local-match/README.md#req-classic) for new games. Name them in the eighth start argument: `{"startingCards":"second","classic":true}`. The [bank](spec/features/local-match/README.md#req-bank) then holds 19 cards of each resource and 12 of each commodity, each player has [five settlements and four cities](spec/features/local-match/README.md#req-pieces), rolls pay buildings only, and other players can [propose trades](spec/features/local-match/README.md#req-proposals) to the active player. `"bonusCards":true` keeps the free cards of earlier versions. Starts without the option play as before.

Standard pack revision 23 makes the [starting cards](spec/features/local-match/README.md#req-starting-cards) a choice of two settings. **Cards from your second building** grants one resource from each producing tile touching your second home, as soon as you complete the road beside it, even for a city. The desert grants nothing. **1 of each resource** starts everyone with one each of wood, brick, stone, grain and wool, and one iron in Iron World. Name the choice in an eighth start argument: `{"startingCards":"second"}`, `"each"` or `"none"`. Without that argument both settings are on, as in every earlier game. **The first home never pays.** No opening action costs resources. Once everyone has placed both homes and roads, seat one rolls.

The shorter `[mode, combat]` and `[mode, combat, seatCount]` forms are fixed test fixtures with one action per turn. They put one settlement and one road per seat on the board, skip placement and provide no second-site grants. The three-seat fixture is asymmetric. Seats two and three start closer to each other than to seat one.

## Building costs

A road costs one wood and one brick. A settlement costs one each of wood, brick, grain and wool. Upgrade a settlement to a city for three stone and two grain. Recruiting or promoting a knight costs one wool and one stone. Iron World adds one iron to city upgrades and recruitment. The promotion price stays the same. See [all costs](spec/features/local-match/README.md#req-supplies).

## Timed turns

Opening placement is untimed. The host rolls automatically unless a public card count requires a five-second pre-roll decision. After any required discards and robber decisions the roller has 60 seconds to act. Each successful action that continues the turn adds ten seconds. The host measures time, uses the pack’s `clock` values and submits index zero on timeout. Index zero keeps the card before a roll, discards from the largest pile during a discard, takes the first legal robber option during a mandatory choice and ends the turn in the regular action menu. The pack rejects any regular menu where that choice would be unavailable or cost resources.

In Cities & Knights the event die and red die can grant Emergency Timber before tile production. Hold one card at a time. If you have less than two wood you may spend the card for two wood before rolling. The five-second window applies to every card holder, regardless of private supplies.

Recruit a knight [outside](spec/features/local-match/README.md#req-knight-places), at a free corner on your own roads, never at a home. Without Conquestor a knight never stands in a home, and you cannot settle on a corner until your knight has left it. With Conquestor a knight can move in later, and one knight can stay on a corner that you settle.

Conquestor allows one maneuver per turn across movement, attack, capture, defeat, chasing the robber and displacing a knight. Recruiting also closes the maneuver window until your next turn. Removing your own road is independent. A new knight receives a unique positive ID even when several join in one turn.

## Rolling a seven

In Cities & Knights a ready knight outside can [chase the robber](spec/features/local-match/README.md#req-chase) from a tile that it touches. It becomes inactive, and the robber moves as on a seven, with one stolen card. With Conquestor this is the one maneuver of the turn.

In a classic game a ready knight can also [take the corner](spec/features/local-match/README.md#req-displace) of one weaker rival knight that it reaches along its own roads. The rival then moves that knight along their own roads, or takes it back if no corner is free.

In Iron World, the iron mountain produces first unless blocked. A settlement gets one iron. A city or metropolis gets two, and a linked farm adds one more for its owner. In Cities & Knights the event die resolves before this payment. There is no separate harvest for the roller. Without Iron World, no tile produces on seven.

Count all resources, including newly earned iron, plus commodities. Leave out progress cards. A hand of seven is safe. Each city wall raises that player's limit by two. With one wall you can keep nine cards. With ten cards you discard five. With eleven you still discard five.

Starting with the roller and going clockwise, each player above their limit chooses half their hand to discard, rounding down. Trading and building pause until everyone finishes. Each affected player gets one 60-second decision window (`clock.turn`). On timeout, repeatedly submit choice zero from the refreshed menu until that player has finished discarding. The roller then continues without rolling again. See the [discard sequence](spec/features/local-match/README.md#req-discard). The deck-enabled profile continues with the Cities & Knights provider's robber decision when it applies.

In new Standard games the [robber](spec/features/local-match/README.md#req-robber) starts on the desert. With Iron World or a replacement it starts off the board. Every seven, after discards, move it to a different tile. That tile stops paying buildings and farms until the robber moves again. The separate active harvest on other rolls still applies.

Steal one random resource from a rival with a settlement or city on the new tile and at least one resource card. Choose the rival if several qualify. A lone eligible rival is selected automatically. If nobody qualifies, carry on with the turn. The authority draws one card using a logged sample, weighted by the number of each resource held. The mandatory choices earn no time bonus.

## Standard development cards

Standard pack revision 22 adds an opt-in [development deck](spec/features/local-match/README.md#req-development). To enable it, use a seventh start argument of `{"development": order}` in place of `"robber"`. The host privately shuffles all 25 indices, preserves the committed order for replay, and never includes it in an in-progress public view. Each purchase spends one stone, one grain and one wool. A purchase can win immediately with a hidden Charter. Keep the newly bought actions for a later turn.

Play one older action before rolling or after production. Patrol moves the robber without a discard. Three patrols earn two points until another player has played more. Roadworks lays up to two free roads. Harvest takes two resources of your choice. Levy collects one resource type from all active opponents. The public view may show played cards, hand sizes, remaining supply and patrol totals. Only the owner sees held identities. Guilds & Knights retains its own automatic progress awards.

## Results

When a seat loses its last home, clear its remaining units, farms and roads and skip its turns. Roads cleared this way count as lost. Win by holding the sole lead at or above the chosen target or being the last player with a home. Legacy integer and omitted goals retain their cutoff after 24 turns per starting seat. In that format the highest score wins at the cutoff and a tied finish is a draw, including an immediate tie at the target.

Standard pack revision 21 introduces [Longest Route](spec/features/local-match/README.md#req-longest-route) for both placement presets. Count the longest connected trail of your own roads without using a road twice. Rival homes and knights let the trail end at their site but stop it from passing through. A unique leader with at least five roads on one trail earns two points. The existing holder keeps the award on a qualifying tie. A tie between challengers leaves it vacant if the existing holder no longer shares the lead.

Read `route.holder` for the awarded seat ID and index `route.lengths` by seat ID. A holder of zero denotes vacancy. `route_length(roads, sites, seat)` can evaluate a projected trail from public facts alone. Pass road entries `[a, b, owner]` and site entries beginning with `[owner, base]`. An empty site has owner zero.

## Dice and production

Roll two dice in Standard. The white and red sum selects every matching tile. A six or eight has five chances in 36 and a two or twelve has one. Seven has six chances in 36 and pays only an unblocked iron mountain and its linked farm before discards. On other rolls the active player receives one wood and one stone plus an extra wood for a white 1–3 or an extra stone for 4–6. On a white six, add one stone per rank of friendly knights.

In Cities & Knights roll a third die for events. The city provider reads the red and event faces first, even on seven. It reports newly awarded cards clockwise from the active seat. City improvements no longer grant a card. See the [dice contract](spec/features/local-match/README.md#req-dice) for face order and tile odds.

Each unblocked matching tile pays **every adjacent building**. A settlement gives one resource. A city gives two resources in Standard. In Cities & Knights a city or metropolis receives one wood plus paper, one stone plus coin, or one wool plus cloth. Brick, grain and iron tiles give two resources instead. A lone knight gives none. A farm adds one resource to its owner’s total once per producing tile. For example, a settlement and a city beside the same forest earn three wood in Standard, or four with a farm.

[Farm](https://github.com/sneat-games/hextlers-ext-farm) and [Iron World](https://github.com/sneat-games/hextlers-ext-iron-world) supply their own prices, eligibility checks and effects. Fixed fixtures retain their previous overlays, harvest and one credit per owner when using a terrain overlay.

Standard provides `match.local@2` and accepts [dealt islands](spec/features/local-match/README.md#req-dealt). Supply `play` with the same optional `extras` on every call, Farm first and Iron World second, omitting disabled entries. Each entry contains an `id` and the selected program’s `setup`, `produce`, `offers`, `permit` and `apply` callbacks. Standard checks the balances and charges ordinary resource prices once. Player games store six resource slots in wood, stone, brick, iron, grain and wool order. The iron slot stays zero when disabled.

## Trade

Every base resource has a specialist port. Iron World adds one for iron, except on a dealt island, which keeps its own nine ports. After rolling, exchange four identical cards for one different card at the bank. You can buy multiple cards of one kind at once, such as three grain for twelve wood. A settlement, city or metropolis on a port gives you its rate. A generic port takes three. A matching specialist takes two of its marked resource. A knight alone cannot hold a port. Control changes immediately when a home falls.

You can offer any mix of enabled resources and commodities to one or more opponents. You may also invite offers for any number of unspecified cards on either side. Each player can pass or reply with exact terms. Confirm one reply to complete a deal. You may send up to three offers and complete one deal per opponent each turn. The bank stays available after an offer closes. Only a completed exchange earns the time bonus.

Send a revision-bound `market` command to `play` for [trades and replies](spec/features/local-match/README.md#req-market). Use nine slots in each basket, the six resources followed by paper, coin and cloth. The host supplies the acting seat, checks identity, keeps offers private to participants and enforces the timer. The pack checks quantities, parties and consent on the trusted local state. Fixed test fixtures have no market. The generic `trade` declaration covers an action slot only. Its ordinary cost is zero because the market determines the actual payment.

The [Lean comparison suite](MarketCases.lean) checks eleven theorem dependencies and 1,173 rows against Starlark, including the port table, endpoint control, multi-card settlement and withdrawal. Run `go test -run TestMarket -count=1` for focused checks.

## City improvements

During a Cities & Knights game the host passes `play` a `city` dictionary containing the selected development provider’s `setup`, `event`, `produce`, `offers`, `permit`, `apply`, `limit` and `reconcile` functions. Use that same provider throughout the match. The regular Standard preset and fixed test fixtures ignore these hooks.

The [Cities & Knights pack](https://github.com/sneat-games/hextlers-ext-cities-and-knights) assigns guilds after terrain setup. Opening placements give no commodities. On a matching roll the city provider pays the guild commodity or second resource for each adjacent city or metropolis. Spend paper, coin and cloth on Science, Politics and Trade respectively. The provider controls improvement prices, supply rewards and the metropolis unlock. Each improvement spends one action. Commodity balances and improvement levels stay separate from ordinary supplies.

## Progress decks

New Cities & Knights games with decks supply a seventh start argument containing three independent permutations of 0 through 17, in event-face order. Use the same ordered lists for replay. Earlier starts use their pinned single-card behavior. The city callback dictionary adds `progress(s, op, arg)` for the deck-enabled start.

Every regular turn starts with a private pre-roll choice, even with no eligible card. After the authority roll, the selected provider may pause production for a private decision. While this is pending, `p` identifies the responding seat. Send the menu index through `step`; index zero is the timeout choice. A decision with committed randomness uses `[index, samples]`, with one sample per exclusive bound supplied privately by the provider. Host authorization and projection use the decision seat. Public card counts never include revealed victory points.

Resolve event decisions before tile production and ordinary seven discards, and finish any required progress-hand reduction before rotating. The active seat can play successive eligible cards after the roll. The [progress turn contract](spec/features/local-match/README.md#req-progress-turn) defines the sequence and the separate card, resource and market operations.

## Verification

Run `go test -count=1 -run TestLongestRoute -v` to compare the Lean trail and award kernels, test scoring transitions and measure Starlark steps with four complete road supplies.

Use Go 1.27.3, the pinned Lean toolchain and Specs Core CLI 0.68.1. Run `bash check.sh`. Use `go test -count=1 -run TestRobber` for robber turns and `lean --run pack/Standard.lean robber` for 390 placement, target and theft comparisons. Compare 896 slot decisions (80 allowed), 550 cost, income and result rows, and the complete opening map across both presets with Conquestor on and off. Run `lean --run pack/Standard.lean supplies` to compare 386 rows of starting supplies, field assignments, costs and missing ingredients per preset. Run `lean --run pack/Standard.lean dice` for 280 rows covering both islands’ numbers and odds, all 36 Standard rolls, all 216 expansion rolls and clockwise grant ordering. Run `lean --run pack/Standard.lean iron-seven` for 120 income and discard comparisons across all six ways to roll a seven. Run `lean --run pack/Standard.lean discard` for 320 debt, choice and responder-order cases. Run `lean --run pack/Standard.lean goals` to inspect 66 goal selections and 1,458 outcome cases. Run `lean --run pack/Standard.lean turns` to check clocks, card windows, maneuvers and results. Run `go test -run TestProgressTurn -count=1` for Lean phase comparisons and positive and negative provider-contract cases. The command-line slot tracks one submitted action. Run `lean --run pack/Standard.lean placement` to compare ordered menus when choosing first and last options throughout setup. Run `lean --run pack/Standard.lean starting-cards` to compare 440 hands and grants for the four choices. Run `lean --run pack/Standard.lean city` to inspect city activation, offer validation and veto decisions. Run `lean --run pack/Standard.lean roster` to check opening positions, surviving seats and results. Run `lean --run pack/Standard.lean production` to inspect terrain, tile credits and affordability. Run `lean --run pack/Standard.lean map` to inspect the ordered coordinates, tile corners, edges, home ownership and roads. The [Lean model](pack/Standard.lean) checks finite kernels and a terminal bound. It does not prove complete spatial or board transitions. The [game](https://github.com/sneat-games/hextlers) separately checks exact pins, the real providers, override dispatch, maps, bots and browser matches. Use reviewed contributions with policy, model, tests and revision changes together. AGPL-3.0-only.
