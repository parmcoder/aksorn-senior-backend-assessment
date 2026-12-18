# ADR 0001: Calculate progress from the attempt log

- Status: Proposed
- Date: 2026-12-18

## Context

The assessment supplies a PostgreSQL repository that stores and lists attempts. The required progress rules derive each lesson's best score, pass state, required-lesson percentage, and course completion. The scope assumes sequential requests and does not require caching or a separate progress aggregate.

## Decision

Keep PostgreSQL as the source of truth. Implement `RecordAttempt` using the supplied repository and implement `Progress` by listing one learner's attempts for the course, retaining the maximum score for each lesson, then deriving pass status and course progress from `FixedCourse`.

## Consequences

This keeps the solution small and avoids duplicated or stale progress state. Every progress request reads the learner's attempt history, so its cost grows with that history. If measurements show a problem, first consider a database aggregate or suitable index. Add caching only with an explicit consistency and failure policy.

## Scope

Attempt ID idempotency, concurrent-request safety, and Redis behavior remain design discussion topics for this assessment. They are not part of the required implementation.
