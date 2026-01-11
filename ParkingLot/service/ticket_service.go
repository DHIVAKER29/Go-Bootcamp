package service

import (
    "errors"
    "time"
    
    "parkinglot/factory"
    "parkinglot/models"
    "parkinglot/repository"
)

// TicketService handles ticket-related business logic
type TicketService struct {
    gateRepo      repository.GateRepository
    vehicleRepo   repository.VehicleRepository
    ticketRepo    repository.TicketRepository
    parkingLot    *models.ParkingLot
}

// NewTicketService creates a new TicketService with dependencies
func NewTicketService(
    gateRepo repository.GateRepository,
    vehicleRepo repository.VehicleRepository,
    ticketRepo repository.TicketRepository,
    parkingLot *models.ParkingLot,
) *TicketService {
    return &TicketService{
        gateRepo:    gateRepo,
        vehicleRepo: vehicleRepo,
        ticketRepo:  ticketRepo,
        parkingLot:  parkingLot,
    }
}

// IssueTicket creates a new parking ticket for a vehicle
func (s *TicketService) IssueTicket(
    numberPlate string,
    vehicleType models.VehicleType,
    ownerName string,
    gateID int64,
) (*models.Ticket, error) {
    
    // 1. Get the gate
    gate, err := s.gateRepo.FindByID(gateID)
    if err != nil {
        return nil, err
    }
    if gate == nil {
        return nil, errors.New("gate not found")
    }
    
    // 2. Get or create vehicle
    vehicle, err := s.vehicleRepo.FindByNumberPlate(numberPlate)
    if err != nil {
        return nil, err
    }
    if vehicle == nil {
        // First time visitor - create new vehicle
        vehicle = &models.Vehicle{
            NumberPlate: numberPlate,
            OwnerName:   ownerName,
            VehicleType: vehicleType,
        }
        vehicle, err = s.vehicleRepo.Save(vehicle)
        if err != nil {
            return nil, err
        }
    }
    
    // 3. Get strategy from factory and assign spot
    strategy, err := factory.GetSpotAssignmentStrategy(
        s.parkingLot.SpotAssignmentStrategyType,
        s.parkingLot,
    )
    if err != nil {
        return nil, err
    }
    
    parkingSpot, err := strategy.AssignSpot(gate, vehicleType)
    if err != nil {
        return nil, err
    }
    
    // 4. Mark spot as occupied
    parkingSpot.Status = models.Occupied
    
    // 5. Create ticket
    ticket := &models.Ticket{
        Vehicle:     vehicle,
        ParkingSpot: parkingSpot,
        Gate:        gate,
        GeneratedBy: gate.Operator,
        EntryTime:   time.Now(),
    }
    
    // 6. Save and return ticket
    return s.ticketRepo.Save(ticket)
}