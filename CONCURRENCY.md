# Go Concurrency Notes

Practical mental models for goroutines, channels, `select`, `context`, worker pools, and mutexes.

---

## 1. Goroutines

- A **goroutine** is a lightweight task managed by the Go runtime (~2 KB starting stack vs ~1 MB for an OS thread).
- **`main()` itself is Goroutine 1.**
  - Calling `FetchWithTimeout(...)` normally runs inside **Goroutine 1** (the same goroutine as `main`).
  - Only `go fn()` spawns a **new** background goroutine (Goroutine 2, 3, ...).
- `go fn()` is **fire-and-forget**:
  - The caller does not wait for it.
  - It cannot `return` values directly to the caller.
  - When `main()` exits, all remaining goroutines are killed immediately.

---

## 2. What "Blocking" Means in Go

- **Blocking** means pausing **that single goroutine** on a line until an operation can continue (e.g. waiting on a channel, `wg.Wait()`, or `time.Sleep`).
- Unlike Node.js (where blocking freezes the single JS event loop), Go parks only that paused goroutine using almost zero CPU while other goroutines keep running.
- **Deadlock:** If *every* goroutine is blocked waiting and nobody is left to wake them up, Go crashes with:
  `fatal error: all goroutines are asleep - deadlock!`

---

## 3. `sync.WaitGroup` (Waiting for Goroutines to Finish)

A `WaitGroup` is a thread-safe counter starting at `0`.

| Method | What it does |
| :--- | :--- |
| `wg.Add(n)` | Adds `n` (usually `1`) to the counter. |
| `wg.Done()` | Subtracts `1` from the counter. |
| `wg.Wait()` | Pauses the caller until the counter reaches `0`. |
| `wg.Go(fn)` *(Go 1.25+)* | Calls `wg.Add(1)`, runs `go fn()`, and calls `defer wg.Done()` automatically. |

**Rules:**
1. Always call `wg.Add(1)` **before** `go func()` (or just use `wg.Go`).
2. Always `defer wg.Done()` at the top of the goroutine if using `Add`/`Done`.
3. Never copy a `WaitGroup` — pass `*sync.WaitGroup` to functions.

---

## 4. Channels (`chan T`)

Channels do two jobs between goroutines:
1. **Transfer data safely** without shared-memory races (`ch <- val`, `val := <-ch`).
2. **Send timing/control signals** (`<-ctx.Done()`, `<-time.After(...)`).

### Channel Operations

| Operation | Syntax | Behavior |
| :--- | :--- | :--- |
| Create (unbuffered) | `ch := make(chan int)` | 0 slots — direct hand-to-hand handoff |
| Create (buffered) | `ch := make(chan int, 4)` | 4-slot queue |
| Send | `ch <- 42` | Blocks if unbuffered & no receiver, or buffer full. **Panics if closed.** |
| Receive | `v := <-ch` | Blocks if empty. Returns zero value immediately if closed & empty. |
| Receive + check | `v, ok := <-ch` | `ok == false` means closed and empty. |
| Close | `close(ch)` | Signals *"no more values will ever be sent"*. **Panics if closed twice.** |
| Range | `for v := range ch` | Receives until `ch` is closed & empty. **Deadlocks if never closed.** |

### Unbuffered vs Buffered
- **Unbuffered (`make(chan T)`):** Hand-to-hand pass. Sender pauses at `ch <- x` until a receiver reaches `<-ch` (and vice versa). Great for lockstep pipelines (`Generate` → `Square`).
- **Buffered (`make(chan T, N)`):** `N`-slot shelf. Sender drops the item and continues immediately unless all `N` slots are full. Great when you know the batch size (`make(chan string, len(services))`) or want to avoid goroutine leaks on timeouts.

### Channel Directions (Compiler Guardrails)
Channels are always created bidirectional (`make(chan int)`), then narrowed in function signatures:
- `chan T` — bidirectional (send, receive, close)
- `chan<- T` — **send-only** (arrow points **into** `chan`)
- `<-chan T` — **receive-only** (arrow comes **out of** `chan`; cannot send or `close`)

### Golden Rules for Closing
1. **Only the sender** calls `close(ch)`, never the receiver.
2. If multiple workers send to one shared `results` channel, have the coordinator run `wg.Wait()` and **then** `close(results)`.
3. Remember: `defer close(out)` runs when the **function** returns, not on each loop iteration — always put it **outside/above** the `for` loop!

---

## 5. `select`, `context.Context`, and Preventing Goroutine Leaks

- **`select`** is a `switch` for channels: it pauses the current goroutine and runs whichever `case` fires **first** (add `default:` to make it non-blocking).
- **`context.Context`** passes cancellation and deadlines down a call stack (`ctx` is always the first parameter).
  - `ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)`
  - Always `defer cancel()` so the internal timer is freed if work finishes early.
  - When the timeout hits (or `cancel()` is called), Go closes `ctx.Done()`, unblocking `case <-ctx.Done():`.

### Why `ch := make(chan string, 1)` Prevents a Goroutine Leak

With `delay = 400ms` and `timeout = 200ms`:

```text
Time   Goroutine 1 (main / FetchWithTimeout)     Goroutine 2 (go func)
────   ─────────────────────────────────────     ─────────────────────
0ms    creates ch (buffer 1)
       spawns Goroutine 2  ───────────────────▶  starts Sleep(400ms)
       hits `select` -> PAUSED (watches ch & ctx.Done())

200ms      ▲  wakes up! ctx.Done() closed!       (still sleeping...)
       runs `case <-ctx.Done():`
       returns "", "context deadline exceeded"

400ms  (already returned, gone!)                 wakes up
                                                 drops "data loaded" in ch (1 slot)
                                                 EXITS cleanly (no leak!)
```

- If `ch` were **unbuffered (`0` slots)**, Goroutine 2 would block forever on `ch <- "data loaded"` at `400ms` because nobody is left to read `ch` — leaking that goroutine in RAM forever.
- With **buffer size `1`**, Goroutine 2 drops its result into the 1 slot without blocking and exits cleanly.

---

## 6. Worker Pools (Bounded Concurrency)

Instead of spawning 50,000 goroutines for 50,000 tasks, spawn `N` fixed workers reading from one shared `jobs` channel:

1. Start `N` workers (`for j := range jobs { results <- work(j) }`).
2. Push all jobs into `jobs`, then **`close(jobs)`** (tells workers no more jobs are coming).
3. Wait for all workers with **`wg.Wait()`**, then **`close(results)`**.
4. Read `for r := range results`.

---

## 7. Data Races vs Goroutine Leaks

- **Data Race:** Two goroutines access the same memory at the same time and at least one writes, without a channel or `Mutex`. Catch with `go run -race` / `go test -race`.
- **Goroutine Leak:** A goroutine never exits (usually blocked forever on a channel). Piles up in RAM over time.

---

## 8. `sync.Mutex` & `sync.RWMutex` vs Channels

- **`sync.Mutex`:** Exclusive lock (`mu.Lock()` / `defer mu.Unlock()`). Only 1 goroutine enters at a time.
- **`sync.RWMutex`:** Many concurrent readers (`RLock`/`RUnlock`), 1 exclusive writer (`Lock`/`Unlock`). Ideal for caches and rate-limiter maps.
- **Rules:** Always `defer Unlock()`, never copy a `Mutex` (use `*Struct` pointer receivers), and never lock twice in the same call chain.

**When to use which:**
- **Mutex** → protect **shared state** in memory (map, cache, counter, rate limiter).
- **Channel** → **transfer work/data**, build **pipelines/worker pools**, or handle **timeouts & cancellation (`select`, `ctx.Done()`)**.
