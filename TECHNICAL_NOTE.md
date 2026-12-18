# Technical Note

## 1. Design decision

Describe one decision in your implementation, why you chose it, and its tradeoff.

Use PostgreSQL as the source of truth and calculate progress from stored attempts. This avoids duplicated state, at the cost of reading attempt history for each progress request.

## 2. Design questions

### Retried requests

How would you enforce globally unique attempt IDs, return the original result for an identical replay, and return 409 for different content under the same ID? Consider simultaneous requests with the same ID.

Add a unique constraint on `attempt_id`. On conflict, compare all request fields and return the stored result for an identical replay or 409 for different content. The database constraint arbitrates simultaneous inserts.

### Concurrent requests

Two attempts with distinct IDs and scores of 90 and 70 arrive simultaneously for the same learner and lesson.

Can your implementation lose the higher score? What could a simultaneous progress read observe? What should a new read return after both writes have committed? Is any protection needed?

Distinct attempts are separate inserts, so neither overwrites the other's score. A read during writes may see one or both. After both commit, a new read should return 90. No extra protection is needed under the sequential-request assumption.

### Redis

Suppose attempt history grows and progress reads become slow.

Would you use Redis? What would you store, how would it stay consistent with PostgreSQL, and what would happen if Redis were unavailable or its data were lost? An alternative approach is welcome.

First measure query time and consider a PostgreSQL aggregate or index. If Redis is justified, cache derived progress, keep PostgreSQL authoritative, and fall back to it when Redis is unavailable or its data is lost.

## 3. Limitations and production readiness

List any limitations or unfinished work, and what you would verify before production use.

Idempotency and concurrent-request guarantees are outside scope. Before production, verify retry behavior, constraints, query performance, observability, and dependency recovery.

## 4. Time and AI tools

Time spent: In progress. Timer started at 12:02 ICT on December 18, 2026. Add final elapsed time before submission.

AI tools used: Codex helped review setup, analyze the assignment, and draft this note. Update to include any implementation or test assistance.
