package routing

import (
	"math"

	"github.com/d2lang/d2/d2layouts/d2talalayout/internal/layoutgraph"
	"github.com/d2lang/d2/lib/geo"
	"github.com/d2lang/d2/lib/label"
)

// pinnedLabelCrossingCost is charged for each route segment that runs through
// a container's pinned inside label. Labeling moves an unpinned label out of
// a route's way after routing, but a pinned label stays where the user put it,
// so routing treats it as an obstacle. The cost is finite so that an edge
// with no other way in still gets a route.
const pinnedLabelCrossingCost = basicallyInfinity / 100

// pinnedInsideLabelBox returns the box, with label padding on every side, of
// a container's label when the label is pinned to an inside position along
// the container's border.
func pinnedInsideLabelBox(n *layoutgraph.Node) (geo.Box, bool) {
	if n == nil || n.TopLeft == nil || !n.IsContainer() || n.Label == nil || n.Label.Text == "" {
		return geo.Box{}, false
	}
	if !n.Label.PositionFixed() || n.Label.Position.IsOutside() || n.Label.Position == label.InsideMiddleCenter {
		return geo.Box{}, false
	}
	tl := n.LabelTopLeft(n.Label.Position, n.Label.Width, n.Label.Height)
	return geo.Box{
		TopLeft: geo.NewPoint(tl.X-label.PADDING, tl.Y-label.PADDING),
		Width:   n.Label.Width + 2*label.PADDING,
		Height:  n.Label.Height + 2*label.PADDING,
	}, true
}

// pinnedLabelLanes returns the visibility-graph lines that run between each
// pinned inside container label and the container's children. Without them
// the only way from the border to a child under the label is through the
// label itself.
func pinnedLabelLanes(g *layoutgraph.Graph, guard *ovgBuildGuard) (xs, ys map[float64]struct{}, err error) {
	xs = make(map[float64]struct{})
	ys = make(map[float64]struct{})
	clearance := layoutgraph.MinRouteNodeClearance + 1
	for _, container := range g.Nodes {
		if err := guard.step(); err != nil {
			return nil, nil, err
		}
		box, ok := pinnedInsideLabelBox(container)
		if !ok {
			continue
		}
		top, bottom := math.Inf(1), math.Inf(-1)
		left, right := math.Inf(1), math.Inf(-1)
		hasChild := false
		for _, child := range g.Nodes {
			if err := guard.step(); err != nil {
				return nil, nil, err
			}
			if child.Container != container || child.TopLeft == nil {
				continue
			}
			hasChild = true
			top = math.Min(top, child.TopLeft.Y)
			bottom = math.Max(bottom, child.TopLeft.Y+child.Height)
			left = math.Min(left, child.TopLeft.X)
			right = math.Max(right, child.TopLeft.X+child.Width)
		}
		if !hasChild {
			continue
		}
		switch container.Label.Position {
		case label.InsideTopLeft, label.InsideTopCenter, label.InsideTopRight:
			if lane := math.Round(top - clearance); lane > box.TopLeft.Y+box.Height {
				ys[lane] = struct{}{}
			}
		case label.InsideBottomLeft, label.InsideBottomCenter, label.InsideBottomRight:
			if lane := math.Round(bottom + clearance); lane < box.TopLeft.Y {
				ys[lane] = struct{}{}
			}
		case label.InsideMiddleLeft:
			if lane := math.Round(left - clearance); lane > box.TopLeft.X+box.Width {
				xs[lane] = struct{}{}
			}
		case label.InsideMiddleRight:
			if lane := math.Round(right + clearance); lane < box.TopLeft.X {
				xs[lane] = struct{}{}
			}
		}
	}
	return xs, ys, guard.check()
}

// pinnedLabelSegmentsGuarded returns the sides of every pinned inside
// container label box that run along the given axis, for passes that keep
// route segments between node sides.
func pinnedLabelSegmentsGuarded(g *layoutgraph.Graph, isHorizontal bool, guard *routeWorkGuard) ([]*geo.Segment, error) {
	var out []*geo.Segment
	for _, n := range g.Nodes {
		if err := guard.step(); err != nil {
			return nil, err
		}
		box, ok := pinnedInsideLabelBox(n)
		if !ok {
			continue
		}
		tl := box.TopLeft
		if isHorizontal {
			out = append(out,
				&geo.Segment{Start: geo.NewPoint(tl.X, tl.Y), End: geo.NewPoint(tl.X+box.Width, tl.Y)},
				&geo.Segment{Start: geo.NewPoint(tl.X, tl.Y+box.Height), End: geo.NewPoint(tl.X+box.Width, tl.Y+box.Height)},
			)
		} else {
			out = append(out,
				&geo.Segment{Start: geo.NewPoint(tl.X, tl.Y), End: geo.NewPoint(tl.X, tl.Y+box.Height)},
				&geo.Segment{Start: geo.NewPoint(tl.X+box.Width, tl.Y), End: geo.NewPoint(tl.X+box.Width, tl.Y+box.Height)},
			)
		}
	}
	return out, nil
}
