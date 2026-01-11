package models

type GateStatus string

const (
    GateStatusOpen   GateStatus = "Open"
    GateStatusClosed GateStatus = "Closed"
)