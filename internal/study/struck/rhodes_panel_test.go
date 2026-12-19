package struck

import "testing"

func TestRhodesPanelHold(t *testing.T) {
	var counts [12]int
	for start := 28; start < 100; start += 3 {
		held := 0
		for k := start; k < start+3; k++ {
			if rhodesPanelHold(k) {
				held++
				counts[k%12]++
			}
		}
		if held != 1 {
			t.Fatal(start, held)
		}
	}
	for pc, n := range counts {
		if n != 2 {
			t.Fatal(pc, n)
		}
	}
	for _, k := range []int{28, 29, 45, 100} {
		if rhodesPanelHold(k) {
			t.Fatal(k)
		}
	}
}
