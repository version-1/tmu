package layout

import (
	"fmt"
	"sort"

	"github.com/kyoh86/tmu/internal/config"
)

type Plan struct {
	Type      config.NodeType
	Name      string
	Direction config.Direction
	Width     int
	Height    int
	Children  []Plan
}

func BuildPlan(layoutName string, root config.LayoutNode, width, height int) (Plan, error) {
	configuration := config.Config{
		Version:    config.CurrentVersion,
		Layouts:    map[string]config.LayoutNode{layoutName: root},
		StackCount: config.DefaultStackCount,
	}
	if err := config.Validate(configuration); err != nil {
		return Plan{}, err
	}
	if width < 1 || height < 1 {
		return Plan{}, fmt.Errorf("layout %q needs a positive window size (current: %dx%d)", layoutName, width, height)
	}
	return buildNodePlan(root, width, height)
}

func buildNodePlan(node config.LayoutNode, width, height int) (Plan, error) {
	plan := Plan{
		Type:      node.Type,
		Name:      node.Name,
		Direction: node.Direction,
		Width:     width,
		Height:    height,
	}
	if node.Type == config.NodeTypePane {
		return plan, nil
	}

	axisSize := width
	if node.Direction == config.DirectionVertical {
		axisSize = height
	}
	contentSize := axisSize - len(node.Children) + 1
	if contentSize < len(node.Children) {
		return Plan{}, fmt.Errorf(
			"%s split needs at least %d cells on its %s axis (current: %d)",
			node.Direction,
			len(node.Children)*2-1,
			node.Direction,
			axisSize,
		)
	}
	sizes := allocateByWeight(contentSize, node.Children)
	plan.Children = make([]Plan, len(node.Children))
	for index, child := range node.Children {
		childWidth := width
		childHeight := height
		if node.Direction == config.DirectionHorizontal {
			childWidth = sizes[index]
		} else {
			childHeight = sizes[index]
		}
		childPlan, err := buildNodePlan(child, childWidth, childHeight)
		if err != nil {
			return Plan{}, err
		}
		plan.Children[index] = childPlan
	}
	return plan, nil
}

type weightedRemainder struct {
	index     int
	remainder int
}

func allocateByWeight(total int, children []config.LayoutNode) []int {
	sizes := make([]int, len(children))
	remainders := make([]weightedRemainder, len(children))
	weightSum := 0
	for _, child := range children {
		weightSum += child.EffectiveWeight()
	}

	remaining := total - len(children)
	allocated := 0
	for index, child := range children {
		weighted := remaining * child.EffectiveWeight()
		extra := weighted / weightSum
		sizes[index] = 1 + extra
		allocated += extra
		remainders[index] = weightedRemainder{index: index, remainder: weighted % weightSum}
	}
	sort.SliceStable(remainders, func(left, right int) bool {
		return remainders[left].remainder > remainders[right].remainder
	})
	for index := 0; index < remaining-allocated; index++ {
		sizes[remainders[index].index]++
	}
	return sizes
}
