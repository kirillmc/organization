package department

import (
	"context"
	"github.com/kirillmc/organization-server/internal/model"
)

type Repository interface {
	GetByID(ctx context.Context, id model.DepartmentID, params model.SearchParams) (model.Department, error)
	Create(ctx context.Context, department model.CreateDepartmentInfo) (model.Department, error)
	//TODO: при update какую вложенность возвращать?
	Update(ctx context.Context, department model.UpdateDepartmentInfo) (model.Department, error)
	Delete(ctx context.Context, id model.DepartmentID, params model.DeleteDepartmentParams) error
}
