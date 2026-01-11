package models

type Operator struct {
	BaseModel
	EmpId   int    `json:"emp_id"`
	EmpName string `json:"emp_name"`
}
