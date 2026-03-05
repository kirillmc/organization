package model

import "time"

type EmployeeID = uint64
type Employee struct {
	ID           EmployeeID
	DepartmentID DepartmentID
	FullName     string
	Position     string
	HiredAt      *time.Time
	CreatedAt    time.Time
}

type CreateEmployeeInfo struct {
	DepartmentID DepartmentID
	FullName     string
	Position     string
	HiredAt      *time.Time
}
