package projectrepo

import (
	"context"
	"strings"

	"blink-backend/internal/entity"
)

// CreateData contains the parameters for creating a project
type CreateData struct {
	Name string
	Slug string
}

// Create inserts a new project into the database
func (r *Repository) Create(ctx context.Context, data CreateData) (*entity.Project, error) {
	project := entity.Project{
		ID:     entity.NewProjectID(),
		Name:   data.Name,
		Slug:   data.Slug,
		Status: entity.ProjectStatusActive,
	}

	conn := r.GetConn(ctx)
	_, err := conn.NamedExecContext(ctx, SQL_CREATE, project)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") ||
			strings.Contains(err.Error(), "unique constraint") {
			return nil, ErrProjectAlreadyExists
		}
		return nil, err
	}

	return &project, nil
}
