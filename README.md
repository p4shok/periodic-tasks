# Task Service

This service now supports recurring healthcare staff tasks in addition to the existing task CRUD operations.

## What was added

- Recurrence rules for:
  - `daily` with `every_n_days`
  - `monthly` with `day_of_month` from `1` to `30`
  - `specific_dates`
  - `day_parity` with `even` or `odd`
- Task classification:
  - `standard` for regular tasks
  - `recurring_template` for tasks that define a schedule
  - `generated` for concrete tracker tasks created from a template
- Occurrence generation endpoint:
  - `POST /api/v1/tasks/generate?from=YYYY-MM-DD&to=YYYY-MM-DD`

## How it works

Recurring tasks are stored as templates with recurrence settings. The service does not blindly pre-create future tasks.

Instead, it:

1. Validates and stores the recurrence rule on task creation or update.
2. Expands the rule into concrete dates for a requested period.
3. Creates concrete `generated` tasks for those dates.
4. Prevents duplicates for the same template and date.

This means the scheduling behavior is deterministic, testable, and safe to run repeatedly for the same date range.

## Approaches used

- `SOLID`: recurrence logic is separated from transport and persistence concerns.
- `OOP`: behavior is centered around domain models and service/repository abstractions.
- `Clean Architecture`: domain, use case, repository, and transport layers remain isolated.
- Template + materialization approach: recurring tasks are stored as rules, and tracker tasks are generated on demand.
- Idempotent generation: duplicate generated tasks are avoided at the database level.
- Validation-first design: each recurrence type is normalized and checked before persistence.
- Test-driven verification for core logic: recurrence expansion and generation behavior are covered by unit tests.

## Main API points

- `POST /api/v1/tasks`
- `GET /api/v1/tasks`
- `GET /api/v1/tasks/{id}`
- `PUT /api/v1/tasks/{id}`
- `DELETE /api/v1/tasks/{id}`
- `POST /api/v1/tasks/generate?from=YYYY-MM-DD&to=YYYY-MM-DD`
