package employee

import (
	"context"
	"fmt"
	"github.com/kirillmc/organization-server/internal/model"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (c *Service) Create(ctx context.Context, employee model.CreateEmployeeInfo) (model.Employee, error) {
	createdEmployee, err := c.repository.Create(ctx, employee)
	if err != nil {
		return model.Employee{}, fmt.Errorf("could not create employee: %w", err)
	}

	return createdEmployee, nil
}
