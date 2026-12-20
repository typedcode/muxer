package session

import (
	"math"

	"github.com/typedcode/muxer/internal/config"
)

// splitTargets computes each sibling's target size as a percentage of the
// parent split's total: panes with an explicit `size` get exactly that;
// panes without one evenly divide whatever percentage is left over.
func splitTargets(panes []config.PaneNode) []float64 {
	targets := make([]float64, len(panes))

	var explicitSum float64
	unsized := 0
	for i, p := range panes {
		if p.Size != nil {
			targets[i] = *p.Size
			explicitSum += *p.Size
		} else {
			unsized++
		}
	}

	if unsized > 0 {
		auto := max((100-explicitSum)/float64(unsized), 0)
		for i, p := range panes {
			if p.Size == nil {
				targets[i] = auto
			}
		}
	}

	return targets
}

// splitPercents returns the `-l` percentage of each split-window call that
// carves panes[1:] off the originating pane, in order. Each call splits the
// previously created pane, which at that point still covers `remaining`
// percent of the parent; the new pane takes everything except the share of
// the sibling that stays behind. Results are clamped to 1–99, as tmux
// rejects 0% and 100%.
func splitPercents(panes []config.PaneNode) []int {
	targets := splitTargets(panes)

	remaining := 0.0
	for _, t := range targets {
		remaining += t
	}

	pcts := make([]int, 0, len(panes)-1)
	for _, target := range targets[:len(targets)-1] {
		pct := 50
		if remaining > 0 {
			pct = int(math.Round(100 * (remaining - target) / remaining))
		}
		pcts = append(pcts, min(max(pct, 1), 99))
		remaining -= target
	}
	return pcts
}
