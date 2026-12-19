package struck

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Test the shape of the upper-register residual across keys, not a
// new damping law. The original support term is proportional to
// frequency times modal support energy, even if its refit is zero.
type stageContrast struct {
	measured, inverse, grooved [2][]float64
	intrinsic, support         float64
}

func (c stageContrast) predictors() [3]float64 {
	return [3]float64{1, c.intrinsic, c.support}
}

func stageLossScales(keys []stageContrast) [3]float64 {
	var ratios [3][]float64
	for i, c := range keys {
		k := i + 28
		if k < 64 || rhodesPanelHold(k) {
			continue
		}
		residual := dampingContrast(c.measured) - dampingContrast(c.inverse)
		if math.IsNaN(residual) {
			continue
		}
		for j, x := range c.predictors() {
			if x > 0 {
				ratios[j] = append(ratios[j], residual/x)
			}
		}
	}
	var scales [3]float64
	for j, row := range ratios {
		kit.Assert(len(row) > 0, "no training keys for loss diagnostic")
		scales[j] = max(0., kit.Median(row))
	}
	return scales
}

func rhodesStageLoss(args []string) {
	kit.Args(args, 2, 2, "rhodes-stage-loss COMPARISON.csv NEW.csv")
	f := kit.Must(os.Open(args[0]))
	rows := kit.Must(csv.NewReader(f).ReadAll())
	kit.Check(f.Close())
	kit.Assert(len(rows) == 1+73*9*3 && len(rows[0]) == 13 && rows[0][7] == "predicted_db_s", "expected staged comparison")
	keys := make([]stageContrast, 73)
	for _, r := range rows[1:] {
		k, rank := kit.Must(strconv.Atoi(r[0])), kit.Must(strconv.Atoi(r[1]))
		if rank > 11 && rank < 31 {
			continue
		}
		i := 0
		if rank >= 31 {
			i = 1
		}
		c := &keys[k-28]
		num := func(j int) float64 { return kit.Must(strconv.ParseFloat(r[j], 64)) }
		switch r[3] {
		case "original":
			c.support = num(5)
			c.measured[i] = append(c.measured[i], num(6))
		case "inverse":
			c.intrinsic = num(4)
			c.inverse[i] = append(c.inverse[i], num(7))
		case "grooved":
			c.grooved[i] = append(c.grooved[i], num(7))
		}
	}
	scale := stageLossScales(keys)
	fmt.Println("constant, intrinsic, support", scale)
	data := [][]string{strings.Fields("key held measured inverse grooved residual constant_db_s intrinsic_db_s support_db_s")}
	for i, c := range keys {
		k := 28 + i
		if k < 64 {
			continue
		}
		row := []string{fmt.Sprint(k), fmt.Sprint(rhodesPanelHold(k))}
		obs, inv := dampingContrast(c.measured), dampingContrast(c.inverse)
		for _, x := range []float64{obs, inv, dampingContrast(c.grooved), obs - inv} {
			row = append(row, fmt.Sprintf("%.8f", x))
		}
		for j, x := range c.predictors() {
			row = append(row, fmt.Sprintf("%.8f", scale[j]*x))
		}
		data = append(data, row)
	}
	writeGapCSV(args[1], data)
}
