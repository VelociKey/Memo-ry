package codec

import (
	"fmt"
	"strings"
)

// SovereignBlock represents a flattened unit of execution within a jeBNF graph.
type SovereignBlock struct {
	Name         string
	RawBody      string
	Dependencies []string // Names of blocks this block depends on
}

// ExecutionGraph represents the Directed Acyclic Graph (DAG) of blocks.
type ExecutionGraph struct {
	Blocks map[string]*SovereignBlock
	Order  []string // Topological sort order
}

// Flatten extracts named blocks from a jeBNF string and detects dependencies.
func (c *JEBNFCodec) Flatten(data string) (*ExecutionGraph, error) {
	graph := &ExecutionGraph{
		Blocks: make(map[string]*SovereignBlock),
	}

	type blockEntry struct {
		name string
		body *strings.Builder
	}
	var stack []*blockEntry
	
	depth := 0
	inQuote := false
	var lastName strings.Builder

	for i := 0; i < len(data); i++ {
		ch := data[i]
		if ch == '"' && (i == 0 || data[i-1] != '\\') {
			inQuote = !inQuote
		}

		if !inQuote {
			if ch == '{' {
				name := strings.TrimSpace(lastName.String())
				if name == "" {
					name = fmt.Sprintf("anonymous_%d_%d", depth, i)
				}
				stack = append(stack, &blockEntry{name: name, body: &strings.Builder{}})
				lastName.Reset()
				depth++
				continue
			} else if ch == '}' {
				if len(stack) == 0 {
					return nil, fmt.Errorf("unbalanced braces (extra closing brace)")
				}
				
				finished := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				depth--
				
				block := &SovereignBlock{
					Name:    finished.name,
					RawBody: finished.body.String(),
				}
				graph.Blocks[finished.name] = block
				
				if len(stack) > 0 {
					parent := stack[len(stack)-1]
					if _, ok := graph.Blocks[parent.name]; !ok {
						graph.Blocks[parent.name] = &SovereignBlock{Name: parent.name}
					}
					graph.Blocks[parent.name].Dependencies = append(graph.Blocks[parent.name].Dependencies, finished.name)
				}
				continue
			}
		}

		if depth > 0 {
			stack[len(stack)-1].body.WriteByte(ch)
		} else if !inQuote {
			if ch != ' ' && ch != '\n' && ch != '\r' && ch != '\t' && ch != '=' {
				lastName.WriteByte(ch)
			}
		}
	}

	if depth != 0 {
		return nil, fmt.Errorf("lexical error: unbalanced braces")
	}

	return graph, nil
}

// Sort performs a depth-first topological sort on the graph.
func (g *ExecutionGraph) Sort() error {
	visited := make(map[string]bool)
	onStack := make(map[string]bool)
	var order []string

	var visit func(string) error
	visit = func(name string) error {
		if onStack[name] {
			return fmt.Errorf("cyclic dependency detected at block %s", name)
		}
		if visited[name] {
			return nil
		}

		onStack[name] = true
		block, ok := g.Blocks[name]
		if ok {
			for _, dep := range block.Dependencies {
				if err := visit(dep); err != nil {
					return err
				}
			}
		}
		onStack[name] = false
		visited[name] = true
		order = append(order, name)
		return nil
	}

	// Important: We need a stable sort or at least consistent iteration.
	// Map iteration is random in Go.
	for name := range g.Blocks {
		if err := visit(name); err != nil {
			return err
		}
	}

	g.Order = order
	return nil
}
