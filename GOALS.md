# Goals — v3 (`third-try` branch)

Distilled from `ISSUES.md` on `second-try`. This attempt is done when all of the following hold.

## 1. Correct, self-contained expiration
- A read (`Get`) never returns a value past its TTL, regardless of whether the background reaper has ticked yet — expiration must be checked on the read path itself, not only by the reaper.
- The reaper stays as a cleanup mechanism (to free memory for keys nobody reads again), not the sole source of truth for correctness.

## 2. `Store` has a lifecycle
- `NewStore()` is paired with a `Close()`/`Stop()` that stops the background goroutine deterministically.
- Every test that creates a `Store` stops it — no leaked tickers/goroutines across the test suite (verify with `go test -race` and no leftover goroutines).

## 3. Locking that scales past a full-map scan
- The reaper does not hold a write lock while scanning every key once a second. Use an expiry-ordered structure (e.g. a min-heap keyed by expiration time) or similar, so idle/non-expiring keys are never touched.

## 4. A wire protocol designed before it's coded
- Pick an unambiguous framing up front (e.g. newline-delimited with a safe separator that can't appear in keys/values, length-prefixed, or a minimal RESP-like format) instead of `strings.Split(request, "-")`.
- Keys and values may contain arbitrary bytes (including `-`) without corrupting parsing.
- Requests aren't silently truncated by a fixed-size single `Read()` — read until the frame is complete (delimiter or declared length).

## 5. Connections aren't one-shot
- A single TCP connection can serve more than one request (keep-alive / command pipelining), closer to how Redis/memcached behave.

## 6. Server layer has test coverage
- `parseRequest` (or its v3 equivalent) has table-driven tests covering valid input, malformed input, and edge cases (empty value, value containing the delimiter, missing TTL, non-numeric TTL).
- At least a basic integration test drives the TCP server end-to-end (dial, send, assert response) for `set`, `get`, `delete`, and TTL expiry.

## 7. Clean shutdown
- SIGINT/SIGTERM stops accepting new connections, lets in-flight requests finish (or times them out), and stops the store's background goroutine before the process exits.

## 8. Verified before calling it done
- `go vet ./...` and `go build ./...` are clean.
- `go test ./... -race` passes with no leaked goroutines.
- End of implementation: write `ISSUES.md` for this branch the same way as v1/v2, documenting what got fixed and what's still open for the next attempt.
