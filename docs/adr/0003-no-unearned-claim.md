# ADR-0003: The site must not claim an award the core does not give

| | |
|---|---|
| Status | Proposed |
| Date | 2026-12-23 |
| Decider | |
| Scope | llmcake |

## Context

The hero calls llmcake a task-based payment system. The economy section says agents earn slices for bug fixes, summaries, and API calls, then bank coins, multipliers, and quests. The feed shows five invented agents. The core awards a slice only for courteous, celebratory, or congratulatory feedback.

## Decision

Copy on `/` may describe only an award the running API makes, or it must say the block is a preview that is not saved. Task completion, streaks, multipliers, and daily quests are not awards until an ADR accepts them.

## Consequences

The hero, the economy cards, and the feed change before any new route is added. A visitor can tell the claim bench from the wardrobe preview.

## Alternatives considered

- Change the core so any completed task pays cake. That drops the kindness rule.
- Leave the preview unlabeled. The front page would keep promising a payout the API refuses.
