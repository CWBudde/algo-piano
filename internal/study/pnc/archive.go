// Package pnc studies piano note combinations with the Zenodo 7620389 archive:
// how well isolated strikes explain recorded triads, and how strike
// corrections transfer between keys and velocities. See scripts/pnc-study.
package pnc

import (
	"archive/zip"
	"bufio"
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const archiveMD5 = "305201853f771ea5282ccbf3f90e6da9"

// contents calls yield for each record of the pinned archive. The pickles are
// read with numeric array stand-ins only: no other type can be constructed.
func contents(path string, yield func(row *kit.Object)) {
	f := kit.Must(os.Open(path))
	defer func() { _ = f.Close() }()
	h := md5.New()
	kit.Must(io.Copy(h, f))
	kit.Assert(hex.EncodeToString(h.Sum(nil)) == archiveMD5, "expected Zenodo 7620389 v1")
	z := kit.Must(zip.OpenReader(path))
	defer func() { _ = z.Close() }()
	for _, folder := range []string{"DiskPiano", "RealPianos", "DigitalPianos.pickle"} {
		var found []*zip.File
		for _, m := range z.File {
			if strings.HasPrefix(m.Name, folder+"/") && strings.HasSuffix(m.Name, ".pickle") {
				found = append(found, m)
			}
		}
		kit.Assert(len(found) == 1, "%d pickles in %s", len(found), folder)
		r := kit.Must(found[0].Open())
		rows, ok := unpickle(bufio.NewReaderSize(r, 1<<20)).(*[]any)
		kit.Assert(ok, "%s holds no list", folder)
		for _, row := range *rows {
			yield(row.(*kit.Object))
		}
		kit.Check(r.Close())
	}
}

type (
	pickleMark  struct{}
	pickleClass string
	pickleTuple []any
	pickleType  struct{ code string }
	pickleArray struct{ value kit.Array }
)

// unpickle interprets the protocol 4 opcodes that NumPy arrays in lists and
// dictionaries need. Anything else stops the study.
func unpickle(r *bufio.Reader) any {
	var stack, memo []any
	push := func(v any) { stack = append(stack, v) }
	pop := func() any {
		kit.Assert(len(stack) > 0, "pickle stack underflow")
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		return v
	}
	toMark := func() []any {
		for i := len(stack) - 1; i >= 0; i-- {
			if _, ok := stack[i].(pickleMark); ok {
				items := append([]any(nil), stack[i+1:]...)
				stack = stack[:i]
				return items
			}
		}
		panic(kit.Failure{Err: fmt.Errorf("pickle without mark")})
	}
	read := func(n int) []byte {
		b := make([]byte, n)
		kit.Must(io.ReadFull(r, b))
		return b
	}
	length := func(width int) int {
		b := make([]byte, 8)
		copy(b, read(width))
		n := binary.LittleEndian.Uint64(b)
		kit.Assert(n < 1<<31, "pickle item of %d bytes", n)
		return int(n)
	}
	tuple := func(n int) {
		kit.Assert(len(stack) >= n, "pickle stack underflow")
		t := append(pickleTuple(nil), stack[len(stack)-n:]...)
		stack = append(stack[:len(stack)-n], t)
	}
	recall := func(i int) {
		kit.Assert(i < len(memo), "unknown pickle reference")
		push(memo[i])
	}
	for {
		switch op := kit.Must(r.ReadByte()); op {
		case 0x80: // PROTO
			kit.Assert(read(1)[0] == 4, "expected pickle protocol 4")
		case 0x95: // FRAME
			read(8)
		case 0x94: // MEMOIZE
			memo = append(memo, stack[len(stack)-1])
		case 'h': // BINGET
			recall(length(1))
		case 'j': // LONG_BINGET
			recall(length(4))
		case '(':
			push(pickleMark{})
		case ']':
			push(&[]any{})
		case '}':
			push(kit.NewObject())
		case 0x8c: // SHORT_BINUNICODE
			push(string(read(length(1))))
		case 'C': // SHORT_BINBYTES
			push(read(length(1)))
		case 'B': // BINBYTES
			push(read(length(4)))
		case 'K': // BININT1
			push(length(1))
		case 'M': // BININT2
			push(length(2))
		case 'J': // BININT
			push(int(int32(binary.LittleEndian.Uint32(read(4)))))
		case 0x88, 0x89: // NEWTRUE, NEWFALSE
			push(op == 0x88)
		case 'N':
			push(nil)
		case 0x85, 0x86, 0x87: // TUPLE1..3
			tuple(int(op) - 0x84)
		case 't':
			push(pickleTuple(toMark()))
		case 0x93: // STACK_GLOBAL
			name := pop().(string)
			push(pickleClass(pop().(string) + "." + name))
		case 'R': // REDUCE
			args := pop().(pickleTuple)
			push(construct(pop().(pickleClass), args))
		case 'b': // BUILD
			state := pop().(pickleTuple)
			restore(stack[len(stack)-1], state)
		case 'e': // APPENDS
			items := toMark()
			list := stack[len(stack)-1].(*[]any)
			*list = append(*list, items...)
		case 'u': // SETITEMS
			items := toMark()
			o := stack[len(stack)-1].(*kit.Object)
			for i := 0; i+1 < len(items); i += 2 {
				o.Set(items[i].(string), items[i+1])
			}
		case '.':
			return pop()
		default:
			kit.Assert(false, "unexpected pickle opcode 0x%02x", op)
		}
	}
}

func construct(class pickleClass, args pickleTuple) any {
	switch class {
	case "numpy.core.multiarray._reconstruct":
		return &pickleArray{}
	case "numpy.dtype":
		code, _ := args[0].(string)
		switch code {
		case "f8", "c16", "i8", "f4", "i4":
			return &pickleType{code}
		}
	case "numpy.core.multiarray.scalar":
		a := arrayOf(args[0].(*pickleType), []int{1}, args[1].([]byte))
		if strings.HasPrefix(a.Type, "<i") {
			return int(a.Data[0])
		}
		return a.Data[0]
	}
	panic(kit.Failure{Err: fmt.Errorf("unexpected pickle object %s %v", class, args)})
}

func restore(v any, state pickleTuple) {
	switch v := v.(type) {
	case *pickleType:
		kit.Assert(state[1] == "<", "unexpected byte order %v", state[1])
	case *pickleArray:
		kit.Assert(len(state) == 5 && state[0] == 1, "unexpected array state")
		kind, ok := state[2].(*pickleType)
		raw, okRaw := state[4].([]byte)
		kit.Assert(ok && okRaw, "unexpected array content")
		shape := kit.Map(state[1].(pickleTuple), func(n any) int { return n.(int) })
		a := arrayOf(kind, shape, raw)
		if state[3] == true && len(shape) == 2 {
			b := a
			b.Data = make([]float64, len(a.Data))
			rows, cols := shape[0], shape[1]
			wide := len(a.Data) / (rows * cols) // 2 for complex pairs
			for i := range rows {
				for j := range cols {
					copy(b.Data[(i*cols+j)*wide:], a.Data[(j*rows+i)*wide:][:wide])
				}
			}
			a = b
		} else {
			kit.Assert(state[3] == false || len(shape) < 2, "unsupported Fortran array %v", shape)
		}
		v.value = a
	default:
		kit.Assert(false, "unexpected pickle state for %T", v)
	}
}

// arrayOf decodes raw data. Complex values stay as pairs of numbers.
func arrayOf(kind *pickleType, shape []int, raw []byte) kit.Array {
	n := 1
	for _, s := range shape {
		n *= s
	}
	code := "<" + kind.code
	if kind.code == "c16" {
		code, n = "<f8", 2*n
	}
	a := kit.RawArray(raw, code, n)
	a.Shape = shape
	if kind.code == "c16" {
		a.Type = "<c16"
	}
	return a
}

// inspect prints a summary of the archive.
func inspect(args []string) {
	kit.Args(args, 1, 1, "pnc inspect COLLECTION.zip")
	contents(args[0], func(row *kit.Object) {
		for _, k := range row.Keys() {
			switch v := row.Get(k).(type) {
			case *pickleArray:
				if len(v.value.Data) > 30 {
					fmt.Print(k, "=", v.value.Shape, " ")
				} else {
					fmt.Print(k, "=", v.value.Data, " ")
				}
			case *[]any:
				fmt.Print(k, "=", len(*v), " items ")
			default:
				fmt.Print(k, "=", v, " ")
			}
		}
		fmt.Println()
	})
}

// signals flattens the recordings of one archive row.
func signals(v any) [][]float64 {
	flat := func(a kit.Array) [][]float64 {
		kit.Assert(len(a.Shape) == 2 && a.Type == "<f8", "recordings of shape %v", a.Shape)
		return a.Rows()
	}
	switch v := v.(type) {
	case *pickleArray:
		return flat(v.value)
	case *[]any:
		return kit.Map(*v, func(item any) []float64 { return item.(*pickleArray).value.Data })
	}
	panic(kit.Failure{Err: fmt.Errorf("unexpected recordings %T", v)})
}

// velocities reads the labels and keeps their numeric type.
func velocities(v any) kit.Array {
	if a, ok := v.(*pickleArray); ok {
		return a.value
	}
	list := *v.(*[]any)
	out := kit.Array{Shape: []int{len(list)}, Type: "<i8"}
	for _, item := range list {
		if a, ok := item.(*pickleArray); ok {
			kit.Assert(len(a.value.Data) == 1, "velocity of shape %v", a.value.Shape)
			item = a.value.Data[0]
		}
		if _, ok := item.(float64); ok {
			out.Type = "<f8"
		}
		out.Data = append(out.Data, kit.Number(item))
	}
	return out
}

// extract resamples all single strikes and chords to 48 kHz.
func extract(args []string) {
	kit.Args(args, 1, 1, "pnc extract DIR")
	root := args[0]
	contents(root+"/collection.zip", func(row *kit.Object) {
		piano, note := row.Get("piano").(string), row.Get("note").(string)
		if strings.Contains(note, "Rep") {
			return
		}
		out := kit.MakeDir(root, piano)
		raw := signals(row.Get("time"))
		v := velocities(row.Get("vel"))
		kit.Assert(len(raw) == v.Len(), "%s %s: %d takes, %d velocities", piano, note, len(raw), v.Len())
		x := make([][]float64, len(raw))
		kit.Parallel(len(raw), 8, func(i int) {
			kit.Assert(len(raw[i]) == 88200 && kit.Finite(raw[i]), "%s %s: take %d", piano, note, i)
			x[i] = kit.ResamplePoly(raw[i], 160, 147)
		})
		kit.SaveNPZ(out+"/"+note+".npz", []string{"v", "x"}, v, kit.NewArray(x))
		hz, peak := []float64{}, []float64{}
		for _, s := range x {
			hz = append(hz, float64(kit.ArgMax(kit.Spectrum(s, kit.Hann(96000))))/2)
			peak = append(peak, kit.Decimals(kit.Peak(s), 4))
		}
		fmt.Println(piano, note, hz, peak)
	})
}
