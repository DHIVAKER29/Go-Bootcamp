package repository

import "parkinglot/models"

// GateRepository defines operations for Gate persistence
type GateRepository interface {
    FindByID(id int64) (*models.Gate, error)
    Save(gate *models.Gate) (*models.Gate, error)
}

// InMemoryGateRepository is an in-memory implementation
type InMemoryGateRepository struct {
    gates map[int64]*models.Gate
}

// NewInMemoryGateRepository creates a new repository instance
func NewInMemoryGateRepository() *InMemoryGateRepository {
    return &InMemoryGateRepository{
        gates: make(map[int64]*models.Gate),
    }
}

// FindByID retrieves a gate by ID
func (r *InMemoryGateRepository) FindByID(id int64) (*models.Gate, error) {
    gate, exists := r.gates[id]
    if !exists {
        return nil, nil // not found, no error
    }
    return gate, nil
}

// Save stores a gate
func (r *InMemoryGateRepository) Save(gate *models.Gate) (*models.Gate, error) {
    r.gates[gate.ID] = gate
    return gate, nil
}