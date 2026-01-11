package repository

import "parkinglot/models"

// VehicleRepository defines operations for Vehicle persistence
type VehicleRepository interface {
    FindByNumberPlate(numberPlate string) (*models.Vehicle, error)
    Save(vehicle *models.Vehicle) (*models.Vehicle, error)
}

// InMemoryVehicleRepository is an in-memory implementation
type InMemoryVehicleRepository struct {
    vehicles map[string]*models.Vehicle // keyed by number plate
}

func NewInMemoryVehicleRepository() *InMemoryVehicleRepository {
    return &InMemoryVehicleRepository{
        vehicles: make(map[string]*models.Vehicle),
    }
}

func (r *InMemoryVehicleRepository) FindByNumberPlate(numberPlate string) (*models.Vehicle, error) {
    vehicle, exists := r.vehicles[numberPlate]
    if !exists {
        return nil, nil
    }
    return vehicle, nil
}

func (r *InMemoryVehicleRepository) Save(vehicle *models.Vehicle) (*models.Vehicle, error) {
    r.vehicles[vehicle.NumberPlate] = vehicle
    return vehicle, nil
}