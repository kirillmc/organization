package employee

import (
	"context"
	"github.com/kirillmc/organization-server/internal/model"
)

type Repository interface {
	Create(ctx context.Context, employee model.CreateEmployeeInfo) (model.Employee, error)
}
