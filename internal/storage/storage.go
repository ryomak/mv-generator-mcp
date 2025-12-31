package storage

import (
	"context"

	"github.com/ryomak/mv-generator-mcp/internal/domain"
)

type Storage interface {
	ProjectRepository
	AssetStorage
}

type ProjectRepository interface {
	SaveProject(ctx context.Context, project *domain.Project) error
	GetProject(ctx context.Context, id string) (*domain.Project, error)
	ListProjects(ctx context.Context, filter ProjectFilter) ([]*domain.Project, error)
	DeleteProject(ctx context.Context, id string) error
}

type AssetStorage interface {
	SaveImage(ctx context.Context, projectID, cutID string, data []byte, filename string) (string, error)
	SaveVideo(ctx context.Context, projectID, cutID string, data []byte, filename string) (string, error)
	SaveCharacterImage(ctx context.Context, projectID, characterID string, data []byte, filename string) (string, error)
	GetFile(ctx context.Context, path string) ([]byte, error)
	DeleteFile(ctx context.Context, path string) error
	CopyFile(ctx context.Context, src, dst string) error
}

type ProjectFilter struct {
	Status string
	Limit  int
}
