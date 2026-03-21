package verification

import (
	"fmt"
)

// DifferentialPuller (Step 170.1) optimizes multi-version jumps by reusing Merkle sub-trees.
type DifferentialPuller struct {
	Inventory map[string]string // map[ChunkHash]Data (Mocked local storage)
}

func NewDifferentialPuller() *DifferentialPuller {
	return &DifferentialPuller{
		Inventory: make(map[string]string),
	}
}

// PlanDifferentialPull (Step 170.1.2) compares current and target Merkle Trees
// to identify only the missing sub-trees or leaves.
func (p *DifferentialPuller) PlanDifferentialPull(currentTree, targetTree *MerkleTree) []int {
	fmt.Println("[DifferentialPuller] Calculating minimal delta for non-linear version jump...")
	
	var missingIndices []int
	
	// Comparison Logic:
	// We iterate through the target tree leaves and check if we already have the chunk.
	// In a full implementation, this would compare sub-tree roots at various levels (Step 170.1.1).
	targetLeaves := targetTree.Nodes[0]
	
	for i, hash := range targetLeaves {
		if _, ok := p.Inventory[hash]; !ok {
			missingIndices = append(missingIndices, i)
		}
	}

	savings := 100.0 * (1.0 - float64(len(missingIndices))/float64(len(targetLeaves)))
	fmt.Printf("[DifferentialPuller] PLAN: Fetching %d/%d chunks (Efficiency: %.1f%% sub-tree reuse)\n", 
		len(missingIndices), len(targetLeaves), savings)
	
	return missingIndices
}

// AddToInventory simulates downloading or possessing a chunk.
func (p *DifferentialPuller) AddToInventory(hash string, data string) {
	p.Inventory[hash] = data
}
