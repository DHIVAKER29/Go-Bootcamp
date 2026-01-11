package models

import "time"

type Ticket struct {
	BaseModel
	Number      string       `json:"number"`
	Vehicle     *Vehicle     `json:"vehicle"`
	NumberPlate string       `json:"number_plate"`
	ParkingSpot *ParkingSpot `json:"parking_spot"`
	Gate        *Gate        `json:"gate"`
	GeneratedBy *Operator    `json:"generated_by"`
	EntryTime   time.Time    `json:"entry_time"`
}
