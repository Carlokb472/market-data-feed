package feed

import "testing"

func snap(seq uint64, ups ...Update) Message {
	return Message{Seq: seq, Type: Snapshot, Updates: ups}
}
func delta(seq uint64, ups ...Update) Message {
	return Message{Seq: seq, Type: Delta, Updates: ups}
}
func up(side Side, price, size int64) Update {
	return Update{Side: side, Price: price, Size: size}
}

func bestBid(t *testing.T, h *Handler) int64 {
	t.Helper()
	p, ok := h.Book().BestBid()
	if !ok {
		t.Fatal("no best bid")
	}
	return p
}

func TestSnapshotThenInOrderDeltas(t *testing.T) {
	h := New(0)
	if a := h.Process(snap(0, up(Bid, 100, 5), up(Ask, 101, 5))); a != Applied {
		t.Fatalf("snapshot action = %v", a)
	}
	if a := h.Process(delta(1, up(Bid, 100, 8))); a != Applied { // resize bid
		t.Fatalf("delta1 action = %v", a)
	}
	if a := h.Process(delta(2, up(Ask, 101, 0))); a != Applied { // remove ask level
		t.Fatalf("delta2 action = %v", a)
	}
	if got := bestBid(t, h); got != 100 {
		t.Errorf("best bid = %d, want 100", got)
	}
	if bids := h.Book().Bids(); len(bids) != 1 || bids[0].Size != 8 {
		t.Errorf("bid level = %+v, want 100 x8", bids)
	}
	if _, ok := h.Book().BestAsk(); ok {
		t.Errorf("ask should have been removed")
	}
}

func TestOutOfOrderBuffersThenDrains(t *testing.T) {
	h := New(0)
	h.Process(snap(0, up(Bid, 100, 1)))
	h.Process(delta(1, up(Bid, 100, 5))) // in order -> expected becomes 2
	// Now deliver seq 3 before seq 2 -> 3 buffers, then 2 applies and drains 3.
	if a := h.Process(delta(3, up(Bid, 103, 3))); a != Buffered {
		t.Fatalf("seq3 action = %v, want Buffered", a)
	}
	if h.Pending() != 1 {
		t.Errorf("pending = %d, want 1", h.Pending())
	}
	if a := h.Process(delta(2, up(Bid, 102, 2))); a != Applied {
		t.Fatalf("seq2 action = %v, want Applied", a)
	}
	// After applying 2, buffered 3 should have drained automatically.
	if h.Pending() != 0 {
		t.Errorf("pending = %d, want 0 (3 should have drained)", h.Pending())
	}
	if h.Expected() != 4 {
		t.Errorf("expected seq = %d, want 4", h.Expected())
	}
	if bids := h.Book().Bids(); len(bids) != 3 {
		t.Errorf("want 3 bid levels (100,102,103), got %+v", bids)
	}
}

func TestDuplicateDropped(t *testing.T) {
	h := New(0)
	h.Process(snap(0, up(Bid, 100, 1)))
	h.Process(delta(1, up(Bid, 100, 9)))
	if a := h.Process(delta(1, up(Bid, 100, 1))); a != Duplicate { // replay seq 1
		t.Fatalf("replay action = %v, want Duplicate", a)
	}
	// Book must reflect the first application, not the duplicate.
	if bids := h.Book().Bids(); bids[0].Size != 9 {
		t.Errorf("bid size = %d, want 9 (duplicate must not apply)", bids[0].Size)
	}
}

func TestDuplicateOfBufferedDropped(t *testing.T) {
	h := New(0)
	h.Process(snap(0))
	h.Process(delta(3, up(Bid, 103, 3))) // buffered
	if a := h.Process(delta(3, up(Bid, 103, 9))); a != Duplicate {
		t.Errorf("buffered duplicate action = %v, want Duplicate", a)
	}
	if h.Pending() != 1 {
		t.Errorf("pending = %d, want 1", h.Pending())
	}
}

func TestGapOverflowTriggersResync(t *testing.T) {
	h := New(3) // tiny buffer
	h.Process(snap(0))
	// expected is 1; flood with far-future seqs that can never fill.
	h.Process(delta(10, up(Bid, 1, 1)))
	h.Process(delta(11, up(Bid, 2, 1)))
	h.Process(delta(12, up(Bid, 3, 1)))
	if a := h.Process(delta(13, up(Bid, 4, 1))); a != Resync {
		t.Fatalf("4th future msg action = %v, want Resync (buffer full)", a)
	}
	if h.Stats().Resyncs != 1 {
		t.Errorf("resyncs = %d, want 1", h.Stats().Resyncs)
	}
}

func TestDeltaBeforeSnapshotBufferedThenApplied(t *testing.T) {
	h := New(0)
	// Deltas arrive before the snapshot (common at startup) -> buffered.
	if a := h.Process(delta(2, up(Ask, 200, 2))); a != Buffered {
		t.Fatalf("pre-snapshot delta action = %v, want Buffered", a)
	}
	if a := h.Process(delta(1, up(Bid, 100, 1))); a != Buffered {
		t.Fatalf("pre-snapshot delta action = %v, want Buffered", a)
	}
	// Snapshot at seq 0 -> expected becomes 1 -> drains buffered 1 then 2.
	h.Process(snap(0, up(Bid, 99, 9)))
	if h.Pending() != 0 {
		t.Errorf("pending = %d, want 0 after snapshot drains buffer", h.Pending())
	}
	if h.Expected() != 3 {
		t.Errorf("expected = %d, want 3", h.Expected())
	}
	if p, _ := h.Book().BestAsk(); p != 200 {
		t.Errorf("best ask = %d, want 200", p)
	}
}

func TestSnapshotPrunesStaleBuffer(t *testing.T) {
	h := New(0)
	h.Process(snap(0))
	h.Process(delta(5, up(Bid, 5, 1))) // buffered (future)
	if h.Pending() != 1 {
		t.Fatalf("pending = %d, want 1", h.Pending())
	}
	// A fresh snapshot at seq 10 makes the buffered seq-5 stale; it must be pruned.
	h.Process(snap(10))
	if h.Pending() != 0 {
		t.Errorf("pending = %d, want 0 (stale buffered msg pruned)", h.Pending())
	}
	if h.Expected() != 11 {
		t.Errorf("expected = %d, want 11", h.Expected())
	}
}

func TestLevelRemovalAndBestPrices(t *testing.T) {
	h := New(0)
	h.Process(snap(0,
		up(Bid, 100, 1), up(Bid, 99, 1), up(Bid, 101, 1),
		up(Ask, 105, 1), up(Ask, 104, 1),
	))
	if p := bestBid(t, h); p != 101 {
		t.Errorf("best bid = %d, want 101", p)
	}
	if p, _ := h.Book().BestAsk(); p != 104 {
		t.Errorf("best ask = %d, want 104", p)
	}
	h.Process(delta(1, up(Bid, 101, 0))) // remove top bid
	if p := bestBid(t, h); p != 100 {
		t.Errorf("best bid after removal = %d, want 100", p)
	}
}
