package draft

import "testing"

// TestReverseLeavesTheThreadingAlone checks the one thing reading a threading from the other
// selvedge has to do: give back the ends in the other order without touching the threading it
// was read from. A draft is mirrored, tromped and measured over and over from the same
// threading, so a reversal that writes into its input leaves every later reading of that draft
// wrong in a way that still validates and still weaves.
func TestReverseLeavesTheThreadingAlone(t *testing.T) {
	threading := Threading{1, 2, 3, 4, 1, 2, 3, 4}
	reversed := threading.Reverse()
	same(t, reversed, []int{4, 3, 2, 1, 4, 3, 2, 1}, "Reverse")
	same(t, threading, []int{1, 2, 3, 4, 1, 2, 3, 4}, "the threading after Reverse")
	// Reversing twice gives the threading back, which cannot hold if the reversal is not one.
	same(t, reversed.Reverse(), []int{1, 2, 3, 4, 1, 2, 3, 4}, "Reverse twice")
	// The answer and the input are not the same memory.
	reversed[0] = 2
	if threading[7] != 4 {
		t.Fatalf("writing to the answer changed the threading to %v", threading)
	}

	// A point draw reversed is the point draw read from the other end.
	point, err := Point(4, 12)
	if err != nil {
		t.Fatalf("Point: %v", err)
	}
	same(t, point.Reverse(), []int{2, 3, 4, 3, 2, 1, 2, 3, 4, 3, 2, 1}, "a point draw reversed")
	same(t, point, []int{1, 2, 3, 4, 3, 2, 1, 2, 3, 4, 3, 2}, "the point draw after Reverse")

	// Mirroring a draft reverses its threading and leaves the draft it came from alone.
	built, err := Lookup("twill-2-2")
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	mirrored, err := built.Mirror()
	if err != nil {
		t.Fatalf("Mirror: %v", err)
	}
	same(t, mirrored.Threading, []int{4, 3, 2, 1, 4, 3, 2, 1}, "the mirrored threading")
	same(t, built.Threading, []int{1, 2, 3, 4, 1, 2, 3, 4}, "the threading after Mirror")

	// An odd number of ends reverses about its middle end.
	odd := Threading{1, 2, 3}
	same(t, odd.Reverse(), []int{3, 2, 1}, "an odd threading reversed")
	same(t, odd, []int{1, 2, 3}, "the odd threading after Reverse")
}
