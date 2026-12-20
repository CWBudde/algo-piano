package compactbank

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/csv"
	"fmt"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type spectralStrike struct {
	row, meta, times []byte
	codes            []int
}
type sweepBank struct {
	header, keys []byte
	strikes      []spectralStrike
	scores       [][]float64
}

func expand(u uint16) float64 {
	e, m := int(u>>10&31), int(u&1023)
	kit.Assert(e < 31, "nonfinite control")
	if e == 0 {
		e = 1
	} else {
		m += 1024
	}
	if u>>15 != 0 {
		m = -m
	}
	return math.Ldexp(float64(m), e-25)
}

// Separate timing deltas and requantize both quadratures together per mode.
func unpackSweep(blob []byte) sweepBank {
	le := binary.LittleEndian
	z := kit.Must(gzip.NewReader(bytes.NewReader(blob)))
	data := kit.Must(io.ReadAll(z))
	kit.Check(z.Close())
	kit.Assert(len(data) >= 8 && string(data[:4]) == "CPB1" && blob[3]&^20 == 0, "expected CPB1 with credit metadata")
	n := int(le.Uint16(data[4:]))
	kit.Assert(n >= 1 && n <= 88 && int(le.Uint16(data[6:])) == n, "expected one strike per key")
	end := 10
	if blob[3]&4 != 0 {
		end += 2 + int(le.Uint16(blob[end:]))
	}
	if blob[3]&16 != 0 {
		end += bytes.IndexByte(blob[end:], 0) + 1
	}
	bank := sweepBank{header: blob[:end]}
	data = data[8:]
	take := func(count int) []byte {
		kit.Assert(count <= len(data), "truncated CPB1")
		v := data[:count]
		data = data[count:]
		return v
	}
	table := take(55 * n)
	for i := range n {
		s := spectralStrike{row: table[i*55 : (i+1)*55]}
		key := s.row[0]
		for _, j := range []int{1, 19, 37} {
			kit.Assert(int(le.Uint16(s.row[j:])) == i, "unexpected layer mapping")
		}
		meta := take(33)
		kit.Assert(!slices.Contains(bank.keys, key) && meta[0] == key, "unexpected strike order")
		bank.keys = append(bank.keys, key)
		modes, knots, bands := int(le.Uint16(meta[11:])), int(le.Uint16(meta[13:])), int(le.Uint16(meta[15:]))
		s.meta = slices.Concat(meta, take(4*knots))
		for range modes {
			head := take(10)
			s.meta = append(s.meta, head...)
			count := int(le.Uint16(head[8:]))
			kit.Assert(count > 0, "empty mode")
			for range count - 1 {
				for {
					b := take(1)[0]
					s.times = append(s.times, b)
					if b < 128 {
						break
					}
				}
			}
			scale := math.Float32frombits(le.Uint32(take(4)))
			v := make([]float64, 2*count)
			for j := range v {
				v[j] = expand(le.Uint16(take(2)))
			}
			peak := kit.Peak(v)
			if peak == 0 {
				peak = 1
			}
			s.meta = le.AppendUint32(s.meta, math.Float32bits(float32(float64(scale)*peak/511)))
			for _, x := range v {
				s.codes = append(s.codes, 511+kit.Round(511*x/peak))
			}
		}
		s.meta = append(s.meta, take(4+knots*bands)...)
		bank.strikes = append(bank.strikes, s)
	}
	kit.Assert(len(data) == 0, "invalid CPB1 length")
	return bank
}
func packSweep(baseline, dir string, tolerance float64) []byte {
	orig := unpackSweep(kit.Must(os.ReadFile(baseline)))
	banks := map[int]sweepBank{}
	var budgets []int
	for _, file := range kit.Must(filepath.Glob(filepath.Join(dir, "*.csv"))) {
		budget, err := strconv.Atoi(strings.TrimSuffix(filepath.Base(file), ".csv"))
		if err != nil || budget < 0 {
			continue
		}
		bank := orig
		if budget != 2048 {
			bank = unpackSweep(kit.Must(os.ReadFile(strings.TrimSuffix(file, ".csv") + ".bin.gz")))
			kit.Assert(bytes.Equal(bank.header, orig.header) && bytes.Equal(bank.keys, orig.keys), "inconsistent attribution or keyboard")
		}
		records := kit.Must(csv.NewReader(bytes.NewReader(kit.Must(os.ReadFile(file)))).ReadAll())
		kit.Assert(len(records) == len(bank.keys), "wrong number of scores")
		for _, fields := range records {
			v := kit.Map(fields, func(s string) float64 { return kit.Must(strconv.ParseFloat(strings.TrimSpace(s), 64)) })
			kit.Assert(len(v) == 3 && kit.Finite(v), "expected three finite errors")
			bank.scores = append(bank.scores, v)
		}
		banks[budget] = bank
		budgets = append(budgets, budget)
	}
	slices.Sort(budgets)
	kit.Assert(len(budgets) > 0 && slices.Max(budgets) == 2048, "expected 2048.csv reference scores")
	var rows, meta, times, low, high []byte
	for i, key := range orig.keys {
		j := slices.IndexFunc(budgets, func(b int) bool {
			for k, x := range banks[b].scores[i] {
				if x > banks[2048].scores[i][k]+tolerance {
					return false
				}
			}
			return true
		})
		kit.Assert(j >= 0, "no budget for key %d", key)
		budget := budgets[j]
		s := banks[budget].strikes[i]
		kit.Assert(len(s.codes) == 2*budget, "score and bank budget mismatch")
		fmt.Println(key, budget)
		rows = append(rows, s.row...)
		meta = append(meta, s.meta...)
		times = append(times, s.times...)
		for _, v := range s.codes {
			shift := 2 * (len(low) % 4)
			if shift == 0 {
				high = append(high, 0)
			}
			high[len(high)-1] |= byte(v>>8) << shift
			low = append(low, byte(v))
		}
	}
	le := binary.LittleEndian
	n := uint16(len(orig.keys))
	raw := le.AppendUint16(le.AppendUint16([]byte("CPB2"), n), n)
	raw = append(raw, rows...)
	raw = le.AppendUint32(le.AppendUint32(raw, uint32(len(times))), uint32(len(low)))
	var buf bytes.Buffer
	z := kit.Must(gzip.NewWriterLevel(&buf, gzip.BestCompression))
	for _, part := range [][]byte{raw, times, low, high, meta} {
		kit.Must(z.Write(part))
	}
	kit.Check(z.Close())
	return slices.Concat(orig.header, buf.Bytes()[10:])
}
func spectral(args []string) {
	tol := .3
	var paths []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--tolerance" {
			i++
			kit.Assert(i < len(args), "missing tolerance")
			tol = kit.Must(strconv.ParseFloat(args[i], 64))
		} else if v, ok := strings.CutPrefix(args[i], "--tolerance="); ok {
			tol = kit.Must(strconv.ParseFloat(v, 64))
		} else {
			paths = append(paths, args[i])
		}
	}
	kit.Args(paths, 3, 3, "compact spectral baseline sweep output [--tolerance value]")
	kit.Assert(tol >= 0 && !math.IsInf(tol, 0), "invalid tolerance")
	create(paths[2], packSweep(paths[0], paths[1], tol))
}
