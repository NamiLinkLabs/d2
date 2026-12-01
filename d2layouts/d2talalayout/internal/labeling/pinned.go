package labeling

import (
	"github.com/d2lang/d2/d2layouts/d2talalayout/internal/layoutgraph"
	"github.com/d2lang/d2/lib/geo"
	"github.com/d2lang/d2/lib/label"
	"github.com/d2lang/d2/lib/shape"
)

// pinnedLabelAlternatives lists, nearest first, the inside border positions a
// container's pinned label may move to when edges cross it: the rest of its
// own side, then the opposite side. Other positions have no alternatives.
var pinnedLabelAlternatives = map[label.Position][]label.Position{
	label.InsideTopCenter:    {label.InsideTopLeft, label.InsideTopRight, label.InsideBottomCenter, label.InsideBottomLeft, label.InsideBottomRight},
	label.InsideTopLeft:      {label.InsideTopCenter, label.InsideTopRight, label.InsideBottomLeft, label.InsideBottomCenter, label.InsideBottomRight},
	label.InsideTopRight:     {label.InsideTopCenter, label.InsideTopLeft, label.InsideBottomRight, label.InsideBottomCenter, label.InsideBottomLeft},
	label.InsideBottomCenter: {label.InsideBottomLeft, label.InsideBottomRight, label.InsideTopCenter, label.InsideTopLeft, label.InsideTopRight},
	label.InsideBottomLeft:   {label.InsideBottomCenter, label.InsideBottomRight, label.InsideTopLeft, label.InsideTopCenter, label.InsideTopRight},
	label.InsideBottomRight:  {label.InsideBottomCenter, label.InsideBottomLeft, label.InsideTopRight, label.InsideTopCenter, label.InsideTopLeft},
	label.InsideMiddleLeft:   {label.InsideMiddleRight},
	label.InsideMiddleRight:  {label.InsideMiddleLeft},
}

// relocateCrossedPinnedLabel moves a container's pinned inside label when
// edges run through it. Routing does not treat labels as obstacles, so the
// edges keep their simple routes and the label moves instead, to the nearest
// alternative that is clear of edges, shapes and other labels. With no clear
// alternative the label stays where it was pinned.
func relocateCrossedPinnedLabel(
	g *layoutgraph.Graph,
	node *layoutgraph.Node,
	siblingsAndChildren, ancestors, placedLabels []*layoutgraph.Node,
	guard *labelPlacementWorkGuard,
) error {
	if !node.IsContainer() || node.Label.Relocated() {
		return nil
	}
	alternatives := pinnedLabelAlternatives[node.Label.Position]
	if len(alternatives) == 0 {
		return nil
	}
	crossed, err := edgeOverlapCount(labelCandidate(g, node, node.Label.Position), g.Edges, label.PADDING-1, guard)
	if err != nil || crossed == 0 {
		return err
	}
	for _, position := range alternatives {
		candidate := labelCandidate(g, node, position)
		candidate.PadLabelCandidate(label.PADDING)
		fits := layoutgraph.LabelBoxFits(node.InnerBox(), candidate.GetBox())
		candidate.PadLabelCandidate(-label.PADDING)
		if !fits {
			continue
		}
		clear := true
		for _, count := range []func() (int, error){
			func() (int, error) { return edgeOverlapCount(candidate, g.Edges, label.PADDING-1, guard) },
			func() (int, error) { return nodeOverlapCount(candidate, siblingsAndChildren, label.PADDING, guard) },
			func() (int, error) { return partialNodeOverlapCount(candidate, ancestors, label.PADDING, guard) },
			func() (int, error) { return nodeOverlapCount(candidate, placedLabels, label.PADDING, guard) },
		} {
			overlaps, err := count()
			if err != nil {
				return err
			}
			if overlaps > 0 {
				clear = false
				break
			}
		}
		if clear {
			node.Label.Relocate(position)
			return nil
		}
	}
	return nil
}

func labelCandidate(g *layoutgraph.Graph, node *layoutgraph.Node, position label.Position) *layoutgraph.Node {
	candidate := &layoutgraph.Node{
		Box: geo.Box{
			TopLeft: node.LabelTopLeft(position, node.Label.Width, node.Label.Height),
			Width:   node.Label.Width,
			Height:  node.Label.Height,
		},
		D2ID:  new(node.Label.Text),
		Graph: g,
	}
	candidate.SetShape(shape.SQUARE_TYPE)
	return candidate
}
