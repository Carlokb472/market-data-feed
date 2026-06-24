# Learning Path → Trading-Systems Engineer

> A full-time (~30+ hrs/wk) roadmap to break into **trading-systems / low-latency
> backend engineering**, using this repo (`market-data-feed`) as your hands-on anchor.
>
> **Who this is for:** you can already code, but finance is new. That's the normal
> starting point for this lane — the math demands here are *light-to-moderate*, and
> the hard skills (systems, networking, concurrency) are things you can already
> learn the way you learn any engineering topic. The finance is just vocabulary
> plus a mental model, and you'll have both within two weeks.
>
> **The big idea:** this repo is a real sample of the work this lane does. Instead
> of learning theory in the abstract, you'll *understand it → measure it → extend
> it into a live system → pair it with its sibling project → interview on it.*
> Every phase ends in something concrete you can show an employer.

---

## How to use this document

- Work top to bottom. Each phase has a **goal**, **what to learn**, **hands-on
  tasks tied to this repo**, a **deliverable**, and a **"Done when"** gate.
- Check boxes as you go (`- [ ]` → `- [x]`). Don't skip the "Done when" gate —
  it's how you avoid the classic self-taught trap of *watching* instead of *doing*.
- Timeboxes assume full-time. If a week runs long, that's fine — the gates matter
  more than the calendar.
- **New finance term?** Jump to the [Glossary](#appendix--plain-english-glossary)
  at the bottom. Every scary word from the explainer page is defined there in
  plain English.

**Suggested weekly cadence (full-time):**

| | |
|---|---|
| Mon–Thu | Learn + build the week's hands-on task |
| Fri | Write up what you learned in your own words (this *is* the work — see below) |
| Throughout | Keep a running `NOTES.md`; commit small and often |

> **Why the Friday write-up matters:** in interviews you'll be asked to *explain*
> these systems, not just build them. Writing forces the gaps in your
> understanding to the surface while you still have time to fix them.

---

## Phase 0 · Orient — own *this* repo (2–4 days)

**Goal:** be able to explain this codebase out loud to another engineer, including
*why* every design choice was made.

**What to learn (just enough vocab):**
- Order book, bid / ask, spread, "level" — see [Glossary](#appendix--plain-english-glossary).
- L2 (price-aggregated) vs L3 (per-order) market data.
- The **snapshot + deltas** protocol and why feeds use it.
- Sequence numbers as the mechanism for detecting gaps / duplicates.

**Hands-on (in this order):**
- [ ] Read `README.md` and open `feed-explained.html` in a browser. Don't worry
      if terms are fuzzy — the glossary has your back.
- [ ] Read `internal/feed/feed_test.go` **first**. Each test is one real-world
      hazard spelled out as a tiny scenario. Tests are the cheapest way to learn
      what a system promises.
- [ ] Read `internal/feed/feed.go` — focus on `Process()` and `drain()`. Keep the
      decision tree from section 6 of the explainer page next to you.
- [ ] Run it:
      ```bash
      go test ./...       # the sequencing / dedup / gap suite
      go run ./cmd/demo   # watch the book rebuild from a scrambled stream
      ```
- [ ] **Break it on purpose** in `cmd/demo/main.go`: reorder the delivery slice,
      add another duplicate, shrink the buffer to force a `Resync`. *Predict the
      Actions before you run it.* Being wrong here is the fastest way to learn.

**Deliverable:** a short `NOTES.md` section where you explain, in your own words:
*"What does the feed handler guarantee, and how does `drain()` make a filled gap
catch up instantly?"*

**Done when:** you can answer, without looking — *"Why does the handler buffer an
out-of-order message instead of applying it immediately?"* and *"Why is dropping a
duplicate just one integer compare, with no list of seen IDs?"*

---

## Phase 1 · Market structure — how exchanges actually work (~2 weeks)

**Goal:** build the mental model of the world this code lives in, so terms like
"the book," "a fill," or "price/time priority" are intuitive, not memorized.

**What to learn:**
- **Orders:** market vs limit orders; what it means to "post" vs "take" liquidity.
- **Order lifecycle:** new → (partial) fill → cancel / replace → done.
- **Matching & the order book:** how an exchange matches buyers to sellers; price/
  time priority; what "best bid / best ask" and "the spread" really mean.
- **Market data tiers:** L1 (top of book), L2 (aggregated by price — *what this
  repo models*), L3 (every individual order).
- **Real feed formats** (read *about* them, you don't need to implement yet):
  Nasdaq **TotalView-ITCH** (binary), **FIX** (the lingua franca of order entry),
  and why exchanges distribute data over **UDP multicast** with sequence numbers
  and gap-recovery — note how directly that maps to this repo.
- **Who's who:** market makers (post liquidity, earn the spread) vs takers;
  exchanges vs brokers vs prop firms.

**Resources (pick, don't read everything):**
- 📘 *Trading and Exchanges* — Larry Harris. The canonical practitioner book on
  market microstructure. Read the chapters on order types, the book, and market
  makers. This single book covers most of the domain interview questions.
- 📄 The **Nasdaq TotalView-ITCH** spec (free PDF) — skim it to see what a real
  feed's messages look like. You'll recognize the snapshot/delta + sequencing ideas.
- 📄 The **FIX protocol** intro (fixtrading.org) — just enough to know what FIX *is*.
- 📺 Any solid "how a stock exchange works" / "limit order book explained" talk to
  cement the visual model.

**Hands-on:**
- [ ] Map this repo's concepts onto reality: write down which real feed format each
      part of this repo is a simplified version of.
- [ ] Sketch an order book on paper, then walk a few market & limit orders through
      it by hand. Watch the bid/ask and spread move.

**Deliverable:** a `docs/how-an-exchange-works.md` you wrote yourself — orders,
matching, the book, and market data — in plain language with your own diagrams.

**Done when:** you can explain to a non-technical friend what a market maker does
and why the bid/ask spread exists, and you can point at any line of `feed.go` and
say which real-world concept it represents.

---

## Phase 2 · The systems skills this lane demands (~3 weeks)

**Goal:** develop the non-finance engineering muscles that actually get you hired
in this lane — networking, concurrency, and performance reasoning.

**What to learn:**
- **Networking:** TCP vs UDP; what **multicast** is and why exchanges use it for
  market data; how sequence numbers + gap recovery work over an unreliable
  transport. *This is literally the problem this repo solves* — now you'll
  understand the layer beneath it.
- **Concurrency (Go):** goroutines, channels, the `sync` package, the **Go memory
  model**, data races (`go test -race`), and the "one goroutine per stream"
  pattern this repo's design assumes (so it needs no locks).
- **Performance:** latency vs throughput; **percentiles (p50/p99/p999)** and why
  the tail is what matters; measuring with `testing.B` benchmarks and `pprof`;
  GC pauses and allocation; "mechanical sympathy."
- **Data structures for order books:** hash map (this repo) vs sorted structures
  (tree / skip list / array of price levels) — the trade-off between O(1) updates
  and O(1) best-bid/ask.
- **Linux basics:** the shell, processes, a little about how sockets and the
  network stack work.

**Resources:**
- 📘 *Beej's Guide to Network Programming* (free online) — TCP/UDP fundamentals.
- 📘 *Concurrency in Go* — Katherine Cox-Buday. And the official **Go Memory Model**
  page (golang.org).
- 📝 Martin Thompson's "Mechanical Sympathy" blog / the **LMAX Disruptor** paper —
  the canonical intro to low-latency thinking.
- 📘 (Reference, dip in) *Systems Performance* — Brendan Gregg, for latency/perf.

**Hands-on (against this repo):**
- [ ] Write a Go benchmark (`testing.B`) for `Process()` — measure throughput and
      per-message latency. Record p50/p99.
- [ ] Run `go test -race ./...`. Then write a small program that calls one handler
      from two goroutines and *watch the race detector fire* — proving why the
      "one goroutine per stream" rule exists.
- [ ] Profile the demo with `pprof`; find where time/allocations go.
- [ ] Swap the `map[price]size` book for a sorted structure on one side and
      benchmark best-bid/ask lookup before vs after. Write up the trade-off.

**Deliverable:** a `BENCHMARKS.md` with real numbers (throughput, p99 latency,
allocations) and a paragraph on the data-structure trade-off you measured.

**Done when:** you can explain *why* market data goes over UDP multicast (not TCP),
what p99 latency means and why it matters more than the average, and why this
handler is safe without locks.

---

## Phase 3 · Extend the anchor into a real system (~3–4 weeks)

**Goal:** turn this toy into something that consumes a **live, real exchange feed** —
the single most impressive thing on your resume for this lane. You'll be solving
the *exact* snapshot/delta/gap problem this repo models, against real data.

> **Why this is the centerpiece:** crypto exchanges publish their full market-data
> feeds **publicly, for free, no account required** — and they use the same
> snapshot+delta+sequence design this repo already implements. **Binance's** order-
> book stream is a textbook example: you fetch a REST snapshot with a
> `lastUpdateId`, stream diff events tagged with sequence ranges (`U`…`u`), buffer
> events until the snapshot anchors them, drop stale ones, and require each new
> event to continue the sequence — *exactly* `Process()` / `drain()`. Coinbase and
> Kraken offer similar public L2 feeds. This is a real production problem, and your
> repo already has the hard part written.

**Work the repo's own "Next steps" into real features — each one a resume bullet:**
- [ ] **Live transport (do this first).** Build a small client that connects to a
      real exchange's public market-data websocket, decodes its JSON into this
      repo's `Message` type, and feeds `Process()` on one goroutine. Reconcile a
      REST snapshot with the buffered stream. *Now your handler maintains a correct
      live order book for a real instrument.*
- [ ] **Resync wired up.** When `Process()` returns `Resync`, actually re-request a
      fresh snapshot and recover — closing the loop the repo currently only signals.
- [ ] **Gap timeout.** Today a gap is only declared dead on buffer overflow. Add a
      timeout: if the missing seq hasn't arrived in N ms, return `Resync`. (The
      explainer page flags this as the #1 next step — and it proves you understand
      the buffering model.)
- [ ] **Multi-symbol router.** One handler per symbol, fanned out by a router, so
      you track many instruments at once.
- [ ] **Live view + metrics.** Expose `Stats()` and render the live book in a tiny
      terminal UI or web page (you already have the explainer page's visual style
      to borrow from).

**Deliverable:** a polished repo — clean README, the explainer page updated to
mention the live feed, a short demo recording/GIF of a real order book updating in
real time, and your `BENCHMARKS.md`. This is your portfolio centerpiece.

**Done when:** you can run one command and watch a correct, live order book for a
real instrument, recovering automatically when the feed gaps — and explain every
layer from socket to book.

---

## Phase 4 · Build the sibling: a matching engine (~2–3 weeks)

**Goal:** build the project that *produces* the deltas this one *consumes* — giving
you a two-project narrative that covers both sides of an exchange.

**What to build:** a limit-order-book **matching engine** — accept limit & market
orders, match by **price/time priority**, emit fills and the resulting book deltas
(which your feed handler can then consume — a beautiful end-to-end demo).

**Why it's worth it:**
- *"Design / implement a limit order book"* is **the** classic trading-systems
  interview question. You'll have built a real one.
- It forces the order-book data-structure decisions you studied in Phase 2.
- Feed handler + matching engine = you understand an exchange from both ends.

**Hands-on:**
- [ ] Core book with price/time priority; market & limit orders; cancels.
- [ ] Emit deltas in this repo's `Message` format and pipe them into your feed
      handler — a full producer→consumer loop.
- [ ] Test suite per behavior (mirror this repo's test-per-hazard discipline).

**Deliverable:** a second polished repo, linked to this one, with a combined demo.

**Done when:** an order submitted to your matching engine flows through as a delta
and updates the live book in your feed handler, end to end.

---

## Phase 5 · Interview & job hunt (~2–3 weeks concentrated, then ongoing)

**Goal:** convert the two projects + your domain knowledge into offers.

**The interview surface for this lane:**
- **"Implement / design a limit order book"** — the signature question. You've done
  it for real (Phase 4). Be able to discuss data-structure trade-offs (Phase 2).
- **Market-data / gap-recovery design** — *your home turf.* "How would you keep a
  local book in sync with an exchange over an unreliable feed?" is literally this
  repo. Most candidates fumble it; you'll have shipped it.
- **Concurrency:** producer/consumer, races, lock-free queues, why single-threaded-
  per-stream beats locking. (You proved this with the race detector in Phase 2.)
- **Systems design:** "design a market-data distribution system," "design an
  exchange." Bring multicast, sequencing, snapshots, backpressure.
- **Language depth:** Go memory model, GC, escape analysis, allocations. (If you
  target the hardest-core HFT seats, see the C++ note below.)
- **Domain Q&A:** spreads, market makers, order types, FIX vs binary protocols,
  L1/L2/L3 — all from Phase 1.

**Where this lane hires (Go-friendly first, since that's your strength):**
- **Crypto exchanges & fintech** (often Go/Rust/Java, most open to self-taught):
  Coinbase, Kraken, and the brokerage/fintech world (Robinhood, Alpaca,
  Interactive Brokers, etc.).
- **Traditional exchanges** (Java/C++/Go infra): Nasdaq, CME, CBOE, ICE.
- **Market makers / prop / HFT:** Optiver, IMC, DRW, Jump, Citadel Securities, HRT,
  Tower, XTX, Jane Street, Five Rings, SIG, Akuna. *The lowest-latency seats here
  are C++-heavy* — see below.
- **Quant hedge funds (eng roles):** Two Sigma, Citadel, D.E. Shaw, Millennium.

> **The C++ reality (be honest with yourself):** the most extreme low-latency HFT
> roles expect strong modern C++. Your Go projects are genuinely valuable — at
> exchanges, crypto, fintech, and much of market-maker *infrastructure*, Go/Java/
> Rust are first-class. You do **not** need C++ to break in. But if you want to
> aim at the hardest-core seats later, porting your matching engine to C++ after
> Phase 4 is the highest-leverage next move. Decide based on your target list.

**Hands-on:**
- [ ] Resume framed around the two projects as *systems*, with concrete numbers
      (throughput, p99 latency) — not "built a toy," but "built a feed handler that
      maintains a correct live order book under reordering, duplication, and gaps,
      at X msg/s, p99 Y µs."
- [ ] A clean GitHub profile: both repos, good READMEs, the explainer page.
- [ ] Practice the order-book question on a whiteboard / out loud until fluent.
- [ ] Build a target list (10–20 firms from above), tailor to each, apply.

**Done when:** you can whiteboard a limit order book and design a market-data sync
system fluently, and you've started applying with a portfolio that proves both.

---

## Tracking your progress

Copy this into your `NOTES.md` and update weekly:

- [ ] Phase 0 — I can explain this repo cold
- [ ] Phase 1 — I wrote `how-an-exchange-works.md`
- [ ] Phase 2 — I benchmarked the handler; `BENCHMARKS.md` has real p99 numbers
- [ ] Phase 3 — my handler maintains a **live** real order book with auto-resync
- [ ] Phase 4 — matching engine feeds my handler end-to-end
- [ ] Phase 5 — resume + target list done; applications out

---

## Appendix · Plain-English glossary

Every term from the explainer page, defined assuming zero finance background.

- **Exchange** — the marketplace where people buy and sell an instrument (a stock,
  a crypto coin, etc.). It matches buyers with sellers and broadcasts what's
  happening.
- **Instrument / symbol** — the specific thing being traded (e.g. one stock or one
  trading pair). "One handler per symbol" = one tracker per thing.
- **Order** — a request to buy or sell. A **limit order** says "only at this price
  or better"; a **market order** says "right now, at whatever the best price is."
- **Order book** — the live list of all current buy and sell orders, organized by
  price. This repo keeps a *local copy* of it in sync with the exchange.
- **Bid** — the price someone is willing to **buy** at. **Best bid** = highest buy
  price currently offered.
- **Ask (a.k.a. offer)** — the price someone is willing to **sell** at. **Best ask**
  = lowest sell price currently offered.
- **Spread** — the gap between the best bid and the best ask. Market makers earn it.
- **Level** — one price rung in the book, with the total size available there.
- **Size** — how much (quantity) is available at a price level. In this repo,
  **size 0** means "this level is now empty — remove it."
- **L1 / L2 / L3** — how much detail the data shows. **L1** = just the best bid/ask.
  **L2** = every price level with aggregated size (*what this repo models*).
  **L3** = every individual order.
- **Market data / feed** — the firehose of updates an exchange streams so your local
  book can stay current. A **feed handler** (this repo) consumes it.
- **Snapshot** — a full picture of the book at one moment, used as the starting
  baseline. Resets local state.
- **Delta / update** — a small incremental change ("level 100 is now size 8") sent
  after the snapshot. The book = snapshot + all deltas applied in order.
- **Sequence number (seq)** — the counter stamped on each message (1, 2, 3, …) so
  you can tell if any are missing, out of order, or duplicated.
- **Out-of-order** — message #3 arrives before #2. The handler **buffers** #3 until
  #2 fills the gap.
- **Buffer** — a waiting room for messages that arrived too early to apply yet.
- **Duplicate / stale** — a message you've already applied, arriving again. Dropped,
  so the book isn't corrupted by applying it twice.
- **Gap** — a missing message (#2 never showed). The handler waits/buffers; if it
  waits too long (buffer overflows), it gives up and asks for a fresh snapshot.
- **Resync** — "I've lost sync — send me a new snapshot so I can rebuild." The
  recovery path when a gap can't be filled.
- **Idempotent** — applying the same thing twice has no extra effect. Sequence
  numbers make dedup idempotent here: a stale message is ignored automatically.
- **Drain** — after applying a message in order, immediately apply any buffered
  successors that are now next-in-line — so a filled gap "catches up" instantly.
- **Matching engine** — the exchange-side component that *matches* orders and
  *produces* the deltas this handler consumes. Your Phase 4 sibling project.
- **Price/time priority** — the rule a matching engine uses: best price first, and
  among equal prices, whoever was there first.
- **Multicast (UDP)** — a network method for sending one stream to many receivers
  efficiently. Exchanges use it for market data; it's fast but unreliable, which is
  *why* sequence numbers and gap recovery exist.
- **Latency vs throughput** — latency = how long one message takes; throughput = how
  many per second. **p99 latency** = the value 99% of messages come in under (the
  slow tail), which matters more than the average in trading.
- **Concurrency-safe** — safe to use from multiple threads at once. This repo
  deliberately *isn't* — it relies on "one goroutine per stream," because the
  sequence number already orders everything.
