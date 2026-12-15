// Package convolution provides streaming mono and stereo partitioned convolution.
package convolution

import (
	"bytes"
	"fmt"
	"io"
	"os"

	dspresample "github.com/cwbudde/algo-dsp/dsp/resample"
	"github.com/cwbudde/wav"
)

// SoundboardConvolver implements partitioned convolution for the soundboard/body.
type SoundboardConvolver struct {
	sampleRate int
	partSize   int
	irLen      int

	stream blockStream
	left   *olaLane
	right  *olaLane
}

// NewSoundboardConvolver creates a new soundboard convolver.
func NewSoundboardConvolver(sampleRate int) *SoundboardConvolver {
	c := &SoundboardConvolver{
		sampleRate: sampleRate,
		partSize:   128,
	}
	c.SetIR([]float32{1.0}, []float32{1.0})
	return c
}

// Process convolves mono input with IR and returns stereo output.
//
// The input length is arbitrary and need not be a multiple of the partition
// size: successive calls form one continuous stream, and the output for a given
// sample does not depend on how the caller chunked it. See convolver_stream.go
// for the early partitions and convolver_late.go for the delayed tail.
func (c *SoundboardConvolver) Process(input []float32) []float32 {
	output := make([]float32, len(input)*2)
	c.ProcessInto(input, output)
	return output
}

// ProcessInto renders into the caller's interleaved stereo buffer. Input and output may overlap.
func (c *SoundboardConvolver) ProcessInto(input, output []float32) {
	if len(output) != len(input)*2 {
		panic("convolution: incorrect output length")
	}
	if len(input) == 0 {
		return
	}

	c.stream.run(input, c.left, c.right)

	for i := range input {
		output[i*2] = c.left.out[i]
		output[i*2+1] = c.right.out[i]
	}
}

// SetIR configures left/right impulse responses.
func (c *SoundboardConvolver) SetIR(leftIR []float32, rightIR []float32) {
	if len(leftIR) == 0 {
		leftIR = []float32{1.0}
	}
	if len(rightIR) == 0 {
		rightIR = []float32{1.0}
	}

	left, errL := newOLALane(leftIR, c.partSize)
	right, errR := newOLALane(rightIR, c.partSize)
	if errL != nil || errR != nil {
		return
	}
	c.left = left
	c.right = right
	c.irLen = len(leftIR)
	if len(rightIR) > c.irLen {
		c.irLen = len(rightIR)
	}
	if c.irLen < 1 {
		c.irLen = 1
	}

	c.stream.configure(c.partSize, c.left, c.right)

	c.Reset()
}

// SetIRFromWAV loads a mono/stereo IR from a WAV file.
func (c *SoundboardConvolver) SetIRFromWAV(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	return c.SetIRFromReader(f, path)
}

// SetIRFromBytes loads a mono/stereo IR from in-memory WAV bytes.
func (c *SoundboardConvolver) SetIRFromBytes(data []byte) error {
	return c.SetIRFromReader(bytes.NewReader(data), "<bytes>")
}

// SetIRFromReader loads a mono/stereo IR from a WAV stream.
// name is only used to describe the source in error messages.
func (c *SoundboardConvolver) SetIRFromReader(r io.ReadSeeker, name string) error {
	dec := wav.NewDecoder(r)
	if !dec.IsValidFile() {
		return fmt.Errorf("invalid wav file: %s", name)
	}
	buf, err := dec.FullPCMBuffer()
	if err != nil {
		return err
	}
	if buf == nil || buf.Format == nil || buf.Format.NumChannels < 1 {
		return fmt.Errorf("invalid wav buffer: %s", name)
	}

	numCh := buf.Format.NumChannels
	srcRate := buf.Format.SampleRate
	if srcRate <= 0 {
		return fmt.Errorf("invalid wav sample-rate: %d", srcRate)
	}
	frames := len(buf.Data) / numCh
	if frames == 0 {
		return fmt.Errorf("empty wav data: %s", name)
	}

	left := make([]float32, frames)
	right := make([]float32, frames)
	if numCh == 1 {
		for i := range frames {
			v := buf.Data[i]
			left[i] = v
			right[i] = v
		}
	} else {
		for i := range frames {
			left[i] = buf.Data[i*numCh]
			right[i] = buf.Data[i*numCh+1]
		}
	}

	left, err = c.resampleIfNeeded(left, srcRate)
	if err != nil {
		return err
	}
	right, err = c.resampleIfNeeded(right, srcRate)
	if err != nil {
		return err
	}
	c.SetIR(left, right)
	return nil
}

// Reset clears convolver history and overlap buffers.
func (c *SoundboardConvolver) Reset() {
	if c.left != nil {
		c.left.reset()
	}
	if c.right != nil {
		c.right.reset()
	}
	c.stream.reset()
}

// BodyConvolver implements mono-to-mono partitioned convolution for body coloration.
type BodyConvolver struct {
	sampleRate int
	partSize   int

	stream blockStream
	lane   *olaLane
}

// NewBodyConvolver creates a new mono body convolver with a passthrough IR.
func NewBodyConvolver(sampleRate int) *BodyConvolver {
	c := &BodyConvolver{
		sampleRate: sampleRate,
		partSize:   128,
	}
	c.SetIR([]float32{1.0})
	return c
}

// Process convolves mono input with the body IR and returns mono output.
//
// As with SoundboardConvolver.Process the input length is arbitrary and the
// stream is continuous across calls.
func (c *BodyConvolver) Process(input []float32) []float32 {
	output := make([]float32, len(input))
	c.ProcessInto(input, output)
	return output
}

// ProcessInto renders into the caller's mono buffer. Input and output may overlap.
func (c *BodyConvolver) ProcessInto(input, output []float32) {
	if len(output) != len(input) {
		panic("convolution: incorrect output length")
	}
	if len(input) == 0 {
		return
	}

	c.stream.run(input, c.lane)
	copy(output, c.lane.out)
}

// SetIR sets the mono body impulse response.
func (c *BodyConvolver) SetIR(ir []float32) {
	if len(ir) == 0 {
		ir = []float32{1.0}
	}
	lane, err := newOLALane(ir, c.partSize)
	if err != nil {
		return
	}
	c.lane = lane
	c.stream.configure(c.partSize, c.lane)
	c.Reset()
}

// SetIRFromWAV loads a mono IR from a WAV file, resampling if needed.
func (c *BodyConvolver) SetIRFromWAV(path string, targetRate int) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	return c.SetIRFromReader(f, path, targetRate)
}

// SetIRFromBytes loads a mono IR from in-memory WAV bytes, resampling if needed.
func (c *BodyConvolver) SetIRFromBytes(data []byte, targetRate int) error {
	return c.SetIRFromReader(bytes.NewReader(data), "<bytes>", targetRate)
}

// SetIRFromReader loads a mono IR from a WAV stream, resampling if needed.
// name is only used to describe the source in error messages.
func (c *BodyConvolver) SetIRFromReader(r io.ReadSeeker, name string, targetRate int) error {
	dec := wav.NewDecoder(r)
	if !dec.IsValidFile() {
		return fmt.Errorf("invalid wav file: %s", name)
	}
	buf, err := dec.FullPCMBuffer()
	if err != nil {
		return err
	}
	if buf == nil || buf.Format == nil || buf.Format.NumChannels < 1 {
		return fmt.Errorf("invalid wav buffer: %s", name)
	}

	srcRate := buf.Format.SampleRate
	numCh := buf.Format.NumChannels
	frames := len(buf.Data) / numCh
	if frames == 0 {
		return fmt.Errorf("empty wav data: %s", name)
	}

	// Mix to mono.
	mono := make([]float32, frames)
	for i := range frames {
		var sum float32
		for ch := 0; ch < numCh; ch++ {
			sum += buf.Data[i*numCh+ch]
		}
		mono[i] = sum / float32(numCh)
	}

	if srcRate != targetRate {
		r, err := dspresample.NewForRates(
			float64(srcRate),
			float64(targetRate),
			dspresample.WithQuality(dspresample.QualityBest),
		)
		if err != nil {
			return err
		}
		in64 := make([]float64, len(mono))
		for i, v := range mono {
			in64[i] = float64(v)
		}
		out64 := r.Process(in64)
		mono = make([]float32, len(out64))
		for i, v := range out64 {
			mono[i] = float32(v)
		}
	}

	c.SetIR(mono)
	return nil
}

// Reset clears convolver history.
func (c *BodyConvolver) Reset() {
	if c.lane != nil {
		c.lane.reset()
	}
	c.stream.reset()
}

func (c *SoundboardConvolver) resampleIfNeeded(in []float32, inRate int) ([]float32, error) {
	if inRate == c.sampleRate {
		return in, nil
	}
	r, err := dspresample.NewForRates(
		float64(inRate),
		float64(c.sampleRate),
		dspresample.WithQuality(dspresample.QualityBest),
	)
	if err != nil {
		return nil, err
	}

	in64 := make([]float64, len(in))
	for i, v := range in {
		in64[i] = float64(v)
	}
	out64 := r.Process(in64)
	out := make([]float32, len(out64))
	for i, v := range out64 {
		out[i] = float32(v)
	}
	return out, nil
}
