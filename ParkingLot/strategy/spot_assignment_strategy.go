package strategy

import "parkinglot/models"

type SpotAssignmentStrategy interface {
	AssignSpot(gate *models.Gate, vehicleType models.VehicleType) (*models.ParkingSpot, error)
}
