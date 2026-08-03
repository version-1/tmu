package layout

import (
	"strings"
	"testing"

	"github.com/kyoh86/tmu/internal/config"
)

func TestBuildPlanAllocatesNestedWeights(t *testing.T) {
	seven := 7
	three := 3
	root := config.LayoutNode{
		Type:      config.NodeTypeSplit,
		Direction: config.DirectionHorizontal,
		Children: []config.LayoutNode{
			{
				Type:      config.NodeTypeSplit,
				Direction: config.DirectionVertical,
				Weight:    &seven,
				Children: []config.LayoutNode{
					{Type: config.NodeTypePane, Name: "main", Weight: &seven},
					{Type: config.NodeTypePane, Name: "sub", Weight: &three},
				},
			},
			{Type: config.NodeTypePane, Name: "side", Weight: &three},
		},
	}
	plan, err := BuildPlan("coding", root, 101, 51)
	if err != nil {
		t.Fatalf("BuildPlan() error = %v", err)
	}
	if plan.Children[0].Width != 70 || plan.Children[1].Width != 30 {
		t.Fatalf("horizontal widths = %d,%d, want 70,30", plan.Children[0].Width, plan.Children[1].Width)
	}
	if plan.Children[0].Children[0].Height != 35 || plan.Children[0].Children[1].Height != 15 {
		t.Fatalf("vertical heights = %d,%d, want 35,15", plan.Children[0].Children[0].Height, plan.Children[0].Children[1].Height)
	}
}

func TestBuildPlanRejectsInsufficientNestedSize(t *testing.T) {
	root := config.LayoutNode{
		Type:      config.NodeTypeSplit,
		Direction: config.DirectionHorizontal,
		Children: []config.LayoutNode{
			{Type: config.NodeTypePane, Name: "one"},
			{Type: config.NodeTypePane, Name: "two"},
			{Type: config.NodeTypePane, Name: "three"},
		},
	}
	_, err := BuildPlan("small", root, 4, 20)
	if err == nil || !strings.Contains(err.Error(), "at least 5 cells") {
		t.Fatalf("BuildPlan() error = %v", err)
	}
}
