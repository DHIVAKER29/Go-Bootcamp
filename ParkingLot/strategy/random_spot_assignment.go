package strategy

import (
    "errors"
    "math/rand"
    "parkinglot/models"
)

type RandomSpotAssignment struct {
	ParkingLot *models.ParkingLot
}

func (r *RandomSpotAssignment) AssignSpot(gate *models.Gate, vehicleType models.VehicleType) (*models.ParkingSpot, error) {
	var availableSpots []*models.ParkingSpot

	for _, floor := range r.ParkingLot.Floors {
		for _, spot := range floor.ParkingSpots {
			if spot.Status ==  models.Available && r.supportsVehicleType(spot, vehicleType) {
				availableSpots = append(availableSpots, spot)
			}	
		}
	}

	if len(availableSpots) == 0 {
		return nil, errors.New("no available spots found")
	}

	randomIndex := rand.Intn(len(availableSpots))
	return availableSpots[randomIndex], nil
}


func (r *RandomSpotAssignment) supportsVehicleType(spot *models.ParkingSpot, vehicleType models.VehicleType) bool {
	for _, supported := range spot.SupportedVehicleTypes {
		if supported == vehicleType{
			return true
		}
	}
	return false
}