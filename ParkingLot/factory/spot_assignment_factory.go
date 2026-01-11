package factory

import (
    "errors"
    "parkinglot/models"
    "parkinglot/strategy"
)

// GetSpotAssignmentStrategy returns the appropriate strategy based on type
func GetSpotAssignmentStrategy(
    strategyType models.SpotAssignmentStrategyType,
    parkingLot *models.ParkingLot,
) (strategy.SpotAssignmentStrategy, error) {
    
    switch strategyType {
    case models.StrategyRandom:
        return &strategy.RandomSpotAssignment{
            ParkingLot: parkingLot,
        }, nil
        
    case models.StrategyNearest:
        // TODO: implement NearestSpotAssignment
        return nil, errors.New("nearest strategy not implemented yet")
        
    case models.StrategyVIP:
        // TODO: implement VIPSpotAssignment
        return nil, errors.New("VIP strategy not implemented yet")
        
    default:
        return nil, errors.New("unknown strategy type")
    }
}