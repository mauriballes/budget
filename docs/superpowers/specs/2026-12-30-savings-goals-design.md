# Savings goals

Status: approved by Mauricio on 2026-12-30.

## Why

A monthly target asks for the same amount every month. A vacation or a debt needs one total, such as 20,000 Bs, by a date or whenever it gets there.

## Behavior

- In Settings a category has no target, a monthly target, or a savings goal: a total and an optional date.
- With a date, the plan splits what is left across the months through the goal's month and offers to assign this month's share. Skipping a month raises the later shares; extra money lowers them.
- Without a date, the plan shows how much is left and asks for nothing.
- Money put in counts. Spending does not set the goal back. Money in the category when the goal is set counts.

## Approaches

1. **Count the money put in (picked by Mauricio).** Fits trips and debts paid in parts.
2. **Count the money still there.** Fits an emergency fund kept full, but buying flights would undo the trip's progress.

## Non-goals

- Goals in the due list, reminders, refilling goals, and a category with both a target and a goal.

## API

- `/v1` categories return `goal` and `goal_date`, and `PATCH /v1/categories/{id}` accepts them. `"goal": 0` clears both. Existing fields do not change.
- `/v1/plan` categories with a goal also return `goal_progress`: `saved`, `to_go`, and `needed` (this month's missing share), in minor units.

ADR 0004 records the exact rules.
