package models

type ParkingFloor struct {
	BaseModel
	FloorNumber  int            `json:"floor_number"`
	ParkingSpots []*ParkingSpot `json:"parking_spots"`
	Gate         *Gate          `json:"gate"`
}
