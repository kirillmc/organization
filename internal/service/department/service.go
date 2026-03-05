package department

import (
	"context"
	"github.com/kirillmc/organization-server/internal/model"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (c *Service) GetByID(ctx context.Context, id model.DepartmentID, params model.SearchParams) (model.Department, error) {
	department, err := c.GetByID(ctx, id, params)
	if err != nil {
		return model.Department{}, err
	}

	return department, nil
}
func (c *Service) Create(ctx context.Context, department model.CreateDepartmentInfo) (model.Department, error) {
	createdDepartment, err := c.Create(ctx, department)
	if err != nil {
		return model.Department{}, err
	}

	return createdDepartment, nil
}

// TODO: при update какую вложенность возвращать?
func (c *Service) Update(ctx context.Context, department model.UpdateDepartmentInfo) (model.Department, error) {
	updatedDepartment, err := c.Update(ctx, department)
	if err != nil {
		return model.Department{}, err
	}

	return updatedDepartment, nil
}
func (c *Service) Delete(ctx context.Context, id model.DepartmentID, params model.DeleteDepartmentParams) error {
	err := c.Delete(ctx, id, params)
	if err != nil {
		return err
	}

	return nil
}
