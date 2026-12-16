package kit

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

// Root is the repository this tool was built from. PIANO_ROOT overrides it,
// which lets a study patch or measure a frozen snapshot.
func Root(elem ...string) string {
	root := os.Getenv("PIANO_ROOT")
	if root == "" {
		_, file, _, _ := runtime.Caller(0)
		root = filepath.Join(filepath.Dir(file), "../../..")
	}
	return filepath.Join(append([]string{root}, elem...)...)
}

// Array is a C-ordered numeric array as stored by NumPy.
type Array struct {
	Shape []int
	Data  []float64
	// Type is the NumPy type to store, "<f8" if empty.
	Type string
}

// Len is the extent of the first axis.
func (a Array) Len() int { return a.Shape[0] }

// At returns the sub-array at an index of the first axis, sharing its data.
func (a Array) At(i int) Array {
	n := len(a.Data) / a.Shape[0]
	return Array{Shape: a.Shape[1:], Data: a.Data[i*n : (i+1)*n : (i+1)*n], Type: a.Type}
}

// Rows views a two-dimensional array as a matrix.
func (a Array) Rows() [][]float64 {
	Assert(len(a.Shape) == 2, "expected a matrix, got shape %v", a.Shape)
	x := make([][]float64, a.Shape[0])
	for i := range x {
		x[i] = a.At(i).Data
	}
	return x
}

// Ints returns the data as integers.
func (a Array) Ints() []int { return Map(a.Data, func(v float64) int { return int(v) }) }

// NewArray flattens a matrix.
func NewArray(x [][]float64) Array {
	a := Array{Shape: []int{len(x), len(x[0])}}
	for _, row := range x {
		a.Data = append(a.Data, row...)
	}
	return a
}

var npyHeader = regexp.MustCompile(`'descr': '([^']+)', 'fortran_order': (True|False), 'shape': \(([^)]*)\)`)

// ParseNPY reads one array of a real type.
func ParseNPY(data []byte) Array {
	Assert(len(data) > 12 && string(data[:6]) == "\x93NUMPY", "no NPY data")
	start, n := 10, int(binary.LittleEndian.Uint16(data[8:]))
	if data[6] > 1 {
		start, n = 12, int(binary.LittleEndian.Uint32(data[8:]))
	}
	Assert(start+n <= len(data), "truncated NPY header")
	m := npyHeader.FindStringSubmatch(string(data[start : start+n]))
	Assert(m != nil, "unsupported NPY header %q", data[start:start+n])
	a := Array{Shape: []int{}, Type: m[1]}
	size := 1
	for _, s := range strings.Split(m[3], ",") {
		if s = strings.TrimSpace(s); s != "" {
			a.Shape = append(a.Shape, Must(strconv.Atoi(s)))
			size *= a.Shape[len(a.Shape)-1]
		}
	}
	Assert(m[2] == "False" || len(a.Shape) < 2, "Fortran order is not supported")
	a.Data = numbers(data[start+n:], a.Type, size)
	return a
}

func numbers(raw []byte, kind string, n int) []float64 {
	width, read := 0, func([]byte) float64 { return 0 }
	le := binary.LittleEndian
	switch kind {
	case "<f8":
		width, read = 8, func(b []byte) float64 { return math.Float64frombits(le.Uint64(b)) }
	case "<f4":
		width, read = 4, func(b []byte) float64 { return float64(math.Float32frombits(le.Uint32(b))) }
	case "<i8":
		width, read = 8, func(b []byte) float64 { return float64(int64(le.Uint64(b))) }
	case "<i4":
		width, read = 4, func(b []byte) float64 { return float64(int32(le.Uint32(b))) }
	case "<i2":
		width, read = 2, func(b []byte) float64 { return float64(int16(le.Uint16(b))) }
	case "|b1", "|u1":
		width, read = 1, func(b []byte) float64 { return float64(b[0]) }
	}
	Assert(width > 0, "unsupported array type %s", kind)
	Assert(len(raw) == n*width, "array of %d bytes, expected %d × %s", len(raw), n, kind)
	x := make([]float64, n)
	for i := range x {
		x[i] = read(raw[i*width:])
	}
	return x
}

// EncodeNPY writes an array of float64, float32, int64 or bool.
func EncodeNPY(a Array) []byte {
	kind := a.Type
	if kind == "" {
		kind = "<f8"
	}
	size := 1
	shape := ""
	for _, n := range a.Shape {
		size *= n
		shape += fmt.Sprintf("%d, ", n)
	}
	Assert(size == len(a.Data), "shape %v for %d values", a.Shape, len(a.Data))
	if len(a.Shape) > 1 {
		shape = strings.TrimSuffix(shape, ", ")
	} else {
		shape = strings.TrimSuffix(shape, " ")
	}
	header := fmt.Sprintf("{'descr': '%s', 'fortran_order': False, 'shape': (%s), }", kind, shape)
	header += strings.Repeat(" ", 63-(10+len(header))%64) + "\n"
	var b bytes.Buffer
	b.WriteString("\x93NUMPY\x01\x00")
	Check(binary.Write(&b, binary.LittleEndian, uint16(len(header))))
	b.WriteString(header)
	for _, v := range a.Data {
		switch kind {
		case "<f8":
			b.Write(binary.LittleEndian.AppendUint64(b.AvailableBuffer(), math.Float64bits(v)))
		case "<f4":
			b.Write(binary.LittleEndian.AppendUint32(b.AvailableBuffer(), math.Float32bits(float32(v))))
		case "<i8":
			b.Write(binary.LittleEndian.AppendUint64(b.AvailableBuffer(), uint64(int64(v))))
		case "|b1":
			b.WriteByte(byte(Number(v != 0)))
		default:
			Assert(false, "cannot store array type %s", kind)
		}
	}
	return b.Bytes()
}

// LoadNPY reads an .npy file.
func LoadNPY(path string) Array { return ParseNPY(Must(os.ReadFile(path))) }

// SaveNPY writes an .npy file.
func SaveNPY(path string, a Array) { WriteFile(path, EncodeNPY(a)) }

// LoadNPZ reads all arrays of an .npz file.
func LoadNPZ(path string) map[string]Array {
	z := Must(zip.OpenReader(path))
	defer func() { _ = z.Close() }()
	out := map[string]Array{}
	for _, f := range z.File {
		r := Must(f.Open())
		out[strings.TrimSuffix(f.Name, ".npy")] = ParseNPY(Must(io.ReadAll(r)))
		Check(r.Close())
	}
	return out
}

// SaveNPZ writes named arrays in the given order.
func SaveNPZ(path string, names []string, arrays ...Array) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for i, name := range names {
		w := Must(z.CreateHeader(&zip.FileHeader{Name: name + ".npy", Method: zip.Store}))
		Must(w.Write(EncodeNPY(arrays[i])))
	}
	Check(z.Close())
	WriteFile(path, b.Bytes())
}

// Float32s decodes raw little-endian float32 samples.
func Float32s(raw []byte) []float64 {
	Assert(len(raw)%4 == 0, "%d bytes of float32 data", len(raw))
	return numbers(raw, "<f4", len(raw)/4)
}

// ReadF32 reads a raw float32 file.
func ReadF32(path string) []float64 { return Float32s(Must(os.ReadFile(path))) }

// EncodeF32 encodes raw little-endian float32 samples.
func EncodeF32(x []float64) []byte {
	b := make([]byte, 0, 4*len(x))
	for _, v := range x {
		b = binary.LittleEndian.AppendUint32(b, math.Float32bits(float32(v)))
	}
	return b
}

// EncodeWAV writes PCM16 samples, interleaved for several channels.
func EncodeWAV(pcm []int16, rate, channels int) []byte {
	b := []byte("RIFF")
	le := binary.LittleEndian
	b = le.AppendUint32(b, uint32(36+2*len(pcm)))
	b = append(b, "WAVEfmt "...)
	b = le.AppendUint32(b, 16)
	b = le.AppendUint16(b, 1)
	b = le.AppendUint16(b, uint16(channels))
	b = le.AppendUint32(b, uint32(rate))
	b = le.AppendUint32(b, uint32(2*channels*rate))
	b = le.AppendUint16(b, uint16(2*channels))
	b = le.AppendUint16(b, 16)
	b = append(b, "data"...)
	b = le.AppendUint32(b, uint32(2*len(pcm)))
	for _, v := range pcm {
		b = le.AppendUint16(b, uint16(v))
	}
	return b
}

// PCM16 rounds samples in units of one quantization step.
func PCM16(x []float64) []int16 {
	return Map(x, func(v float64) int16 { return int16(math.RoundToEven(v)) })
}

// DecodeWAV returns the raw integer steps of PCM16 data and its format.
func DecodeWAV(b []byte) (pcm []float64, rate, channels int) {
	Assert(len(b) >= 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WAVE", "no WAV data")
	le := binary.LittleEndian
	for p := 12; p+8 <= len(b); {
		id, n := string(b[p:p+4]), int(le.Uint32(b[p+4:]))
		body := b[p+8 : min(len(b), p+8+n)]
		switch id {
		case "fmt ":
			Assert(le.Uint16(body) == 1 && le.Uint16(body[14:]) == 16, "expected PCM16")
			channels, rate = int(le.Uint16(body[2:])), int(le.Uint32(body[4:]))
		case "data":
			return numbers(body[:len(body)/2*2], "<i2", len(body)/2), rate, channels
		}
		p += 8 + n + n&1
	}
	panic(Failure{fmt.Errorf("WAV without data")})
}

// ReadPCM returns the integer steps of a mono PCM16 file at 48 kHz.
func ReadPCM(path string) []float64 {
	x, rate, channels := DecodeWAV(Must(os.ReadFile(path)))
	Assert(rate == SampleRate && channels == 1, "%s: expected mono at 48 kHz", path)
	return x
}

// ReadCSV returns one object of text cells per row.
func ReadCSV(path string) []*Object {
	records := Must(csv.NewReader(bytes.NewReader(Must(os.ReadFile(path)))).ReadAll())
	rows := make([]*Object, 0, len(records))
	for _, r := range records[1:] {
		o := NewObject()
		for i, v := range r {
			o.Set(records[0][i], v)
		}
		rows = append(rows, o)
	}
	return rows
}

// WriteCSV writes rows of equal keys with CRLF line ends.
func WriteCSV(path string, rows []*Object) {
	Assert(len(rows) > 0, "no rows for %s", path)
	table := Map(rows, func(o *Object) []any {
		Assert(o.Len() == rows[0].Len(), "%s: rows differ in their columns", path)
		return Map(rows[0].keys, o.Get)
	})
	writeTable(path, rows[0].keys, table, true)
}

// WriteTable writes a header and cells with LF line ends.
func WriteTable(path string, header []string, rows [][]any) { writeTable(path, header, rows, false) }

func writeTable(path string, header []string, rows [][]any, crlf bool) {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	w.UseCRLF = crlf
	Check(w.Write(header))
	for _, r := range rows {
		Check(w.Write(Map(r, Text)))
	}
	w.Flush()
	Check(w.Error())
	WriteFile(path, b.Bytes())
}

// Output runs a program and returns its standard output.
func Output(stdin []byte, name string, args ...string) []byte {
	cmd := exec.Command(name, args...)
	cmd.Stdin = bytes.NewReader(stdin)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	Assert(err == nil, "%s: %v", name, err)
	return out
}

// FFmpeg runs ffmpeg quietly and returns its standard output.
func FFmpeg(stdin []byte, args ...string) []byte {
	return Output(stdin, "ffmpeg", append([]string{"-v", "error"}, args...)...)
}

// Job is one request to the study renderer (globalfit/render.go.in).
type Job struct {
	Note, Rate, Samples int
	Model               string
	Key                 any
	Vel                 []int
	RMS                 bool
	// Exchange and Loss describe a second polarization of the strings, for
	// renderers that support it.
	Exchange, Loss float64
}

// Render plays jobs with the renderer binary. It returns one slice per job and
// velocity: the samples, or mean power and peak for RMS jobs.
func Render(exe string, jobs []Job) [][][]float64 {
	list := make([]any, len(jobs))
	for i, j := range jobs {
		list[i] = NewObject("Model", j.Model, "Note", j.Note, "Key", j.Key, "Rate", j.Rate,
			"Samples", j.Samples, "Vel", j.Vel, "RMS", j.RMS, "Exchange", j.Exchange, "Loss", j.Loss)
	}
	x := Float32s(Output(Encode(list, true), exe))
	Assert(Finite(x), "renderer returned non-finite samples")
	out := make([][][]float64, len(jobs))
	for i, j := range jobs {
		n := j.Samples
		if j.RMS {
			n = 2
		}
		for range j.Vel {
			Assert(len(x) >= n, "renderer returned too few samples")
			out[i] = append(out[i], x[:n:n])
			x = x[n:]
		}
	}
	Assert(len(x) == 0, "renderer returned %d extra samples", len(x))
	return out
}

// RawArray decodes n little-endian numbers of a NumPy type into a flat array.
func RawArray(raw []byte, kind string, n int) Array {
	return Array{Shape: []int{n}, Data: numbers(raw, kind, n), Type: kind}
}
