package layoutgraph

// Shared geometry invariants used by multiple layout stages.
const (
	// AxisAlignmentTolerance is the maximum coordinate difference still treated
	// as axis-aligned.
	AxisAlignmentTolerance = 1.0
	// NodeGap is the minimum gap between unconnected nodes.
	NodeGap = 20
	// ConnectedNodeGap is the minimum gap between connected nodes.
	ConnectedNodeGap = 60
	// TableNodeGap leaves enough room for table-edge routing.
	TableNodeGap = 2 * ConnectedNodeGap
	// ContainerPadding is the ordinary padding on each side of a container.
	ContainerPadding = 60

	// MaxIconSize caps positioned icon geometry.
	MaxIconSize = 64

	// MinArrowheadClearance is the minimum route length needed to fit an arrowhead.
	MinArrowheadClearance = 20.0
	// MinPortClearance keeps the first route bend away from its port.
	MinPortClearance = 20.0
	// MinRouteNodeClearance keeps visibility-graph points away from node bounds.
	MinRouteNodeClearance = 20.0
	// PinnedLabelRouteLane is the extra space kept between a container's
	// pinned inside label and its children when edges cross the container's
	// border. It leaves room for a route lane that clears both the label text
	// and the children, so edges can reach the children without running
	// through the label.
	PinnedLabelRouteLane = MinRouteNodeClearance + MinPortClearance
	// TreeParentSpacing is the fixed gap used to place and route tree levels.
	TreeParentSpacing = 100.0

	// CrossingCostWeight is the shared penalty for one edge crossing.
	CrossingCostWeight = 0.48 * 0.48 * 0.48
)
