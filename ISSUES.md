# Known issues — v1 (pre-branch review)

## 1. `createdAt` is never set — TTL expiration is broken
`store/store.go`, `SetWithExpiration`:
```go
s.Dict[key] = Object{Value: value, ttl: time.Second * time.Duration(ttlInSec)}
```
`createdAt` defaults to the zero `time.Time` (year 1), so `createdAt.Add(ttl)` is always in the past. Every key set with a TTL gets deleted on the very next reaper tick, regardless of the TTL requested. Confirmed by running `go test -run TestStore_HandlesExpiration -v` — fails.

Fix: set `createdAt: time.Now()` when constructing the `Object`.

## 2. Background goroutine never stops — resource leak
`NewStore()` spawns `handleTtlExpiration` with a `time.NewTicker(time.Second)` that runs forever. There's no `Close()`/`Stop()` method, so every `Store` (including one created per test) leaks a ticker and goroutine for the life of the process.

## 3. `Dict` is exported, defeating the mutex
`main_test.go` reaches in directly (`store.Dict[c.key]`) instead of calling `Get`, bypassing `RWMutex` entirely. This races against the background expiration goroutine (likely flagged by `go test -race`). `Dict` should be unexported; all access should go through `Get`/`Set`/`Delete`.

## 4. `Get` can't distinguish "missing key" from "empty value"
`Get` returns `s.Dict[key].Value`, which is `""` both when the key is absent and when it was explicitly set to `""`. Idiomatic Go would return `(string, bool)`.

## 5. `-1` sentinel for "no expiration" is fragile
`Set` stores `ttl: -1` and the reaper checks `c.ttl == -1`. This only works because `SetWithExpiration` can never produce exactly `-1ns` from a positive `int` — it's a magic value rather than an explicit flag (e.g. a `hasTTL bool`, or treating `ttl <= 0` as "no expiration").

## 6. Full-map scan under write lock on every tick
`handleTtlExpiration` holds the write lock while iterating the *entire* map every second, blocking all readers/writers for the duration. Fine at small scale, but doesn't scale — an expiry-ordered structure (e.g. min-heap by expiration time) would avoid scanning live, non-expiring keys.
