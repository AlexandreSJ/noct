package app

import (
	"slices"

	"github.com/AlexandreSJ/noct/internal/flow"
)

// The chart's selection moves along the flow, not across the screen. Up and down follow the list
// a block is in: down goes into a step's first list (an if's yes, a switch's first case, a
// repeat's steps) and, past the list's end, to the step after the one holding it. Left and right
// go to the list beside, from an if's yes to its no and along a switch's cases, at the nearest
// row, and past the last list round to the first; a step of the flow's own line has none beside
// it, so they stay.

// chartNav walks a flow's lists by the chart's blocks.
type chartNav struct{ f flow.Flow }

func slotOf(path string) (chartSlot, int) {
	parent, branch, index := flow.SplitPath(path)
	return chartSlot{parent: parent, branch: branch}, index
}

func slotPath(slot chartSlot, index int) string { return flow.Path(slot.parent, slot.branch, index) }

func (n chartNav) steps(slot chartSlot) []flow.Step {
	if slot.parent == "" {
		return n.f.Steps
	}
	step, _ := n.f.Step(slot.parent)
	for _, b := range step.Branches() {
		if b.Name == slot.branch {
			return b.Steps
		}
	}
	return nil
}

// lists are the lists inside the step at path, in the order the chart draws them.
func (n chartNav) lists(path string) []chartSlot {
	step, _ := n.f.Step(path)
	var slots []chartSlot
	for _, b := range step.Branches() {
		slots = append(slots, chartSlot{parent: path, branch: b.Name})
	}
	return slots
}

// below is the key of the block after b, going down.
func (n chartNav) below(b chartBlock) string {
	switch {
	case b.params:
		return headKey(chartSlot{})
	case b.end:
		return endKey
	case b.isInsertion():
		if len(n.steps(b.slot)) > 0 {
			return stepKey(slotPath(b.slot, 0))
		}
		return n.after(b.slot)
	}
	if lists := n.lists(b.path); len(lists) > 0 {
		return headKey(lists[0])
	}
	return n.next(b.path)
}

func (n chartNav) next(path string) string {
	slot, index := slotOf(path)
	if index+1 < len(n.steps(slot)) {
		return stepKey(slotPath(slot, index+1))
	}
	return n.after(slot)
}

// after is what runs once the list at slot ends: the step after the one holding it, or the end.
func (n chartNav) after(slot chartSlot) string {
	if slot.parent == "" {
		return endKey
	}
	return n.next(slot.parent)
}

// above is the key of the block before b, going up: the way down, backwards.
func (n chartNav) above(b chartBlock) string {
	switch {
	case b.params:
		return paramsKey
	case b.end:
		return n.lastIn(chartSlot{})
	case b.isInsertion() && b.slot.parent == "":
		return paramsKey
	case b.isInsertion():
		return stepKey(b.slot.parent)
	}
	slot, index := slotOf(b.path)
	if index == 0 {
		return headKey(slot)
	}
	return n.last(slotPath(slot, index-1))
}

// last is the lowest block of the step at path the way down reaches: inside its first list.
func (n chartNav) last(path string) string {
	if lists := n.lists(path); len(lists) > 0 {
		return n.lastIn(lists[0])
	}
	return stepKey(path)
}

func (n chartNav) lastIn(slot chartSlot) string {
	if steps := n.steps(slot); len(steps) > 0 {
		return n.last(slotPath(slot, len(steps)-1))
	}
	return headKey(slot)
}

// beside is the list next to the one b is in, to the left (step -1) or right (step 1), in the
// nearest step holding it with more than one list; past the first or last it goes round.
func (n chartNav) beside(b chartBlock, step int) (chartSlot, bool) {
	var slot chartSlot
	switch {
	case b.params || b.end:
		return chartSlot{}, false
	case b.isInsertion():
		slot = b.slot
	default:
		slot, _ = slotOf(b.path)
	}
	for slot.parent != "" {
		if lists := n.lists(slot.parent); len(lists) > 1 {
			i := slices.Index(lists, slot)
			return lists[(i+step+len(lists))%len(lists)], true
		}
		slot, _ = slotOf(slot.parent)
	}
	return chartSlot{}, false
}

// nav walks the flow shown; false when the panel shows none.
func (p *inspectPanel) nav() (chartNav, chartBlock, bool) {
	f, _, ok := p.current()
	block, selected := p.selectedBlock()
	return chartNav{f}, block, ok && selected
}

func (p *inspectPanel) selectKey(key string) {
	if block, ok := p.chart.block(key); ok {
		p.selected = key
		p.keepInView(block.rect)
	}
}

// moveSelection goes down (step 1) or up (step -1) the list the selection is in.
func (p *inspectPanel) moveSelection(step int) {
	p.anchor = ""
	nav, block, ok := p.nav()
	if !ok {
		return
	}
	if step > 0 {
		p.selectKey(nav.below(block))
	} else {
		p.selectKey(nav.above(block))
	}
}

// moveAcross goes to the list on the left (step -1) or right (step 1), at the block nearest the
// selection's row.
func (p *inspectPanel) moveAcross(step int) {
	p.anchor = ""
	nav, block, ok := p.nav()
	if !ok {
		return
	}
	if slot, ok := nav.beside(block, step); ok {
		p.selectKey(p.nearestIn(nav, slot, block))
	}
}

// nearestIn is the key of the block of the list at slot, its head or one of its steps, whose row
// is nearest from's.
func (p *inspectPanel) nearestIn(nav chartNav, slot chartSlot, from chartBlock) string {
	row := (from.rect.Min.Y + from.rect.Max.Y) / 2
	best, distance := headKey(slot), -1
	keys := []string{headKey(slot)}
	for i := range nav.steps(slot) {
		keys = append(keys, stepKey(slotPath(slot, i)))
	}
	for _, key := range keys {
		block, ok := p.chart.block(key)
		if !ok {
			continue
		}
		if d := abs((block.rect.Min.Y+block.rect.Max.Y)/2 - row); distance < 0 || d < distance {
			best, distance = key, d
		}
	}
	return best
}

// moveBeside takes the step being moved to the list on the left (step -1) or right (step 1), at
// the same place in it.
func (p *inspectPanel) moveBeside(f flow.Flow, block chartBlock, step int) {
	nav := chartNav{f}
	slot, ok := nav.beside(block, step)
	if !ok {
		return
	}
	_, index := slotOf(block.path)
	index = min(index, len(nav.steps(slot)))
	p.app.dropStep(f, block.path, slot.parent, slot.branch, index, p.selectMoved)
}
