# Review rubric

Use this rubric for the independent review required by [AGENTS.md](AGENTS.md)
before every push or merge. One reviewer scores every applicable dimension.

Score each dimension 0-10 using the anchors below, with a one-line
justification that cites at least one location. The **overall score** is the
weighted mean of the scored dimensions, then capped:

- Any open **high-severity security or memory-safety** finding caps the
  overall score at **6**.
- Any open **high-severity correctness** finding (data loss, wrong results on
  normal input, crash on a common path) caps it at **7**.
- Any open **high-severity performance or memory-efficiency** finding
  (measured user-visible stall, frame drops, or growth that runs out of
  memory on a normal workload) caps it at **8**.

Dimensions that don't apply (e.g. concurrency in a single-threaded CLI) are
marked `n/a` and left out of the mean. Don't skip one just because it's hard
to judge.

## Score anchors (all dimensions)

| Score | Meaning |
| --- | --- |
| 10 | Exemplary. Nothing to change; you'd use it to teach. |
| 9 | Excellent. Only nitpicks. |
| 8 | Good. A few medium issues, no high ones. |
| 7 | Acceptable. Several medium issues, or one high issue that's contained. |
| 5-6 | Weak. Repeated problems; changes here are risky. |
| 3-4 | Poor. The dimension is mostly ignored. |
| 0-2 | Broken or dangerous. |

## Severity and confidence

- **high**: exploitable, data loss or corruption, crash, leak or UB on a
  reachable path, or a design flaw that blocks change.
- **medium**: a real bug in an edge case, a maintainability cost felt on
  every change, a missing check at a trust boundary that isn't reachable
  today.
- **low**: style, naming, small duplication, docs.
- **confidence**: `confirmed` (you ran something that shows it), `likely`
  (you traced the path by reading), `possible` (a pattern that's often wrong;
  say what would confirm it).

## Dimensions (default weight in brackets)

### 1. Correctness [3]
Does the code do what it claims on normal input, edge cases (empty, max,
zero, negative, unicode, very large), and failure paths? Off-by-one errors,
wrong conditions, integer overflow and truncation, float comparisons, time
zones, units, and invariants that aren't upheld.

### 2. Security [3]
Trust boundaries are identified and input is validated there. Injection
(SQL, shell, path traversal, template, deserialisation), authn/authz checks
on every path, secrets in code or logs, cryptography (no home-made crypto,
correct modes, constant-time comparisons, real randomness), TOCTOU, safe
defaults, least privilege, dependency CVEs, and what an attacker controls.

### 3. Memory and resource management [3]
Ownership and lifetimes are clear and consistent: who allocates, who frees,
and how the reader can tell. Leaks on error paths, use-after-free, double
free, buffer bounds, uninitialised reads, aliasing. Non-memory resources too:
file descriptors, sockets, locks, threads, timers, subscriptions and
listeners, temp files. Bounded growth (caches, queues, buffers), allocation
in hot paths, and copies of large data. GC languages: leaks through
retained references, unclosed resources, unbounded collections.

### 4. Error handling [2]
Errors are propagated or handled, never silently swallowed. Messages carry
context. Partial failures leave a consistent state (rollback, cleanup).
Retries are bounded, panics/aborts are reserved for real invariants, and
errors that cross a boundary don't leak internals.

### 5. Readability [2]
Names say what things are. Functions do one thing and fit on a screen.
Control flow is shallow; there are no clever tricks without a reason. The
code is consistently formatted, comments explain *why*, and there's no dead
code or commented-out blocks. A new contributor can follow the main path.

### 6. Modularity and cohesion [2]
Each module has one job and a small surface. Coupling is low: no god
objects, no global mutable state shared across modules, no circular
dependencies. Logic is duplicated nowhere that matters. Abstractions match
the problem (not too many layers, not too few).

For Go changes, consider constructor validation, explicit dependency
injection, small interfaces defined by callers, package state and
initialisation, configuration complexity, and context ownership. Apply the
repository's documented Go conventions.

### 7. Separation of domain [2]
Domain logic is separate from infrastructure (I/O, frameworks, databases,
transport, UI). Dependencies follow the repository's architecture (e.g. the domain
doesn't import the HTTP layer). Domain concepts have their own types instead
of raw strings and maps. Business rules live in one place and the
boundaries between bounded contexts are explicit.

### 8. Concurrency [2]
Shared state is protected or not shared. Lock ordering avoids deadlocks;
no work is done under a lock that could block. Races, async cancellation
and cleanup, thread safety of the libraries used, atomics used correctly,
and no blocking calls on event loops.

### 9. Performance [2]
Time spent where users feel it: startup, latency of common operations,
throughput, frame/render time, CPU at idle and under load. Algorithms fit
the data sizes; no N+1 queries, repeated work in loops, quadratic scans,
needless serialisation round trips, or blocking I/O on hot or UI paths;
I/O is batched or streamed; caches exist where work repeats and are
invalidated correctly. Judge against the hot paths and any measurement you have (see
"Performance and memory evidence" below), not intuition.

### 10. Tests and testability [2]
Important behaviour and the bugs found here are covered by tests that would
fail if the code broke. Edge cases and error paths are tested. Tests are
deterministic, fast and readable. The code can be tested without the real
network, clock or filesystem (seams, injection).

### 11. API and interface design [1]
Public interfaces are small, consistent and hard to misuse: types encode
the constraints, there are no boolean traps, and the defaults are safe.
Errors are part of the contract, and compatibility/versioning is
considered for public APIs.

### 12. Dependencies and build [1]
Dependencies are needed, maintained, pinned and licence-compatible. The
build is reproducible, warnings are enabled and clean, and configuration
is separate from code.

### 13. Documentation [1]
README/setup instructions work, public APIs are documented, non-obvious
decisions are recorded, and the docs match the code.

### 14. Memory efficiency [2]
How much memory the code uses, as opposed to whether it uses it safely
(that's dimension 3). Steady-state and peak footprint (RSS, heap), growth
over time (state that grows with history instead of with current data),
allocations and frees on hot paths, copies of large data, intermediate
buffers that could be streamed or written straight into a writer, retained
buffers and caches without a bound or an owner, data layout (padding,
pointer-heavy structures where a flat array would do), and arenas or pools
that never shrink. Judge against the measured baseline.

### 15. Simplicity and economy [2]
The change has no more code than the problem needs (owner decision
2026-12-08). Flag:

- **Speculative code:** options, flags, hooks, config, plugin points or
  generic type parameters that nothing uses yet.
- **Extra layers:** a layer that only forwards calls, a wrapper around a
  single call, a manager or helper type with one method.
- **Interfaces without a reason:** one implementation and no test that
  needs the seam.
- **Duplication:** a new helper where one already exists in the codebase or
  the standard library.
- **Unneeded defensive code:** checks for states the types or callers
  already rule out.
- **Size:** a large diff where a small one would do, and dead or
  unreachable code.

Ask: could this do the same job with fewer lines, types, files or concepts
and stay as readable and correct? Removing code counts in its favour.
Simplicity never excuses missing error handling, missing validation at a
trust boundary, or removing the seams tests need. Severity: medium when
everyone pays for the extra code on every change (a needless layer,
framework or config system); low for a stray wrapper or option. Dead
code, duplication and extra layers are scored here only, not again under
dimensions 5 and 6.

## Performance and memory evidence

Dimensions 9 and 14 follow stricter evidence rules than the rest, because
"this looks slow" is the most common confident false positive:

- Every finding names the **hot path** it affects (using architecture docs or
  profiles where available) and how often it runs. Code that runs
  once at startup or on an error path is not a performance finding unless
  the measurement says it matters.
- Every finding gives an **estimated impact** with its reasoning (e.g. "one
  extra JSON round trip per IPC call, ~5 µs on a 1 KB payload, ~3% of the
  call") and **how to measure it** (the benchmark, profiler or counter, the
  input, and what number should move).
- A finding confirmed by an existing measurement or one the reviewer ran is `confirmed`; one traced by reading is `likely`; a
  pattern match is `possible`.
- Don't ask for micro-optimisation (inlining, branch tweaks, manual SIMD)
  without a profile showing the code is hot. Don't trade safety,
  correctness or readability for a gain nobody measured.
- Severity: **high** = a user-visible stall, frame drop, or growth that
  ends in running out of memory on a normal workload; **medium** = a
  measurable cost on a hot path (≥5% of its time or memory) or unbounded
  growth on an uncommon workload; **low** = a measurable but small cost,
  or a likely cost not yet measured.

## Additional dimensions where applicable

### 16. Laws and rule files [3]
Check changes to laws, guards, enforcing tests and protected subjects
against the repository's documented rules. The pull or merge request
explains each affected law and why it changes. Tests still enforce the
law's intent, and the repository's law checks pass.

### 17. Owner readability [3]
Apply the repository's readability rules and baseline where defined.
Check nesting, nested literals, function length, behaviour-switching
boolean parameters and compound conditions.

### 18. One source of truth [3]
Each fact the change relies on has an authoritative source. Check that
callers use it consistently, especially for permissions, registries and
shared rules.

### 19. Upgrade safety [2]
Check upgrades over existing data, rollback and interactions between
versions that can run together. Check that migrations are idempotent and
fail closed where applicable.

## Scores and verdict

- **Ready to push** (to a branch): no open confirmed high finding, and an
  overall score of at least 8.
- **Ready to merge** (the pull or merge request): overall at least 9 from the last
  review of the whole branch, and no open confirmed high or medium finding.
