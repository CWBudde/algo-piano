package struck

import (
	"math"
	"net/http/httptest"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestLossListeningLevels(t *testing.T) {
	var ch [4][]float64
	for j := range ch {
		ch[j] = make([]float64, 2*opening)
		for i := range ch[j] {
			ch[j][i] = float64(1+j) * math.Sin(2*math.Pi*440*float64(i)/sr)
			if j == 2 {
				ch[j][i] *= -1
			}
		}
	}
	ch[3][opening] = 500
	x := lossAudio(ch[:])
	for j, y := range x {
		if kit.Peak(y) > .900001 {
			t.Fatal(j, kit.Peak(y))
		}
		if j < 4 && math.Abs(kit.RMS(y[:opening])-kit.RMS(x[0][:opening])) > 1e-10 {
			t.Fatal(j)
		}
		if j >= 4 {
			for i, v := range y {
				if math.Abs(v-(x[0][i]-x[j-3][i])) > 1e-10 {
					t.Fatal(j, i)
				}
			}
		}
	}
	if kit.Peak(x[4]) > 1e-10 || kit.Peak(x[5]) == 0 {
		t.Fatal("incorrect residual")
	}
}

func TestLossListenAccess(t *testing.T) {
	calls := 0
	h := lossHandler(func(k, r int) []byte { calls++; return []byte{byte(k), byte(r)} })
	for _, tc := range []struct {
		url  string
		code int
	}{
		{"http://" + lossAddr + "/", 200},
		{"http://" + lossAddr + "/strike?key=28&rank=1", 200},
		{"http://" + lossAddr + "/strike?key=100&rank=42", 200},
		{"http://" + lossAddr + "/strike?key=27&rank=1", 404},
		{"http://" + lossAddr + "/strike?key=28&rank=43", 404},
		{"http://" + lossAddr + "/fit.json", 404},
		{"http://example.org/strike?key=28&rank=1", 404},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tc.url, nil))
		if w.Code != tc.code {
			t.Fatal(tc, w.Code)
		}
	}
	if calls != 2 {
		t.Fatal(calls)
	}
}
