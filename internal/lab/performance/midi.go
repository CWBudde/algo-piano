package performance

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"sort"
)

const (
	maxMIDIBytes    = 16 << 20
	maxMIDIMessages = 200000
	maxMIDIDuration = 300
	midiTail        = 2 * sr
)

// MIDI plays a format 0 or 1 PPQ file as one instrument. Channels share
// one keyboard and one sustain pedal. Controller 64 uses the MIDI threshold.
func (inst *Instrument) MIDI(r io.Reader) ([]float32, error) {
	seq, length, err := readMIDI(r)
	if err != nil {
		return nil, fmt.Errorf("MIDI: %w", err)
	}
	return inst.play(seq, length)
}

type message struct {
	tick          int64
	tempo         int // microseconds per quarter note, or zero for a keyboard event
	key, velocity int
}

func readMIDI(r io.Reader) (*sequence, int, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxMIDIBytes+1))
	if err != nil {
		return nil, 0, err
	}
	if len(data) > maxMIDIBytes {
		return nil, 0, fmt.Errorf("file exceeds 16 MiB")
	}
	buf := bytes.NewBuffer(data)
	h, err := chunk(buf, "MThd")
	if err != nil || len(h) < 6 {
		return nil, 0, fmt.Errorf("invalid file header")
	}
	format := binary.BigEndian.Uint16(h)
	tracks := binary.BigEndian.Uint16(h[2:])
	division := binary.BigEndian.Uint16(h[4:])
	if format > 1 || tracks == 0 || format == 0 && tracks != 1 {
		return nil, 0, fmt.Errorf("expected format 0 or 1 with matching track count")
	}
	if division == 0 || division >= 0x8000 {
		return nil, 0, fmt.Errorf("expected positive PPQ timing; SMPTE unsupported")
	}
	var messages []message
	var end int64
	for i := range tracks {
		raw, err := chunk(buf, "MTrk")
		if err != nil {
			return nil, 0, err
		}
		last, err := parseTrack(bytes.NewBuffer(raw), &messages)
		if err != nil {
			return nil, 0, fmt.Errorf("track %d: %w", i+1, err)
		}
		end = max(end, last)
	}
	if buf.Len() != 0 {
		return nil, 0, fmt.Errorf("unexpected bytes after final track")
	}
	sort.SliceStable(messages, func(i, j int) bool { return messages[i].tick < messages[j].tick })
	// Accumulate fractional frames across tempo changes, rounding only at events.
	tempo := 500000
	var tick int64
	var position float64
	var events []event
	pedal := false
	advance := func(to int64) int {
		position += float64(to-tick) * float64(tempo) * sr / (1e6 * float64(division))
		tick = to
		return int(math.Round(min(position, maxMIDIDuration*sr+1)))
	}
	for _, m := range messages {
		frame := advance(m.tick)
		if m.tempo > 0 {
			tempo = m.tempo
			continue
		}
		if m.key == -1 {
			pedal = m.velocity > 0
		}
		events = append(events, event{frame, m.key, m.velocity})
	}
	length := advance(end)
	if length > maxMIDIDuration*sr {
		return nil, 0, fmt.Errorf("duration exceeds %d seconds", maxMIDIDuration)
	}
	if pedal {
		events = append(events, event{length, -1, 0})
	}
	length += midiTail
	seq, err := sequenceFor(events, length)
	return seq, length, err
}

func chunk(b *bytes.Buffer, tag string) ([]byte, error) {
	header := b.Next(8)
	if len(header) != 8 || string(header[:4]) != tag {
		return nil, fmt.Errorf("expected %s chunk", tag)
	}
	n := binary.BigEndian.Uint32(header[4:])
	if n > uint32(b.Len()) {
		return nil, io.ErrUnexpectedEOF
	}
	return b.Next(int(n)), nil
}

// MIDI variable-length quantities contain at most four seven-bit groups.
func vlq(b *bytes.Buffer) (int, error) {
	n := 0
	for range 4 {
		c, err := b.ReadByte()
		if err != nil {
			return 0, io.ErrUnexpectedEOF
		}
		n = n<<7 | int(c&127)
		if c < 128 {
			return n, nil
		}
	}
	return 0, fmt.Errorf("invalid variable-length quantity")
}

func parseTrack(b *bytes.Buffer, messages *[]message) (int64, error) {
	var tick int64
	var status byte
	for b.Len() > 0 {
		delta, err := vlq(b)
		if err != nil {
			return 0, err
		}
		tick += int64(delta)
		if len(*messages) >= maxMIDIMessages {
			return 0, fmt.Errorf("too many events")
		}
		if b.Len() == 0 {
			return 0, io.ErrUnexpectedEOF
		}
		if first := b.Bytes()[0]; first >= 128 {
			status = first
			b.Next(1)
		}
		if status == 0 {
			return 0, fmt.Errorf("missing running status")
		}
		if status >= 0xf0 {
			var kind byte
			switch status {
			case 0xff:
				kind, err = b.ReadByte()
				if err != nil {
					return 0, io.ErrUnexpectedEOF
				}
			case 0xf0, 0xf7: // Skip length-prefixed SysEx data.
			default:
				return 0, fmt.Errorf("unsupported status %#x", status)
			}
			status = 0
			size, err := vlq(b)
			if err != nil {
				return 0, err
			}
			raw := b.Next(size)
			if len(raw) != size {
				return 0, io.ErrUnexpectedEOF
			}
			switch kind {
			case 0x2f:
				if size != 0 || b.Len() != 0 {
					return 0, fmt.Errorf("invalid end of track")
				}
				return tick, nil
			case 0x51:
				if size != 3 {
					return 0, fmt.Errorf("invalid tempo")
				}
				tempo := int(raw[0])<<16 | int(raw[1])<<8 | int(raw[2])
				if tempo == 0 {
					return 0, fmt.Errorf("zero tempo")
				}
				*messages = append(*messages, message{tick: tick, tempo: tempo})
			}
			continue
		}
		op := status >> 4
		size := 2
		if op == 12 || op == 13 {
			size = 1
		}
		data := b.Next(size)
		if len(data) != size {
			return 0, io.ErrUnexpectedEOF
		}
		for _, x := range data {
			if x >= 128 {
				return 0, fmt.Errorf("expected seven-bit data")
			}
		}
		if size == 1 {
			continue
		}
		m := message{tick: tick, key: int(data[0]), velocity: int(data[1])}
		switch op {
		case 8:
			m.velocity = 0
		case 9: // Note-on with velocity zero is already a note-off.
		case 11:
			if m.key != 64 {
				continue
			}
			m.key = -1
			if m.velocity < 64 {
				m.velocity = 0
			}
		default:
			continue
		}
		*messages = append(*messages, m)
	}
	return 0, fmt.Errorf("missing end of track")
}
