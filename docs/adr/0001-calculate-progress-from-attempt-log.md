# ADR 0001: Calculate progress from the attempt log

- Status: Accepted
- Date: 2026-12-18

## Context

The assessment supplies a PostgreSQL repository that stores and lists attempts. The required progress rules derive each lesson's best score, pass state, required-lesson percentage, and course completion. The scope assumes sequential requests and does not require caching or a separate progress aggregate.

## Decision

Keep PostgreSQL as the source of truth. Implement `RecordAttempt` using the supplied repository and implement `Progress` by listing one learner's attempts for the course, retaining the maximum score for each lesson, then deriving pass status and course progress from `FixedCourse`.

## Consequences

This keeps the solution small and avoids duplicated or stale progress state. Every progress request reads the learner's attempt history, so its cost grows with that history. If measurements show a problem, first consider a database aggregate or suitable index. Add caching only with an explicit consistency and failure policy.

## Requirement traceability

`Service.Progress` comments link the calculation to the numbered rules in `ASSIGNMENT.md`: initialize all lessons for rule 8, retain each maximum for rules 1 and 3, apply the passing threshold for rule 2, and count only required lessons for rules 4-6. Tests in `internal/course/service_test.go` use Given/When/Then comments to state which acceptance rules each scenario verifies.

## Scope

Attempt ID idempotency, concurrent-request safety, and Redis behavior remain design discussion topics for this assessment. They are not part of the required implementation.
