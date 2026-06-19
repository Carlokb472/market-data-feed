// Package feed implements a market-data feed handler: it consumes a sequenced
// stream of book updates and maintains a correct local L2 order book despite the
// hazards every real feed has — messages arriving out of order, duplicates, and
// gaps (dropped messages).
//
// The protocol is the standard "snapshot + deltas" model exchanges use:
//   - A Snapshot establishes the full book and the sequence baseline.
//   - Each Delta carries the next sequence number and incremental level changes.
//
// The handler applies messages strictly in sequence order. A future message is
// buffered until the gap before it fills; a stale/duplicate message is dropped
// (idempotent); if the buffer overflows the gap is deemed unrecoverable and the
// caller is told to Resync (request a fresh snapshot).
package feed

import "sort"

// Side of the book a level belongs to.
type Side uint8

const (
	Bid Side = iota
	Ask
)

// MsgType distinguishes a full snapshot from an incremental delta.
type MsgType uint8

const (
	Snapshot MsgType = iota
	Delta
)

// Update sets the resting size at a price level. Size <= 0 removes the level.
type Update struct {
	Side  Side
	Price int64
	Size  int64
}

// Message is one sequenced feed message.
type Message struct {
	Seq     uint64
	Type    MsgType
	Updates []Update
}

// Action reports what the handler did with a message.
type Action uint8

const (
	Applied   Action = iota // applied in order (may have drained buffered messages too)
	Buffered                // out of order / before snapshot — stored for later
	Duplicate               // already seen / stale — dropped
	Resync                  // gap unrecoverable (buffer full) — caller must re-snapshot
)

func (a Action) String() string {
	switch a {
	case Applied:
		return "Applied"
	case Buffered:
		return "Buffered"
	case Duplicate:
		return "Duplicate"
	case Resync:
		return "Resync"
	default:
		return "Unknown"
	}
}

// Stats are running counters for observability.
type Stats struct {
	Applied    uint64
	Buffered   uint64
	Duplicates uint64
	Resyncs    uint64
}

// Handler maintains the local book and the sequencing state. It is not safe for
// concurrent use; feed handlers run on a single goroutine per stream.
type Handler struct {
	book        *Book
	expectedSeq uint64
	initialized bool
	buffer      map[uint64]Message
	maxBuffer   int
	stats       Stats
}

// New returns a handler. maxBuffer caps how many out-of-order messages may wait
// before a gap is declared unrecoverable (default 128).
func New(maxBuffer int) *Handler {
	if maxBuffer <= 0 {
		maxBuffer = 128
	}
	return &Handler{book: newBook(), buffer: make(map[uint64]Message), maxBuffer: maxBuffer}
}

// Process ingests one message and returns the Action taken.
func (h *Handler) Process(msg Message) Action {
	if msg.Type == Snapshot {
		h.book.reset()
		for _, u := range msg.Updates {
			h.book.apply(u)
		}
		h.expectedSeq = msg.Seq + 1
		h.initialized = true
		h.stats.Applied++
		h.drain()
		return Applied
	}

	// Delta.
	if h.initialized {
		if msg.Seq < h.expectedSeq {
			h.stats.Duplicates++
			return Duplicate // already applied / stale
		}
		if msg.Seq == h.expectedSeq {
			h.applyDelta(msg)
			h.drain() // a fill may unblock buffered successors
			return Applied
		}
	}

	// Future message, or a delta before any snapshot: buffer it.
	if _, dup := h.buffer[msg.Seq]; dup {
		h.stats.Duplicates++
		return Duplicate
	}
	if len(h.buffer) >= h.maxBuffer {
		h.stats.Resyncs++
		return Resync
	}
	h.buffer[msg.Seq] = msg
	h.stats.Buffered++
	return Buffered
}

func (h *Handler) applyDelta(msg Message) {
	for _, u := range msg.Updates {
		h.book.apply(u)
	}
	h.expectedSeq = msg.Seq + 1
	h.stats.Applied++
}

// drain discards stale buffered messages and applies any contiguous run of
// buffered messages starting at expectedSeq.
func (h *Handler) drain() {
	for seq := range h.buffer {
		if seq < h.expectedSeq {
			delete(h.buffer, seq) // stale — superseded by what we've applied
		}
	}
	for {
		msg, ok := h.buffer[h.expectedSeq]
		if !ok {
			break
		}
		delete(h.buffer, h.expectedSeq)
		h.applyDelta(msg)
	}
}

// Book returns the live local book.
func (h *Handler) Book() *Book { return h.book }

// Pending is the number of buffered (not-yet-applied) messages.
func (h *Handler) Pending() int { return len(h.buffer) }

// Expected is the next sequence number the handler is waiting for.
func (h *Handler) Expected() uint64 { return h.expectedSeq }

// Stats returns the running counters.
func (h *Handler) Stats() Stats { return h.stats }

// Book is a local L2 (price-aggregated) view of the order book.
type Book struct {
	bids map[int64]int64 // price -> size
	asks map[int64]int64
}

func newBook() *Book {
	return &Book{bids: make(map[int64]int64), asks: make(map[int64]int64)}
}

func (b *Book) reset() {
	b.bids = make(map[int64]int64)
	b.asks = make(map[int64]int64)
}

func (b *Book) apply(u Update) {
	m := b.bids
	if u.Side == Ask {
		m = b.asks
	}
	if u.Size <= 0 {
		delete(m, u.Price)
		return
	}
	m[u.Price] = u.Size
}

// BestBid is the highest bid price (and whether one exists).
func (b *Book) BestBid() (int64, bool) { return extreme(b.bids, true) }

// BestAsk is the lowest ask price (and whether one exists).
func (b *Book) BestAsk() (int64, bool) { return extreme(b.asks, false) }

func extreme(m map[int64]int64, max bool) (int64, bool) {
	if len(m) == 0 {
		return 0, false
	}
	var best int64
	first := true
	for p := range m {
		if first || (max && p > best) || (!max && p < best) {
			best, first = p, false
		}
	}
	return best, true
}

// Level is a price/size pair in a depth snapshot.
type Level struct {
	Price int64 `json:"price"`
	Size  int64 `json:"size"`
}

// Bids returns bid levels, best (highest) first.
func (b *Book) Bids() []Level { return levels(b.bids, true) }

// Asks returns ask levels, best (lowest) first.
func (b *Book) Asks() []Level { return levels(b.asks, false) }

func levels(m map[int64]int64, descending bool) []Level {
	out := make([]Level, 0, len(m))
	for p, s := range m {
		out = append(out, Level{Price: p, Size: s})
	}
	sort.Slice(out, func(i, j int) bool {
		if descending {
			return out[i].Price > out[j].Price
		}
		return out[i].Price < out[j].Price
	})
	return out
}
