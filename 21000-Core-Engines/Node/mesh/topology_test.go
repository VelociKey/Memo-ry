package mesh

import (
	"testing"
)

func TestMeshTopologyDFS(t *testing.T) {
	topo := NewMeshTopology()
	topo.RegisterNode("A", []string{"B", "C"})
	topo.RegisterNode("B", []string{"D"})
	topo.RegisterNode("C", []string{"D", "E"})
	topo.RegisterNode("D", []string{"E"})
	topo.RegisterNode("E", []string{})

	path, err := topo.DFS("A", "E")
	if err != nil {
		t.Fatalf("Failed to find path: %v", err)
	}

	// DFS on A,B,D,E (alphabetical or order of registration)
	t.Logf("DFS Path: %v", path)
	if path[0] != "A" || path[len(path)-1] != "E" {
		t.Errorf("Path mismatch: %v", path)
	}
}

func TestMeshTopologyDFSError(t *testing.T) {
	topo := NewMeshTopology()
	topo.RegisterNode("A", []string{"B"})
	topo.RegisterNode("C", []string{"D"})

	_, err := topo.DFS("A", "D")
	if err == nil {
		t.Error("Expected error for unreachable target, got nil")
	}

	_, err = topo.DFS("Unknown", "A")
	if err == nil {
		t.Error("Expected error for unknown start node, got nil")
	}
}

func TestMeshTopologySpanningTree(t *testing.T) {
	topo := NewMeshTopology()
	topo.RegisterNode("A", []string{"B", "C"})
	topo.RegisterNode("B", []string{"A", "D"})
	topo.RegisterNode("C", []string{"A", "D"})
	topo.RegisterNode("D", []string{"B", "C"})

	parents := topo.BuildSpanningTree("A")
	
	// Spanning tree should have A as root (empty parent)
	if parents["A"] != "" {
		t.Errorf("A should be root, got parent: %s", parents["A"])
	}
	
	// All nodes should be in the tree
	for _, id := range []string{"A", "B", "C", "D"} {
		if _, ok := parents[id]; !ok {
			t.Errorf("Node %s missing from spanning tree", id)
		}
	}
}

func TestMeshTopologyDeterministicPropagation(t *testing.T) {
	topo := NewMeshTopology()
	topo.RegisterNode("A", []string{"B", "C"})
	topo.RegisterNode("B", []string{"D"})
	topo.RegisterNode("C", []string{"D"})
	topo.RegisterNode("D", []string{})

	children := topo.DeterministicPropagation("A")
	
	// A should have B and C as children
	if len(children["A"]) != 2 {
		t.Errorf("A should have 2 children, got: %v", children["A"])
	}
	
	// B or C should have D as child, but NOT both (it's a tree)
	countD := 0
	if contains(children["B"], "D") { countD++ }
	if contains(children["C"], "D") { countD++ }
	
	if countD != 1 {
		t.Errorf("D should have exactly one parent in spanning tree, got: %d", countD)
	}
}

func contains(slice []string, val string) bool {
	for _, item := range slice {
		if item == val {
			return true
		}
	}
	return false
}
