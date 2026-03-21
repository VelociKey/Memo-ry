package mesh

import (
	"fmt"
	"log/slog"
	"sync"
)

// TopologyNode represents a node in the mesh graph.
type TopologyNode struct {
	ID    string
	Peers []string
}

// MeshTopology manages the graph of node connections for deterministic propagation.
type MeshTopology struct {
	mu    sync.RWMutex
	Nodes map[string]*TopologyNode
}

func NewMeshTopology() *MeshTopology {
	return &MeshTopology{
		Nodes: make(map[string]*TopologyNode),
	}
}

// RegisterNode adds or updates a node in the topology.
func (t *MeshTopology) RegisterNode(id string, peers []string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Nodes[id] = &TopologyNode{ID: id, Peers: peers}
	slog.Debug("Topology: Node registered", "nodeID", id, "peers", peers)
}

// DFS performs a Depth-First Search to find a path between two nodes.
// This is used for deterministic routing instead of gossip.
func (t *MeshTopology) DFS(startID, targetID string) ([]string, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	visited := make(map[string]bool)
	path := []string{}
	
	if t.dfsRecursive(startID, targetID, visited, &path) {
		return path, nil
	}
	
	return nil, fmt.Errorf("no path found from %s to %s", startID, targetID)
}

func (t *MeshTopology) dfsRecursive(current, target string, visited map[string]bool, path *[]string) bool {
	visited[current] = true
	*path = append(*path, current)

	if current == target {
		return true
	}

	node, ok := t.Nodes[current]
	if !ok {
		// If we don't have the node in registry, we can't continue DFS from it.
		// In a real system, this would trigger a discovery.
		return false
	}

	for _, peer := range node.Peers {
		if !visited[peer] {
			if t.dfsRecursive(peer, target, visited, path) {
				return true
			}
		}
	}

	// Backtrack
	*path = (*path)[:len(*path)-1]
	return false
}

// BuildSpanningTree generates a parent-child mapping for deterministic broadcast.
func (t *MeshTopology) BuildSpanningTree(rootID string) map[string]string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	parents := make(map[string]string)
	visited := make(map[string]bool)
	queue := []string{rootID}
	visited[rootID] = true
	parents[rootID] = ""

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		node, ok := t.Nodes[current]
		if !ok {
			continue
		}

		for _, peer := range node.Peers {
			if !visited[peer] {
				visited[peer] = true
				parents[peer] = current
				queue = append(queue, peer)
			}
		}
	}

	return parents
}

// DeterministicPropagation calculates the children of each node in the spanning tree.
// This allows each node to propagate information only to its children, preventing cycles and gossip bloat.
func (t *MeshTopology) DeterministicPropagation(rootID string) map[string][]string {
	parents := t.BuildSpanningTree(rootID)
	children := make(map[string][]string)
	
	for node, parent := range parents {
		if parent != "" {
			children[parent] = append(children[parent], node)
		}
	}
	
	return children
}
