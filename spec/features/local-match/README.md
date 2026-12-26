---
format: https://specscore.org/feature-specification
status: Implementing
---

# Feature: Standard local match

> [SpecsCore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-standard/spec/features/local-match?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-standard/spec/features/local-match?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-standard/spec/features/local-match?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-standard/spec/features/local-match?op=request-change) |
**Status:** Implementing
**Source Ideas:** —

## Summary

Run an original two-seat game on a compact island.

## Problem

A player needs a complete, bounded island match in either preset. The same code must decide and apply each turn locally.

## Behavior

#### REQ: intersections

Terrain occupies 19 pointy hexagons. Settlements, cities, metropolises and knights occupy shared corner intersections. Each road occupies one tile side between adjacent intersections. A side shared by two tiles has one identity and can hold only one road.

Enumerate terrain by increasing axial row `r`, then column `q`, where `max(|q|, |r|, |q+r|) ≤ 2`. From each centre `[2q+r, 3r]`, take clockwise offsets `[0,-2], [1,-1], [1,1], [0,2], [-1,1], [-1,-1]`. Assign unique `coords` a zero-based site ID in increasing y then x order. Each `tiles` entry contains those six IDs. Include the closing side. Sort each endpoint pair in ascending order, deduplicate pairs and sort the resulting `edges` lexicographically. Seat one starts at site 22 with road 17–22. Seat two starts at site 31 with road 31–36.

#### REQ: turn

Start with two settlements belonging to opposing seats and one outgoing road each. Twelve road pieces per seat, including the first road. A turn harvests one wood and one ore, plus a roll bonus of wood on 1–3 or ore on 4–6. On six add one ore per rank of friendly knights. Choose one operation from the fresh menu. Pay its listed wood and ore. Bank exchange trades two wood for one ore. A pass banks the harvest. Grow via one unused adjacent edge from a friendly site or own road end, never through an opponent. Build on a free endpoint of your road, then upgrade to a city in either mode, and to metropolis only in the expansion. Settlement, city and metropolis score one, two and three respectively. Seven points or eliminating the other side’s last home wins immediately. After 48 total actions compare points and allow a draw.

Use the selected Cities & Knights provider for all upgrades. Knights are available in the expansion and also with Conquestor in Standard. Recruit at a friendly home or own road end. Promote individually to three. Without combat allow one per site. With combat use the selected Conquestor campaign and resolver for movement, garrisons, road removal and combined attacks. Controls always re-evaluate the menu. All domain decisions and state changes belong to Starlark. Only accept trusted reachable state. The host checks turn identity and supplies one audited roll per live turn. No action may include a subsequent attack in the same turn.

## Acceptance Criteria

### AC: intersections

**Given** either preset with Conquestor on or off, **when** a match starts, **then** Lean and Starlark agree on all coordinates, tile corner lists, edges, opening settlements and roads. All 54 intersections form one connected graph with 72 unique sides. Exactly 36 intersections have three neighbours and 18 have two. Opening settlements and roads mirror each other through the centre. **When** a player builds a road, **then** one piece is spent and neither player may build over it in either direction.

### AC: rules

**Given** every mode and action kind, **when** querying availability, **then** Lean agrees with Starlark for every profile, eligibility, cost and slot combination. Exercise harvest, construction, termination, costs and the board invariants with the pinned providers in the host. A missing provider fails closed.

## Open Questions

How should these parameters change after balance trials?

---
*This document follows the https://specscore.org/feature-specification*
