package graph

import (
	"reflect"
	"testing"
)

// buildTestGraph creates the following dependency chain:
//
//	web -> orders -> inventory
//	web -> orders -> payments
//	checkout -> payments
//
// Edge a -> b means "a depends on b".
func buildTestGraph() *Graph {
	return New(
		[]string{"web", "orders", "inventory", "payments", "checkout", "isolated"},
		[]Edge{
			{Parent: "web", Child: "orders"},
			{Parent: "orders", Child: "inventory"},
			{Parent: "orders", Child: "payments"},
			{Parent: "checkout", Child: "payments"},
		},
	)
}

func TestDependenciesOf(t *testing.T) {
	g := buildTestGraph()
	got := g.DependenciesOf("orders")
	want := []string{"inventory", "payments"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DependenciesOf(orders) = %v, want %v", got, want)
	}
	if deps := g.DependenciesOf("inventory"); len(deps) != 0 {
		t.Fatalf("DependenciesOf(inventory) = %v, want empty", deps)
	}
}

func TestImpactedByLeaf(t *testing.T) {
	g := buildTestGraph()
	// If inventory fails, only orders (direct) and web (transitive) are impacted.
	got := g.ImpactedBy("inventory")
	want := []string{"orders", "web"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ImpactedBy(inventory) = %v, want %v", got, want)
	}
}

func TestImpactedByShared(t *testing.T) {
	g := buildTestGraph()
	// payments is depended on by orders (=> web) and checkout.
	got := g.ImpactedBy("payments")
	want := []string{"checkout", "orders", "web"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ImpactedBy(payments) = %v, want %v", got, want)
	}
}

func TestImpactedByRootHasNoImpact(t *testing.T) {
	g := buildTestGraph()
	if got := g.ImpactedBy("web"); len(got) != 0 {
		t.Fatalf("ImpactedBy(web) = %v, want empty", got)
	}
}

func TestImpactedByIsolatedNode(t *testing.T) {
	g := buildTestGraph()
	if got := g.ImpactedBy("isolated"); len(got) != 0 {
		t.Fatalf("ImpactedBy(isolated) = %v, want empty", got)
	}
}

func TestImpactedByHandlesCycle(t *testing.T) {
	// a -> b -> c -> a. A cycle must not cause infinite traversal.
	g := New(
		[]string{"a", "b", "c"},
		[]Edge{
			{Parent: "a", Child: "b"},
			{Parent: "b", Child: "c"},
			{Parent: "c", Child: "a"},
		},
	)
	got := g.ImpactedBy("a")
	want := []string{"b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ImpactedBy(a) with cycle = %v, want %v", got, want)
	}
}

func TestNodesAndEdgesSorted(t *testing.T) {
	g := buildTestGraph()
	nodes := g.Nodes()
	want := []string{"checkout", "inventory", "isolated", "orders", "payments", "web"}
	if !reflect.DeepEqual(nodes, want) {
		t.Fatalf("Nodes() = %v, want %v", nodes, want)
	}
	edges := g.Edges()
	if len(edges) != 4 {
		t.Fatalf("Edges() len = %d, want 4", len(edges))
	}
	// Verify sort order: first by parent, then child.
	if edges[0].Parent != "checkout" || edges[0].Child != "payments" {
		t.Fatalf("Edges()[0] = %+v, want {checkout payments}", edges[0])
	}
}
