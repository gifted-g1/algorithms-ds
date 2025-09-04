
package graph

import "testing"

func TestBFS(t *testing.T) {
    g := New()
    g.AddEdge(1,2); g.AddEdge(1,3); g.AddEdge(2,4)
    order := g.BFS(1)
    if len(order) != 4 {
        t.Fatalf("expected 4 nodes, got %d", len(order))
    }
}
