package struck

import (
	"encoding/csv"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const catalogHeader = "group,series,policy,key,audio,layer,json,reference"

func gapRows(path, header string) [][]string {
	input := kit.Must(os.Open(path))
	defer input.Close()
	rows := kit.Must(csv.NewReader(input).ReadAll())
	kit.Assert(len(rows) > 1 && slices.Equal(rows[0], strings.Split(header, ",")), "expected rows with header %s", header)
	return rows[1:]
}

// Each series is one instrument, velocity and test window. Keep repeated
// strikes together so a second take cannot leak into the prediction.
func gapCases(args []string) {
	kit.Assert(len(args) == 2, "gap-cases CATALOG.csv NEW.csv")
	type series struct{ group, name string }
	sets := map[series]map[int][][]string{}
	var order []series
	policies := map[series]string{}
	for _, r := range gapRows(args[0], catalogHeader) {
		id := series{r[0], r[1]}
		if sets[id] == nil {
			sets[id] = map[int][][]string{}
			order = append(order, id)
			policies[id] = r[2]
		}
		kit.Assert((r[2] == "neighbors" || r[2] == "bounds") && policies[id] == r[2], "invalid or inconsistent policy for %v", id)
		key := kit.Must(strconv.Atoi(r[3]))
		kit.Assert(key >= 0 && key <= 127, "invalid key %d", key)
		sets[id][key] = append(sets[id][key], r)
	}
	out := [][]string{strings.Split(caseHeader, ",")}
	for _, id := range order {
		set := sets[id]
		keys := slices.Sorted(maps.Keys(set))
		kit.Assert(len(keys) >= 3, "need three distinct keys for %v", id)
		for i := 1; i < len(keys)-1; i++ {
			lo, hi := keys[i-1], keys[i+1]
			if policies[id] == "bounds" {
				lo, hi = keys[0], keys[len(keys)-1]
			}
			for _, take := range set[keys[i]] {
				out = append(out, slices.Concat([]string{id.group}, set[lo][0][3:7], set[hi][0][3:7], []string{take[3], take[7]}))
			}
		}
	}
	writeGapCSV(args[1], out)
}
