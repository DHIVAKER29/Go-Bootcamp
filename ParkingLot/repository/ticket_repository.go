package repository

import "parkinglot/models"

// TicketRepository defines operations for Ticket persistence
type TicketRepository interface {
    FindByID(id int64) (*models.Ticket, error)
    Save(ticket *models.Ticket) (*models.Ticket, error)
}

// InMemoryTicketRepository is an in-memory implementation
type InMemoryTicketRepository struct {
    tickets map[int64]*models.Ticket
    nextID  int64
}

func NewInMemoryTicketRepository() *InMemoryTicketRepository {
    return &InMemoryTicketRepository{
        tickets: make(map[int64]*models.Ticket),
        nextID:  1,
    }
}

func (r *InMemoryTicketRepository) FindByID(id int64) (*models.Ticket, error) {
    ticket, exists := r.tickets[id]
    if !exists {
        return nil, nil
    }
    return ticket, nil
}

func (r *InMemoryTicketRepository) Save(ticket *models.Ticket) (*models.Ticket, error) {
    if ticket.ID == 0 {
        ticket.ID = r.nextID
        r.nextID++
    }
    r.tickets[ticket.ID] = ticket
    return ticket, nil
}