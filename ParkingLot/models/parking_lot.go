package models

type ParkingLot struct {
	BaseModel
	Floors                     []*ParkingFloor            `json:"floors"`
	Gates                      []*Gate                    `json:"gates"`
	SupportedVehicleTypes      []VehicleType              `json:"supported_vehicle_types"`
	Status                     ParkingLotStatus           `json:"status"`
	SpotAssignmentStrategyType SpotAssignmentStrategyType `json:"spot_assignment_strategy_type"`
}
