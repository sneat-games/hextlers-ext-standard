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

#### REQ: turn

Start with two settlements belonging to opposing seats and one outgoing road each. Twelve road pieces per seat, including the first road. A turn harvests one wood and one ore, plus a roll bonus of wood on 1–3 or ore on 4–6. On six add one ore per rank of friendly knights. Choose one operation from the fresh menu. Pay its listed wood and ore. Bank exchange trades two wood for one ore. A pass banks the harvest. Grow via one unused adjacent edge from a friendly site or own road end, never through an opponent. Build on a free endpoint of your road, then upgrade to a city in either mode, and to metropolis only in the expansion. Settlement, city and metropolis score one, two and three respectively. Seven points or eliminating the other side’s last home wins immediately. After 48 total actions compare points and allow a draw.

Use the selected Cities & Knights provider for all upgrades. Knights are available in the expansion and also with Conquestor in Standard. Recruit at a friendly home or own road end. Promote individually to three. Without combat allow one per site. With combat use the selected Conquestor campaign and resolver for movement, garrisons, road removal and combined attacks. Controls always re-evaluate the menu. All domain decisions and state changes belong to Starlark. Only accept trusted reachable state. The host checks turn identity and supplies one audited roll per live turn. No action may include a subsequent attack in the same turn.

## Acceptance Criteria

### AC: rules

**Given** every mode and action kind, **when** querying availability, **then** Lean agrees with Starlark for every profile, eligibility, cost and slot combination. Exercise harvest, construction, termination, costs and the board invariants with the pinned providers in the host. A missing provider fails closed.

## Open Questions

How should these parameters change after balance trials?

---
*This document follows the https://specscore.org/feature-specification*
