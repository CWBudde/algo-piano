package compact

import (
	"bytes"
	"fmt"
	"io"
	"math"
)

// CPB2 separates the time deltas and two bit planes from the strike
// metadata to improve gzip compression. Each signed component is biased
// by 511. The first component occupies the least significant two bits.
type packedControls struct {
	deltas    *bytes.Reader
	low, high []byte
	pos       int
}

func (r *bankReader) readPacked() error {
	var lengths [2]uint32
	r.read(&lengths)
	if r.err != nil {
		return r.err
	}
	d, n := int(lengths[0]), int(lengths[1])
	if d <= 0 || d > 16<<20 || n <= 0 || n > 16<<20 || n%2 != 0 {
		return fmt.Errorf("invalid CPB2 lengths")
	}
	data, err := io.ReadAll(io.LimitReader(r.Reader, int64(d+n+(n+3)/4)))
	if err != nil {
		return err
	}
	if len(data) != d+n+(n+3)/4 {
		return io.ErrUnexpectedEOF
	}
	r.packed = &packedControls{deltas: bytes.NewReader(data[:d]), low: data[d : d+n], high: data[d+n:]}
	return nil
}

func (p *packedControls) decode(dst [][2]float32, scale float32) error {
	if !(scale > 0 && scale <= math.MaxFloat32/511) || 2*len(dst) > len(p.low)-p.pos {
		return fmt.Errorf("invalid CPB2 trajectory")
	}
	for i := range dst {
		for j := range dst[i] {
			k := p.pos
			code := int(p.low[k]) | int((p.high[k/4]>>(2*(k%4)))&3)<<8
			if code == 1023 {
				return fmt.Errorf("reserved CPB2 value")
			}
			dst[i][j] = scale * float32(code-511)
			p.pos++
		}
	}
	return nil
}
