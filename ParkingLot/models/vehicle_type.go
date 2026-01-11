package models

type VehicleType int

const (
	HatchBack VehicleType = iota
	Sedan
	SUV
)

func (v VehicleType) String() string {
	switch v {
	case HatchBack:
		return "HatchBack"
	case Sedan:
		return "Sedan"
	case SUV:
		return "SUV"
	default:
		return "Unknown"
	}
}
