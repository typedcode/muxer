package session

import (
	"slices"
	"testing"

	"github.com/typedcode/muxer/internal/config"
)

func TestSplitPercents(t *testing.T) {
	tests := []struct {
		name  string
		sizes []*float64
		want  []int
	}{
		{"two even", []*float64{nil, nil}, []int{50}},
		{"three even", []*float64{nil, nil, nil}, []int{67, 50}},
		{"first sized", []*float64{size(60), nil, nil}, []int{40, 50}},
		{"last sized", []*float64{nil, nil, size(10)}, []int{55, 18}},
		{"all sized", []*float64{size(25), size(75)}, []int{75}},
		{"clamped to 1", []*float64{size(100), nil}, []int{1}},
		{"clamped to 99", []*float64{size(0), nil}, []int{99}},
		{"nothing left", []*float64{size(0), size(0)}, []int{50}},
		{"single pane", []*float64{nil}, []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			panes := make([]config.PaneNode, len(tt.sizes))
			for i, s := range tt.sizes {
				panes[i].Size = s
			}
			if got := splitPercents(panes); !slices.Equal(got, tt.want) {
				t.Errorf("splitPercents() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSplitTargets(t *testing.T) {
	panes := []config.PaneNode{{Size: size(70)}, {}, {Size: size(50)}}
	// Explicit sizes already exceed 100%, so the unsized pane gets nothing.
	want := []float64{70, 0, 50}
	if got := splitTargets(panes); !slices.Equal(got, want) {
		t.Errorf("splitTargets() = %v, want %v", got, want)
	}
}
