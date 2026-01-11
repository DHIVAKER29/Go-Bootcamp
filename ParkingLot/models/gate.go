package models

type Gate struct {
	BaseModel
	GateNumber int        `json:"gate_number"`
	Operator   *Operator  `json:"operator"`
	GateType   GateType   `json:"gate_type"`
	Status     GateStatus `json:"status"`
}
