package models

type SpotAssignmentStrategyType string

const (
	StrategyRandom   SpotAssignmentStrategyType = "Random"
	StrategyNearest  SpotAssignmentStrategyType = "Nearest"
	StrategyCheapest SpotAssignmentStrategyType = "Cheapest"
	StrategyVIP      SpotAssignmentStrategyType = "VIP"
)
