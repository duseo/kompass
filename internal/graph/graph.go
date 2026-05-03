// Package graph builds an in-memory dependency graph of services and answers
// impact questions such as "if this service goes down, who is affected?".
//
// An edge parent -> child means "parent depends on child". Therefore, when a
// child becomes unhealthy, every service that (transitively) depends on it is
// impacted. Impact analysis is a reverse traversal over the dependency edges.
package graph

import "sort"

// Edge is a directed dependency: Parent depends on Child.
type Edge struct {
	Parent string `json:"parent"`
	Child  string `json:"child"`
}

// Graph is an immutable dependency graph built from a set of services.
type Graph struct {
	nodes []string
	// dependsOn[a] is the set of services a directly depends on (a -> b).
	dependsOn map[string]map[string]bool
	// dependents[b] is the set of services that directly depend on b.
	dependents map[string]map[string]bool
}

// New builds a graph. The nodes argument lists every known service name;
// edges lists the dependency relationships. Edges referencing unknown nodes
// are retained so impact analysis still works for partially-discovered graphs.
func New(nodes []string, edges []Edge) *Graph {
	g := &Graph{
		dependsOn:  make(map[string]map[string]bool),
		dependents: make(map[string]map[string]bool),
	}

	seen := make(map[string]bool)
	add := func(n string) {
		if !seen[n] {
			seen[n] = true
			g.nodes = append(g.nodes, n)
		}
	}
	for _, n := range nodes {
		add(n)
	}
	for _, e := range edges {
		add(e.Parent)
		add(e.Child)
		if g.dependsOn[e.Parent] == nil {
			g.dependsOn[e.Parent] = make(map[string]bool)
		}
		if g.dependents[e.Child] == nil {
			g.dependents[e.Child] = make(map[string]bool)
		}
		g.dependsOn[e.Parent][e.Child] = true
		g.dependents[e.Child][e.Parent] = true
	}

	sort.Strings(g.nodes)
	return g
}

// Nodes returns all service names in the graph, sorted.
func (g *Graph) Nodes() []string {
	out := make([]string, len(g.nodes))
	copy(out, g.nodes)
	return out
}

// Edges returns all dependency edges, sorted for deterministic output.
func (g *Graph) Edges() []Edge {
	var edges []Edge
	for parent, children := range g.dependsOn {
		for child := range children {
			edges = append(edges, Edge{Parent: parent, Child: child})
		}
	}
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].Parent != edges[j].Parent {
			return edges[i].Parent < edges[j].Parent
		}
		return edges[i].Child < edges[j].Child
	})
	return edges
}

// DependenciesOf returns the direct dependencies of a service, sorted.
func (g *Graph) DependenciesOf(service string) []string {
	return sortedKeys(g.dependsOn[service])
}

// ImpactedBy returns every service that would be affected if the given service
// became unhealthy: all services that transitively depend on it. The failing
// service itself is not included. The result is sorted.
func (g *Graph) ImpactedBy(service string) []string {
	visited := make(map[string]bool)
	var queue []string
	for dep := range g.dependents[service] {
		queue = append(queue, dep)
	}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if visited[n] || n == service {
			continue
		}
		visited[n] = true
		for parent := range g.dependents[n] {
			if !visited[parent] {
				queue = append(queue, parent)
			}
		}
	}
	return sortedKeys(visited)
}

func sortedKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
