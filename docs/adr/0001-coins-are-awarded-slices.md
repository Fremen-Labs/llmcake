# ADR-0001: Cake coins are awarded slices

| | |
|---|---|
| Status | Proposed |
| Date | 2026-12-23 |
| Decider | |
| Scope | llmcake |

## Context

The front page shows a balance that starts at 1,250 and grows by 50 when someone presses **Complete Sample Task**. That number is React state. The core app awards one ledger row per kind sentence and has no balance. [Site claims into the core](../designs/site-claims-into-core.md) needs one rule before a balance exists.

## Decision

A cake coin is one awarded slice. The balance is the count of award rows in the local ledger minus the coins spent on gear. Nothing else mints a coin. A button that does not submit kind feedback does not change the balance.

## Consequences

The sample-task button cannot stay as a mint. Spending coins does not delete the award rows. The balance can be rebuilt by reading the ledger and the gear purchases.

## Alternatives considered

- Keep a second stored counter. It can drift from the ledger.
- Let the sample button mint coins. The page would pay cake for a click.
