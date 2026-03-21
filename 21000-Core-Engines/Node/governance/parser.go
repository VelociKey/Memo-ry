package governance

import (
	"fmt"
	"os"

	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/codec"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

// Parser handles the loading of node-specific governance state.
type Parser struct {
	codec *codec.JEBNFCodec
}

func NewParser() *Parser {
	return &Parser{codec: &codec.JEBNFCodec{}}
}

// LoadFromFile reads the Node-Governance.jebnf file.
func (p *Parser) LoadFromFile(path string) (*domain.NodeGovernance, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read node governance: %w", err)
	}

	gov := &domain.NodeGovernance{}
	if err := p.codec.Unmarshal(data, gov); err != nil {
		return nil, fmt.Errorf("failed to unmarshal node governance: %w", err)
	}

	return gov, nil
}

// SaveToFile persists the node governance state.
func (p *Parser) SaveToFile(path string, gov *domain.NodeGovernance) error {
	data, err := p.codec.Marshal(gov)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
