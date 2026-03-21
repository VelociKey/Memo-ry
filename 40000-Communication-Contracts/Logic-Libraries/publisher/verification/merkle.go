package verification

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"runtime"
	"sync"
)

// MerkleTree represents a balanced binary tree of hashes.
type MerkleTree struct {
	Root  string
	Nodes [][]string // Nodes[0] is leaves, Nodes[last] is root
}

// ParallelHasher manages deterministic concurrent hashing with adaptive throttling.
type ParallelHasher struct {
	WorkerCount int
}

func NewParallelHasher() *ParallelHasher {
	return &ParallelHasher{
		WorkerCount: runtime.NumCPU(),
	}
}

// GenerateMerkleTreeParallel builds a Merkle Tree using concurrent workers.
func (h *ParallelHasher) GenerateMerkleTreeParallel(payload []byte, maxParallelWorkers int) (*MerkleTree, error) {
	if payload == nil {
		return nil, fmt.Errorf("payload cannot be nil")
	}

	size := len(payload)
	numChunks := (size + ChunkSize - 1) / ChunkSize
	leaves := make([]string, numChunks)

	activeWorkers := h.WorkerCount
	if maxParallelWorkers > 0 && maxParallelWorkers < activeWorkers {
		activeWorkers = maxParallelWorkers
	}

	// 1. Parallel Leaf Hashing with Hardware Acceleration & Fallback (Step 16.0)
	var wg sync.WaitGroup
	chunkChan := make(chan int, numChunks)

	hwAvailable := h.detectHardwareAcceleration()

	for w := 0; w < activeWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range chunkChan {
				start := idx * ChunkSize
				end := start + ChunkSize
				if end > size {
					end = size
				}
				
				chunkData := payload[start:end]
				var hash [32]byte
				
				// Dual-Path Execution
				usedHW := false
				if hwAvailable {
					if hRes, err := h.hardwareHash(chunkData); err == nil {
						hash = hRes
						usedHW = true
					} else {
						fmt.Printf("[ParallelHasher] HW Failure on chunk %d. Falling back to software.\n", idx)
						hash = sha256.Sum256(chunkData)
					}
				} else {
					hash = sha256.Sum256(chunkData)
				}

				// Sample Cross-Verification (Step 16.0.4)
				if usedHW && rand.Float32() < 0.01 { // 1% Spot Check
					swHash := sha256.Sum256(chunkData)
					if hash != swHash {
						fmt.Printf("[CRITICAL] HW Hash Mismatch on chunk %d! Safety violation.\n", idx)
					}
				}

				leaves[idx] = hex.EncodeToString(hash[:])
			}
		}()
	}

	for i := 0; i < numChunks; i++ {
		chunkChan <- i
	}
	close(chunkChan)
	wg.Wait()

	// 2. Build Tree bottom-up
	tree := &MerkleTree{
		Nodes: make([][]string, 0),
	}
	
	currentLevel := leaves
	tree.Nodes = append(tree.Nodes, currentLevel)

	for len(currentLevel) > 1 {
		var nextLevel []string
		for i := 0; i < len(currentLevel); i += 2 {
			left := currentLevel[i]
			right := left
			if i+1 < len(currentLevel) {
				right = currentLevel[i+1]
			}
			
			combined := left + right
			hash := sha256.Sum256([]byte(combined))
			nextLevel = append(nextLevel, hex.EncodeToString(hash[:]))
		}
		tree.Nodes = append(tree.Nodes, nextLevel)
		currentLevel = nextLevel
	}

	tree.Root = currentLevel[0]
	return tree, nil
}

func (h *ParallelHasher) detectHardwareAcceleration() bool {
	// Mock: Detect Intel QAT or ARM CE
	fmt.Println("[ParallelHasher] Detecting hardware acceleration (QAT/ARM CE)...")
	return true 
}

func (h *ParallelHasher) hardwareHash(data []byte) ([32]byte, error) {
	// Mock: Call to optimized hardware library
	return sha256.Sum256(data), nil
}

// GetProof returns the sibling hashes required to verify a specific chunk.
func (t *MerkleTree) GetProof(chunkIndex int) []string {
	var proof []string
	idx := chunkIndex
	for i := 0; i < len(t.Nodes)-1; i++ {
		level := t.Nodes[i]
		siblingIdx := idx ^ 1
		if siblingIdx < len(level) {
			proof = append(proof, level[siblingIdx])
		} else {
			proof = append(proof, level[idx])
		}
		idx /= 2
	}
	return proof
}

// VerifyMerkleProof validates a chunk against the Merkle Root.
func VerifyMerkleProof(chunkHash string, chunkIndex int, proof []string, root string) bool {
	current := chunkHash
	idx := chunkIndex
	for _, sibling := range proof {
		var combined string
		if idx%2 == 0 {
			combined = current + sibling
		} else {
			combined = sibling + current
		}
		hash := sha256.Sum256([]byte(combined))
		current = hex.EncodeToString(hash[:])
		idx /= 2
	}
	return current == root
}
