package main

import (
	"context"
	"fmt"
	"time"

	cmaes "github.com/CWBudde/go-cma-es"
)

func (m searchMode) isCMA() bool {
	return m == searchCMA || m == searchSepCMA || m == searchBlockCMA
}

// Each worker owns a distribution and evaluates it serially because its
// renderer scratch space is private. Restart on convergence at the incumbent.
// The shared objective reserves the exact remaining budget (including partial
// generations) and rejects work after the deadline.
func runCMA(opts searchOptions, seed int64, deadline time.Time, remaining func() int, mean func() []float64, objective func([]float64) float64) error {
	mode := opts.effectiveMode()
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	for ctx.Err() == nil && remaining() > 0 {
		x := mean()
		n := len(x)
		var c *cmaes.Config
		switch mode {
		case searchCMA:
			c = cmaes.NewDefaultConfig(n)
		case searchSepCMA:
			c = cmaes.NewSeparableConfig(n)
		case searchBlockCMA:
			c = cmaes.NewBlockDiagonalConfig(n, min(4, n))
		default:
			return fmt.Errorf("unknown CMA mode %q", mode)
		}
		c.LowerBound, c.UpperBound = 0, 1
		c.InitialMean = x
		// Local search around a fitted preset in normalized coordinates.
		c.InitialSigma = opts.sigma
		if c.InitialSigma == 0 {
			c.InitialSigma = .01
		}
		c.BoundaryMethod = cmaes.BoundaryReflect
		c.Seed = &seed
		c.MaxIterations = min(c.MaxIterations, 1+max(0, remaining()-1)/c.Lambda)
		c.ObjectiveFunc = func(x []float64) float64 {
			score := objective(x)
			if remaining() == 0 {
				cancel()
			}
			return score
		}
		// The incumbent is updated by objective even in a partial generation.
		if _, err := cmaes.OptimizeContext(ctx, c); err != nil && err != ctx.Err() {
			return err
		}
		seed += 7919
	}
	return nil
}
