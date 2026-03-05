package model

import "time"

type DepartmentID = uint64
type Department struct {
	ID          DepartmentID
	ParentID    *DepartmentID
	Name        string
	Departments []Department
	CreatedAt   time.Time
}

type CreateDepartmentInfo struct {
	Name     string
	ParentID *DepartmentID
}

type GetDepartmentDepth = uint8
type SearchParams struct {
	Depth            GetDepartmentDepth
	IncludeEmployees bool
}

type UpdateDepartmentInfo struct {
	Name     *string
	ParentID *DepartmentID
}

type DepartmentDeleteMode uint8

const (
	Cascade  DepartmentDeleteMode = 0
	Reassign DepartmentDeleteMode = 1
)

type DeleteDepartmentParams struct {
	Mode                   DepartmentDeleteMode
	ReassignToDepartmentID *DepartmentID
}
