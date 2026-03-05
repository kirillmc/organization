package service

import "github.com/kirillmc/organization-server/internal/service/employee"
import "github.com/kirillmc/organization-server/internal/service/department"

type Services struct {
	EmployeeService   employee.Service
	DepartmentService department.Service
}

func NewServices() *Services {

}