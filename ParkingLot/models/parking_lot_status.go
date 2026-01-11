package models

type ParkingLotStatus string

const (
    ParkingLotStatusOpen   ParkingLotStatus = "Open"
    ParkingLotStatusClosed ParkingLotStatus = "Closed"
    ParkingLotStatusFull   ParkingLotStatus = "Full"
)