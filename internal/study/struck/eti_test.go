package struck

import (
	"archive/zip"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

func TestETICatalog(t *testing.T) {
	var z zip.Reader
	for k := 28; k <= 100; k++ {
		note := strings.Fields("C C# D D# E F F# G G# A A# B")[k%12]
		for take := 42; take > 0; take-- {
			name := fmt.Sprintf("ETI Roads MKII/ETI Roads MKII Samples/ETI_MKII_SUS_%s%d_%03d_%02d.ncw", note, k/12-2, 100+take/2, take)
			z.File = append(z.File, &zip.File{FileHeader: zip.FileHeader{Name: name}})
		}
	}
	ix := etiCatalog(&z)
	for k := 28; k <= 100; k++ {
		if ix[k][0].take != 42 || ix[k][1].take != 40 || ix[k][2].take != 41 || ix[k][41].take != 1 {
			t.Fatalf("rank order for %d", k)
		}
	}
	if etiParse("ETI_MKII_SUS_D#4_705_02.ncw").key != 75 {
		t.Fatal("octave convention")
	}
}

func TestETIDecay(t *testing.T) {
	x := make([]float64, 3*etiRate)
	for i := range x {
		s := float64(i) / etiRate
		x[i] = math.Sin(2*math.Pi*440*s) * math.Pow(10, -s)
	}
	v, flags := etiFeatures(x, 69)
	if math.Abs(v[4]) > .01 || math.Abs(v[5]-1.1) > .05 || math.Abs(v[6]-2.1) > .05 || flags != "" {
		t.Fatalf("pitch or duration %v %s", v, flags)
	}
	for _, j := range []int{7, 8, 11} {
		if math.Abs(v[j]+20) > .01 {
			t.Fatalf("slope %d = %g", j, v[j])
		}
	}
	_, flags = etiFeatures(x[:etiRate], 69)
	if !strings.Contains(flags, "censored40") {
		t.Fatal("missed truncated tail")
	}
}

func TestETIHoldout(t *testing.T) {
	jobs := etiJobs()
	if len(jobs) != 28 {
		t.Fatal(len(jobs))
	}
	paths := map[string]bool{}
	for _, j := range jobs {
		if paths[j.path("")] {
			t.Fatal("duplicate fit", j)
		}
		paths[j.path("")] = true
		if j.gap {
			if j.key != 64 && j.key != 86 {
				t.Fatal("hidden key leaked", j)
			}
		} else if len(j.ranks) > 1 {
			for _, r := range etiHold {
				if slices.Contains(j.ranks, r) {
					t.Fatal("hidden rank leaked", j)
				}
			}
		}
	}
}

func TestETIFullSplit(t *testing.T) {
	for k := 28; k <= 100; k++ {
		j := etiFullJob(k)
		if j.key != k || !slices.Equal(j.ranks, []int{1, 6, 11, 16, 21, 26, 31, 36, 42}) {
			t.Fatal(j)
		}
		held := etiHeldRanks(j)
		if len(held) != 33 {
			t.Fatal(held)
		}
		for r := 1; r <= 42; r++ {
			if slices.Contains(held, r) == slices.Contains(j.ranks, r) {
				t.Fatalf("invalid split at %d", r)
			}
		}
	}
}
