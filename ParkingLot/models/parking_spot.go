package models

type ParkingSpot struct {
	BaseModel
	SpotNumber            int               `json:"spot_number"`
	SupportedVehicleTypes []VehicleType     `json:"supported_vehicle_types"`
	Status                ParkingSpotStatus `json:"status"`
}
