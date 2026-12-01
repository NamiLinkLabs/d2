package layoutgraph

import "github.com/d2lang/d2/lib/label"

// Label is the label state attached to a layout node or edge.
type Label struct {
	Text     string
	Position label.Position
	Width    float64
	Height   float64

	positionFixed bool
	relocated     bool
}

// PositionFixed reports whether Position was supplied by the caller and must
// be preserved by automatic label placement.
func (l *Label) PositionFixed() bool {
	return l.positionFixed
}

// FixPosition marks Position as supplied by the caller.
func (l *Label) FixPosition() {
	l.positionFixed = true
}

// Relocate moves a fixed label to position because edges cross it where the
// caller put it. The label stays fixed, so automatic placement still leaves
// it alone, and Relocated reports the move to result validation.
func (l *Label) Relocate(position label.Position) {
	l.Position = position
	l.relocated = true
}

// Relocated reports whether a fixed label was moved off its requested
// position by Relocate.
func (l *Label) Relocated() bool {
	return l.relocated
}
