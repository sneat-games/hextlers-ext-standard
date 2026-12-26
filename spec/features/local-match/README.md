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

The first player to seven points or last remaining player wins. At 24 × N total actions the sole highest score wins. A tie for highest among living players is a draw, recorded as N + 1. Zero means play continues.

#### REQ: placement

Start player games and their replays with `[mode,combat,N,"place"]` on an empty board. Take 4 × N free placement steps in pairs. In seat order 1 through N each player places a settlement and then one adjacent unused road. In reverse order N through 1 each player places a second settlement in Standard or a city in the expansion, then another adjacent unused road. Each opening road spends one of twelve pieces. Rank offered sites by number of adjacent tiles, then access to iron, then access to brick, then ascending site ID. Any legal site is selectable. No resource is required, including for the starting city in Iron World.

Start each player with one wood and one stone plus one unit of each enabled extra resource. The first building grants no resources. The second immediately grants one additional unit of each touching tile’s resource, once per tile, even for a city. This placement bonus is independent of the starting bank and later rolls. The fixed test fixtures skip placement and this bonus.

During placement `opening` runs from 1 through 4 × N. Odd steps select a habitation. Even steps select a road incident to the previous building’s site, recorded in `openingSite`. Otherwise the site is −1. Set `opening` to zero when finished. The host submits one index from the current opening menu. Reject stale or invalid choices and all rolls until the last road. Keep the first regular turn unspent. Ignore elimination and victory during setup. After the last road, seat one may roll.

#### REQ: spacing

New habitations require an empty building site at least two edges from every existing habitation. Apply this to both placement rounds and later settlements for every start mode. Knights alone do not impose spacing. Existing habitations upgrade in place.

#### REQ: turn

After placement, cycle through the surviving seats. Each seat has twelve road pieces in total, including every road placed during the opening. A turn harvests one wood and one ore, plus a roll bonus of wood on 1–3 or ore on 4–6. On six add one ore per rank of friendly knights. Choose one operation from the fresh menu. Pay ordinary resource costs from the active bank. The city provider handles commodity costs for improvements. Bank exchange trades two wood for one ore. A pass banks the harvest. Grow via one unused adjacent edge from a friendly site or own road end, never through an opponent. Build on a free endpoint of your road, then upgrade to a city in either mode, and to metropolis only in the expansion. Settlement, city and metropolis score one, two and three respectively.

Use the selected Cities & Knights provider for all upgrades. Knights are available in the expansion and also with Conquestor in Standard. Recruit at a friendly home or own road end. Promote individually to three. Without combat allow one per site. With combat use the selected Conquestor campaign and resolver for movement, garrisons, road removal and combined attacks. Controls always re-evaluate the menu. All domain decisions and state changes belong to Starlark. Only accept trusted reachable state. The host checks turn identity and supplies one audited roll per live turn. No action may include a subsequent attack in the same turn.

#### REQ: production

All player games produce from tiles. With neither extra selected preserve the original two balances and harvest. The fixed fixture without extras retains its harvest alone. With Farm or Iron World enabled use wood, stone (ore), brick and iron in that order. Keep the active player’s harvest. For tile index `i` use wood on even and stone on odd indices, with die value `1 + min(i,18-i) % 6`. Apply selected resource overlays at setup without changing those die values. On every matching roll, each seat with at least one adjacent settlement, city or metropolis gains one unit of the tile resource. A knight alone earns none. Then call each selected provider’s production effect once for that tile, including when no home remains.

#### REQ: extras

Use the host’s selected Farm then Iron World programs, omitting disabled entries. Setup receives a fresh four-slot cost table and bank, may set starting balances and prices, and returns a disjoint tile-to-resource overlay. Reject invalid resource indices, negative or malformed vectors, overlapping overlays and changes to selected IDs during a match. Combine standard and provider offers. For every candidate require each selected provider’s Boolean permit. Ordinary actions additionally require sufficient resources in every slot and Standard availability. Farm actions require Farm enabled. Reject unknown action kinds. Recompute the menu on submission. Debit ordinary resource prices once before applying the move. For a farm action invoke each selected provider’s apply callback once. Keep provider prices and bonuses in their own programs.

#### REQ: city-economy

A Cities & Knights game started with placement requires the city callbacks from the selected development program throughout the game. Standard games and fixed fixtures ignore them. Initialize the city state once after resource overlays. Keep commodities separate from resources. Opening placements grant no commodities. On a regular roll invoke city production once for each matching tile after ordinary production and selected resource effects.

Only the city provider may offer `["improve", track, level]`, using integer track IDs 0–2 and levels 1–5. Reject malformed or duplicate offers and attempts to inject improvements from another source. Require a Boolean city permit on every regular candidate, including metropolises, and all selected resource permits on improvements. Rebuild the menu at submission. An accepted improvement invokes city apply once in place of resource debit, ordinary availability and combat resolution. Use the common scoring, victory and turn transition. The city provider owns guild assignment, prices, rewards, unlocks and progression.

Validate each seat’s three nonnegative integer commodity counts and three integer levels from zero through five after every operation. Validate the resource bank even with neither resource pack selected. Reject inconsistent counts or negative balances.

## Acceptance Criteria

### AC: intersections

**Given** either preset with Conquestor on or off, **when** a match starts, **then** Lean and Starlark agree on all coordinates, tile corner lists and edges. The placement board starts empty. Only the fixed test fixtures have predefined openings. All 54 intersections form one connected graph with 72 unique sides. Exactly 36 intersections have three neighbours and 18 have two. In fixed fixtures, pairs 1–2 and 3–4 mirror each other through the centre whenever both seats in the pair play. **When** a player builds a road, **then** one piece is spent and neither player may build over it in either direction.

### AC: placement

**Given** each player count in each preset, **when** choosing the first legal option throughout placement or the last legal option throughout placement, **then** Lean and Starlark agree on the active seat, building or road and ordered options. The first home leaves the starting bank unchanged. The second immediately adds exactly one resource per touching tile. Each seat starts regular play with its chosen two homes, their chosen roads and ten spare road pieces. Scores are two in Standard and three in the expansion. Reject rolls, stale choices and nonincident roads during setup.

### AC: spacing

**Given** a site bordering a habitation, **when** placing a building or settling a road end, **then** exclude that site from the legal menu even when the neighbouring habitation belongs to the current player. Verify that a site two edges away can still be selected.

### AC: roster

**Given** two, three or four seats, **when** playing a match, **then** Lean and Starlark agree on the opening, next live seat and outcomes. Reject counts outside that range. Pass-only games draw at 48, 72 and 96 actions respectively. Test seats three and four winning, elimination while others continue, and clearing only the eliminated seat’s property. A 5–3–3 finish goes to seat one. A 5–5–3 finish draws.

### AC: production

**Given** a tile with any combination of empty corners, bare knights or homes, **when** a roll matches, **then** credit each represented home owner exactly once. A different roll pays nothing for that tile. Verify that even the placement game without extras pays from tiles on the first regular roll. Compare terrain, representative ownership patterns, and four-slot affordability decisions against Lean.

### AC: extras

**Given** substitute providers with custom costs, bonuses and vetoes, **when** rolling and spending, **then** use those prices and effects, honor both vetoes and spend one complete price for one turn. Invalid overlays, resource vectors, permits and mismatched provider IDs fail closed. Starting a subsequent plain match restores the original two-slot economy.

### AC: city-economy

**Given** each preset and start form, **when** selecting a city provider, **then** only a placement expansion requires and invokes it. Verify the provider decision and improvement format against Lean. Exercise a nonfirst opening site and road, matching tile calls, city vetoes, resource vetoes, one improvement per action, invalid balances and malformed offers. Preserve ordinary resources except for provider rewards. Reject a missing provider and any improvement offered by a resource pack.

### AC: rules

**Given** every mode and ordinary action kind, **when** querying availability, **then** Lean agrees with Starlark over 896 profile, eligibility, cost and slot combinations with 80 successes. Exercise harvest, construction, termination, costs and the board invariants with the pinned providers in the host. A missing provider fails closed.

## Open Questions

How should these parameters change after balance trials?

---
*This document follows the https://specscore.org/feature-specification*
