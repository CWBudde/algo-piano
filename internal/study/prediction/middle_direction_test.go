package main

import "testing"

// Does the second direction also help below 88?
//
// It predicted omitted strikes better on 88, 93, 98 and 101. On 88 three free
// tones are enough, so nothing seemed to be missing there. If it helps on all
// keys, it belongs in the model.
//
// Arms one and two of TestSecondDirectionFit get the same search here. The
// strings keep the range of the earlier fits, as on 88. The rule was fixed
// before the first fit. On the omitted strikes two must have a lower mean
// distance than one
//
//  1. in every stream, averaged over the keys and both splits,
//
//  2. on at least seven of nine keys, averaged over streams and splits,
//
//  3. with no more fits that fail the level or velocity check.
//
// One is also compared with the existing fits. That decides nothing.
var middleDirectionKeys = []int{60, 62, 64, 67, 70, 73, 76, 81, 84}
var middleDirectionArms = []string{"one", "two"}

func TestMiddleDirectionFit(t *testing.T) {
	secondSearch(t, middleDirectionKeys, middleDirectionArms)
}

func TestMiddleDirectionVerify(t *testing.T) {
	secondVerify(t, middleDirectionKeys, middleDirectionArms)
}

// No fit overwrites one of the treble, and the strings keep their range.
func TestMiddleDirection(t *testing.T) {
	seen := map[string]bool{}
	for _, study := range []struct {
		keys []int
		arms []string
	}{{secondKeys, secondArms}, {middleDirectionKeys, middleDirectionArms}} {
		for _, key := range study.keys {
			for _, arm := range study.arms {
				f := &secondFit{arm: arm, run: refitRun{Key: key, Held: 80}}
				if seen[f.path("")] {
					t.Fatal(f.path(""))
				}
				seen[f.path("")] = true
				if a := f.axis(0); key <= 88 && a.hi != 4 {
					t.Fatal(key, a)
				}
			}
		}
	}
}
