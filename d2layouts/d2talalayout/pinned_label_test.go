package d2talalayout_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/d2lang/d2/d2graph"
	"github.com/d2lang/d2/d2layouts/d2talalayout"
	"github.com/d2lang/d2/lib/geo"
)

const pinnedTitleSource = `direction: down

src: "Source" {
  a: "A"
}
dst: "A fairly long container title that spans the box" {
  label.near: %s
  x: "X"
  y: "Y"
}
src.a -> dst.x
src.a -> dst.y
`

const pinnedTitlePipelineSource = `direction: down
ingest: "Ingestion layer: collectors, parsers and validators" {
  label.near: top-center
  http; kafka; files
}
proc: "Processing layer: enrichment, dedupe and routing rules" {
  label.near: top-center
  enrich; dedupe; route
}
store: "Storage layer: hot cache, warm index and cold archive" {
  label.near: top-center
  cache; index; archive
}
serve: "Serving layer: query API and streaming subscriptions" {
  label.near: top-center
  api; stream
}
ingest.http -> proc.enrich
ingest.kafka -> proc.dedupe
ingest.files -> proc.route
proc.enrich -> store.cache
proc.dedupe -> store.index
proc.route -> store.archive
store.cache -> serve.api
store.index -> serve.stream
`

// TestCrossedPinnedContainerTitleMoves checks that edges keep their simple
// routes and a container title pinned inside the box moves out of their way
// when a clear inside position exists, and otherwise stays where it was pinned.
func TestCrossedPinnedContainerTitleMoves(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   map[string]string
	}{
		{name: "top-center", source: fmt.Sprintf(pinnedTitleSource, "top-center"), want: map[string]string{"dst": "INSIDE_BOTTOM_CENTER"}},
		{name: "top-left", source: fmt.Sprintf(pinnedTitleSource, "top-left"), want: map[string]string{"dst": "INSIDE_BOTTOM_LEFT"}},
		{name: "top-right", source: fmt.Sprintf(pinnedTitleSource, "top-right"), want: map[string]string{"dst": "INSIDE_BOTTOM_RIGHT"}},
		{name: "bottom-center uncrossed", source: fmt.Sprintf(pinnedTitleSource, "bottom-center"), want: map[string]string{"dst": "INSIDE_BOTTOM_CENTER"}},
		// A middle layer has edges entering from the top and leaving from
		// the bottom, so no inside position is clear and its title stays.
		{name: "pipeline", source: pinnedTitlePipelineSource, want: map[string]string{
			"ingest": "INSIDE_TOP_CENTER",
			"proc":   "INSIDE_TOP_CENTER",
			"serve":  "INSIDE_BOTTOM_CENTER",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := d2talalayout.DefaultOptions()
			_, g, err := compileTALAGraph(t.Context(), tc.source, &opts)
			if err != nil {
				t.Fatal(err)
			}
			for _, obj := range g.Objects {
				want, checked := tc.want[obj.AbsID()]
				if !checked {
					continue
				}
				if obj.LabelPosition == nil || *obj.LabelPosition != want {
					t.Errorf("%s title position = %v, want %s", obj.AbsID(), obj.LabelPosition, want)
				}
				if want == "INSIDE_TOP_CENTER" && obj.AbsID() != "ingest" {
					continue // crossed, with nowhere clear to go
				}
				tl := obj.GetLabelTopLeft()
				box := geo.NewBox(tl, float64(obj.LabelDimensions.Width), float64(obj.LabelDimensions.Height))
				for _, edge := range g.Edges {
					for i := 1; i < len(edge.Route); i++ {
						if segmentCrossesBox(edge.Route[i-1], edge.Route[i], box) {
							t.Errorf("edge %s crosses the title of %s", edge.AbsID(), obj.AbsID())
						}
					}
				}
			}
			if strings.HasPrefix(tc.name, "top-") {
				assertAbove(t, g, "src", "dst")
			}
		})
	}
}

func assertAbove(t *testing.T, g *d2graph.Graph, above, below string) {
	t.Helper()
	var a, b *d2graph.Object
	for _, obj := range g.Objects {
		switch obj.AbsID() {
		case above:
			a = obj
		case below:
			b = obj
		}
	}
	if a == nil || b == nil {
		t.Fatalf("missing %s or %s", above, below)
	}
	if a.TopLeft.Y+a.Height > b.TopLeft.Y {
		t.Errorf("direction: down placed %s (y=%v) below %s (y=%v)", above, a.TopLeft.Y, below, b.TopLeft.Y)
	}
}

// segmentCrossesBox reports whether an axis-aligned route segment enters the
// open interior of box.
func segmentCrossesBox(a, b *geo.Point, box *geo.Box) bool {
	left, right := box.TopLeft.X, box.TopLeft.X+box.Width
	top, bottom := box.TopLeft.Y, box.TopLeft.Y+box.Height
	minX, maxX := min(a.X, b.X), max(a.X, b.X)
	minY, maxY := min(a.Y, b.Y), max(a.Y, b.Y)
	return minX < right && maxX > left && minY < bottom && maxY > top
}
