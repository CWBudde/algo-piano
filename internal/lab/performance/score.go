package performance

import (
	"bufio"
	"fmt"
	"io"
)

type event struct{ frame, key, velocity int }
type sequence struct {
	// Keep note-offs and pedal commands for native engines. Offline strikes
	// instead use the effective release time of each individual note.
	events []event
	notes  []note
}

type note struct{ start, key, velocity, end int }

func score(r io.Reader) (*sequence, error) {
	in := bufio.NewReader(r)
	var events []event
	for {
		var t, k, v int
		count, err := fmt.Fscan(in, &t, &k, &v)
		if err == io.EOF && count == 0 {
			break
		}
		if err != nil {
			return nil, err
		}
		events = append(events, event{t, k, v})
	}
	return sequenceFor(events, frames)
}

// sequenceFor validates a single keyboard and resolves sustain for measured voices.
func sequenceFor(events []event, length int) (*sequence, error) {
	var notes []note

	held := map[int]int{}
	var sustained []int
	pedal := false
	last := 0
	for _, e := range events {
		t, k, v := e.frame, e.key, e.velocity
		if t < last || t >= length || k != -1 && (k < 21 || k > 108) || v < 0 || v > 127 {
			return nil, fmt.Errorf("invalid score at %d", t)
		}
		last = t

		if k == -1 {
			pedal = v > 0
			if !pedal {
				for _, i := range sustained {
					notes[i].end = t
				}
				sustained = nil
			}
			continue
		}
		i, down := held[k]
		if down == (v > 0) {
			return nil, fmt.Errorf("unbalanced event for key %d at %d", k, t)
		}
		if v > 0 {
			held[k] = len(notes)
			notes = append(notes, note{t, k, v, 0})
		} else {
			delete(held, k)
			if pedal {
				sustained = append(sustained, i)
			} else {
				notes[i].end = t
			}
		}
	}
	if len(notes) == 0 || len(held)+len(sustained) > 0 {
		return nil, fmt.Errorf("empty or incomplete score")
	}
	return &sequence{events, notes}, nil
}
