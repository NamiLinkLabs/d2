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

// TestPinnedContainerTitleIsAnObstacle checks that no route runs through a
// container title pinned inside the box. Labeling moves an unpinned title out
// of the way after routing, but a pinned one stays where the user put it.
func TestPinnedContainerTitleIsAnObstacle(t *testing.T) {
	cases := map[string]string{
		"top-center": fmt.Sprintf(pinnedTitleSource, "top-center"),
		"top-left":   fmt.Sprintf(pinnedTitleSource, "top-left"),
		"top-right":  fmt.Sprintf(pinnedTitleSource, "top-right"),
		"pipeline":   pinnedTitlePipelineSource,
	}
	for name, source := range cases {
		t.Run(name, func(t *testing.T) {
			opts := d2talalayout.DefaultOptions()
			_, g, err := compileTALAGraph(t.Context(), source, &opts)
			if err != nil {
				t.Fatal(err)
			}
			for _, obj := range g.Objects {
				if len(obj.ChildrenArray) == 0 || obj.LabelPosition == nil {
					continue
				}
				tl := obj.GetLabelTopLeft()
				box := geo.NewBox(tl, float64(obj.LabelDimensions.Width), float64(obj.LabelDimensions.Height))
				for _, edge := range g.Edges {
					for i := 1; i < len(edge.Route); i++ {
						if segmentCrossesBox(edge.Route[i-1], edge.Route[i], box) {
							t.Errorf("edge %s segment %v-%v crosses the pinned title of %s at %v %vx%v",
								edge.AbsID(), edge.Route[i-1], edge.Route[i], obj.AbsID(), box.TopLeft, box.Width, box.Height)
						}
					}
				}
			}
			if strings.Contains(name, "top-") {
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
