# Hextlers · Standard

A two-seat island race to seven points. The [match contract](spec/features/local-match/README.md) covers both presets. The Cities & Knights module provides development primitives including cities in Standard. The expansion unlocks knights and metropolises. Conquestor enables armies in either mode.

The [script](pack/standard.star) exports the manifest action and its companion play function. Call play on a private copy of reachable state with a Boolean lookup for resolved development and duel actions and the selected Conquestor campaign and resolver if enabled. A single move spends the turn. Roll separately before the next action. Building next to an enemy is allowed. Only network growth through an enemy is prohibited. A knight can occupy a bare road end before settling it.

Use Go 1.27.3, the pinned Lean toolchain and Specs Core CLI 0.68.1. Run `bash check.sh`. Compare 416 slot decisions and 550 cost, income and result rows. The [Lean model](pack/Standard.lean) checks finite kernels and a terminal bound. It does not prove complete spatial or board transitions. The [game](https://github.com/sneat-games/hextlers) separately checks exact pins, the real providers, override dispatch, maps, bots and browser matches. Use reviewed contributions with policy, model, tests and revision changes together. AGPL-3.0-only.
