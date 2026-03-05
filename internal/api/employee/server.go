package employee

import (
	"context"
	"fmt"
	"github.com/kirillmc/organization-server/internal/model"
)

type API struct {
	service Service
}

func NewService(repository Service) *API {
	return &API{service: repository}
}

func (a *API) Create(ctx context.Context, employee model.CreateEmployeeInfo) (model.Employee, error) {
	createdEmployee, err := a.service.Create(ctx, employee)
	if err != nil {
		return model.Employee{}, fmt.Errorf("could not create employee: %w", err)
	}

	return createdEmployee, nil
}
