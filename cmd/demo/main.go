// Command demo feeds a sequenced market-data stream to the handler — but
// delivered out of order, with a duplicate and a gap — and shows it rebuild the
// correct book regardless.
//
//	go run ./cmd/demo
package main

import (
	"fmt"

	"github.com/Carlokb472/market-data-feed/internal/feed"
)

func main() {
	h := feed.New(0)

	// The "true" stream the exchange intends (in sequence order).
	snapshot := feed.Message{Seq: 0, Type: feed.Snapshot, Updates: []feed.Update{
		{Side: feed.Bid, Price: 100, Size: 5}, {Side: feed.Bid, Price: 99, Size: 3},
		{Side: feed.Ask, Price: 101, Size: 4}, {Side: feed.Ask, Price: 102, Size: 6},
	}}
	d1 := feed.Message{Seq: 1, Type: feed.Delta, Updates: []feed.Update{{Side: feed.Bid, Price: 100, Size: 8}}}
	d2 := feed.Message{Seq: 2, Type: feed.Delta, Updates: []feed.Update{{Side: feed.Ask, Price: 101, Size: 0}}}
	d3 := feed.Message{Seq: 3, Type: feed.Delta, Updates: []feed.Update{{Side: feed.Bid, Price: 98, Size: 4}}}
	d4 := feed.Message{Seq: 4, Type: feed.Delta, Updates: []feed.Update{{Side: feed.Ask, Price: 103, Size: 5}}}
	d5 := feed.Message{Seq: 5, Type: feed.Delta, Updates: []feed.Update{{Side: feed.Bid, Price: 99, Size: 0}}}

	// Deliver them the way a real network would: out of order, with a duplicate.
	delivery := []struct {
		label string
		msg   feed.Message
	}{
		{"snapshot seq0", snapshot},
		{"delta seq1", d1},
		{"delta seq3 (arrives early — GAP)", d3},
		{"delta seq2 (fills the gap)", d2},
		{"delta seq1 AGAIN (duplicate)", d1},
		{"delta seq4", d4},
		{"delta seq5", d5},
	}

	for _, step := range delivery {
		action := h.Process(step.msg)
		fmt.Printf("%-36s -> %-9s  (pending=%d, next-expected=%d)\n",
			step.label, action, h.Pending(), h.Expected())
	}

	fmt.Println("\nFinal book (rebuilt correctly despite reordering/dup/gap):")
	printBook(h.Book())

	s := h.Stats()
	fmt.Printf("\nStats: applied=%d buffered=%d duplicates=%d resyncs=%d\n",
		s.Applied, s.Buffered, s.Duplicates, s.Resyncs)
}

func printBook(b *feed.Book) {
	asks := b.Asks() // low -> high
	for i := len(asks) - 1; i >= 0; i-- {
		fmt.Printf("  ASK  %5d  x %d\n", asks[i].Price, asks[i].Size)
	}
	fmt.Println("  - - - spread - - -")
	for _, lv := range b.Bids() { // high -> low
		fmt.Printf("  BID  %5d  x %d\n", lv.Price, lv.Size)
	}
}
