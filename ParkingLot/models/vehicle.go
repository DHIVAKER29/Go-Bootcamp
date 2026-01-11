package models

type Vehicle struct {
	BaseModel
	NumberPlate string      `json:"number_plate"`
	OwnerName   string      `json:"owner_name"`
	VehicleType VehicleType `json:"vehicle_type"`
}
