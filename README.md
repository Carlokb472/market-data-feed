# market-data-feed

A **market-data feed handler** in Go: it consumes a sequenced stream of order-book updates and maintains a correct local **L2 book** despite the three hazards every real feed has — **messages out of order, duplicates, and gaps** — using the standard **snapshot + deltas** protocol. Zero third-party dependencies.

This is a portfolio project showing how trading systems stay in sync with an exchange. It pairs naturally with a matching engine (which *produces* the deltas) and reuses the idempotency/dedup idea from a ledger.

## The problem it solves

A feed arrives over an unreliable transport. You will see:

| Hazard | What the handler does |
|---|---|
| **Out-of-order** (seq 3 before seq 2) | Buffer the future message; apply it automatically once the gap fills. |
| **Duplicate / stale** (seq replayed) | Drop it — applying it twice would corrupt the book (idempotent). |
| **Gap** (seq 2 never arrives) | Buffer successors; if the buffer overflows the gap is unrecoverable → tell the caller to **Resync** (request a fresh snapshot). |
| **Startup ordering** (deltas before the snapshot) | Buffer them; the snapshot sets the baseline and the buffered deltas drain in order. |

The rule is simple and strict: **apply messages only in exact sequence order.** Everything else is buffering, dropping, or resyncing around that rule.

## Protocol

- **Snapshot** — full book + the sequence baseline. Resets local state; `expected = snapshot.Seq + 1`.
- **Delta** — incremental level changes with the next `Seq`. An `Update` with `Size == 0` removes a level.

`Process(msg)` returns an `Action`: `Applied`, `Buffered`, `Duplicate`, or `Resync`.

## Design

```
internal/feed/   # the handler — no I/O
  feed.go        #   Message/Update, Handler (sequencing + buffering), Book (L2 view)
  feed_test.go
cmd/demo/        # delivers a stream out-of-order + dup + gap, prints recovery
```

The handler keeps `expectedSeq`, a `map[seq]Message` buffer for out-of-order
messages, and the local `Book` (`map[price]size` per side). On each in-order
apply it *drains* any contiguous buffered successors, and prunes buffered
messages that a newer snapshot has made stale.

## Run

Requires Go 1.22+.

```bash
go test ./...        # the full sequencing/dedup/gap test suite
go run ./cmd/demo    # watch it rebuild the book from a scrambled stream
```

## Tested behaviour

- snapshot then in-order deltas; level resize and removal (`Size == 0`)
- out-of-order message buffered, then drained automatically when the gap fills
- duplicate / stale message dropped (book unchanged); duplicate of a *buffered* message dropped
- buffer overflow on an unrecoverable gap returns `Resync`
- deltas arriving before the snapshot are buffered, then drained in order
- a fresh snapshot prunes now-stale buffered messages
- best bid / best ask correct after updates and removals

## Next steps

- **Real transport**: wrap a websocket client that decodes exchange JSON into `Message` and feeds `Process` on one goroutine; auto-request a snapshot on `Resync`.
- **Gap timeout**: request a snapshot if a gap isn't filled within N ms, not only on buffer overflow.
- **Multiple instruments**: one handler per symbol, fanned out by a router.
- **Backpressure & metrics**: bounded channel in, expose `Stats()` over a metrics endpoint.
```
