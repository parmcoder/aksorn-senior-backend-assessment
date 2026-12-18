# Repository guidance

## Commits

- When asked to create a commit, use the Conventional Commits format: `<type>(optional scope): <description>`.
- Do not create commits unless the user explicitly asks for one.
- Keep each commit focused on the requested change.

## Assessment workflow

- Follow `ASSIGNMENT.md` as the source of truth for scope and acceptance criteria.
- Treat the four-hour limit as covering specification review, implementation, tests, and `TECHNICAL_NOTE.md`. Track the user's stated start time and elapsed time when available, and stop when they reach the limit.
- Keep the solution proportionate. Do not add optional retry, concurrency, caching, or infrastructure work to the implementation unless the user explicitly chooses an extension.
- Pair with the user by explaining design choices and asking them to reason through tradeoffs. Keep them able to explain and change every submitted line.
- Before coding, agree on the implementation approach and immediate task. Then work in small reviewable steps, checking the required behaviors in `ASSIGNMENT.md`.
- In service code, add concise comments that link non-obvious behavior to the relevant numbered requirements in `ASSIGNMENT.md`. In tests, use Given/When/Then comments and explain which acceptance rule each scenario verifies.
- Keep `TECHNICAL_NOTE.md` within the README's half-page limit. Mark unknowns as questions instead of inventing time spent, test results, or production claims.

## Local setup

- `.tool-versions` is the source of truth for asdf tool versions.
- Makefile container targets support `CONTAINER_ENGINE`, which defaults to Docker. Use `make <target> CONTAINER_ENGINE=podman` for Podman.
