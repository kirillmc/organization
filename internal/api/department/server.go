package department

import (
	"context"
	"github.com/kirillmc/organization-server/internal/model"
)

type API struct {
	service Service
}

func NewService(service Service) *API {
	return &API{service: service}
}

func (a *API) GetByID(ctx context.Context, id model.DepartmentID, params model.SearchParams) (model.Department, error) {
	department, err := a.GetByID(ctx, id, params)
	if err != nil {
		return model.Department{}, err
	}

	return department, nil
}
func (a *API) Create(ctx context.Context, department model.CreateDepartmentInfo) (model.Department, error) {
	createdDepartment, err := a.Create(ctx, department)
	if err != nil {
		return model.Department{}, err
	}

	return createdDepartment, nil
}

// TODO: при update какую вложенность возвращать?
func (a *API) Update(ctx context.Context, department model.UpdateDepartmentInfo) (model.Department, error) {
	updatedDepartment, err := a.Update(ctx, department)
	if err != nil {
		return model.Department{}, err
	}

	return updatedDepartment, nil
}
func (a *API) Delete(ctx context.Context, id model.DepartmentID, params model.DeleteDepartmentParams) error {
	err := a.Delete(ctx, id, params)
	if err != nil {
		return err
	}

	return nil
}
