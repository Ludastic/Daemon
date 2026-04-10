package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"workstation-agent/internal/model"
)

const currentSchemaVersion = 1

type Store struct {
	path string
	mu   sync.Mutex
}

func NewStore(stateDir string) *Store {
	return &Store{path: filepath.Join(stateDir, "state.json")}
}

func (s *Store) Load() (model.ExecutionState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return model.ExecutionState{
				SchemaVersion: currentSchemaVersion,
				Resources:     map[string]model.ResourceExecutionState{},
			}, nil
		}
		return model.ExecutionState{}, fmt.Errorf("read state: %w", err)
	}

	var st model.ExecutionState
	if err := json.Unmarshal(data, &st); err != nil {
		return model.ExecutionState{}, fmt.Errorf("decode state: %w", err)
	}
	if st.SchemaVersion == 0 {
		st.SchemaVersion = currentSchemaVersion
	}
	if st.Resources == nil {
		st.Resources = map[string]model.ResourceExecutionState{}
	}
	return st, nil
}

func (s *Store) Save(st model.ExecutionState) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	st.SchemaVersion = currentSchemaVersion
	if st.Resources == nil {
		st.Resources = map[string]model.ResourceExecutionState{}
	}

	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create state dir: %w", err)
	}

	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}

	tmpPath := s.path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o600); err != nil {
		return fmt.Errorf("write temp state: %w", err)
	}
	if err := os.Rename(tmpPath, s.path); err != nil {
		return fmt.Errorf("replace state: %w", err)
	}
	return nil
}
