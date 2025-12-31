package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/ryomak/mv-generator-mcp/internal/domain"
	"github.com/ryomak/mv-generator-mcp/internal/errors"
)

type LocalStorage struct {
	basePath string
	mu       sync.RWMutex
}

func NewLocalStorage(basePath string) (*LocalStorage, error) {
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, errors.Wrap(errors.ErrStorageError, "failed to create base directory", err)
	}

	projectsDir := filepath.Join(basePath, "projects")
	if err := os.MkdirAll(projectsDir, 0755); err != nil {
		return nil, errors.Wrap(errors.ErrStorageError, "failed to create projects directory", err)
	}

	return &LocalStorage{
		basePath: basePath,
	}, nil
}

func (s *LocalStorage) projectPath(id string) string {
	return filepath.Join(s.basePath, "projects", id)
}

func (s *LocalStorage) projectFilePath(id string) string {
	return filepath.Join(s.projectPath(id), "project.json")
}

func (s *LocalStorage) SaveProject(ctx context.Context, project *domain.Project) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	projectDir := s.projectPath(project.ID)
	if err := os.MkdirAll(projectDir, 0755); err != nil {
		return errors.Wrap(errors.ErrStorageError, "failed to create project directory", err)
	}

	data, err := json.MarshalIndent(project, "", "  ")
	if err != nil {
		return errors.Wrap(errors.ErrStorageError, "failed to marshal project", err)
	}

	if err := os.WriteFile(s.projectFilePath(project.ID), data, 0644); err != nil {
		return errors.Wrap(errors.ErrStorageError, "failed to write project file", err)
	}

	return nil
}

func (s *LocalStorage) GetProject(ctx context.Context, id string) (*domain.Project, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, err := os.ReadFile(s.projectFilePath(id))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errors.ProjectNotFound(id)
		}
		return nil, errors.Wrap(errors.ErrStorageError, "failed to read project file", err)
	}

	var project domain.Project
	if err := json.Unmarshal(data, &project); err != nil {
		return nil, errors.Wrap(errors.ErrStorageError, "failed to unmarshal project", err)
	}

	return &project, nil
}

func (s *LocalStorage) ListProjects(ctx context.Context, filter ProjectFilter) ([]*domain.Project, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	projectsDir := filepath.Join(s.basePath, "projects")
	entries, err := os.ReadDir(projectsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []*domain.Project{}, nil
		}
		return nil, errors.Wrap(errors.ErrStorageError, "failed to read projects directory", err)
	}

	var projects []*domain.Project
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		projectFile := filepath.Join(projectsDir, entry.Name(), "project.json")
		data, err := os.ReadFile(projectFile)
		if err != nil {
			continue
		}

		var project domain.Project
		if err := json.Unmarshal(data, &project); err != nil {
			continue
		}

		if filter.Status != "" && filter.Status != "all" && string(project.Status) != filter.Status {
			continue
		}

		projects = append(projects, &project)

		if filter.Limit > 0 && len(projects) >= filter.Limit {
			break
		}
	}

	return projects, nil
}

func (s *LocalStorage) DeleteProject(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	projectDir := s.projectPath(id)
	if _, err := os.Stat(projectDir); os.IsNotExist(err) {
		return errors.ProjectNotFound(id)
	}

	if err := os.RemoveAll(projectDir); err != nil {
		return errors.Wrap(errors.ErrStorageError, "failed to delete project", err)
	}

	return nil
}

func (s *LocalStorage) SaveImage(ctx context.Context, projectID, cutID string, data []byte, filename string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	dir := filepath.Join(s.projectPath(projectID), "cuts", cutID, "images")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", errors.Wrap(errors.ErrStorageError, "failed to create images directory", err)
	}

	path := filepath.Join(dir, filename)
	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", errors.Wrap(errors.ErrStorageError, "failed to write image file", err)
	}

	return path, nil
}

func (s *LocalStorage) SaveVideo(ctx context.Context, projectID, cutID string, data []byte, filename string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	dir := filepath.Join(s.projectPath(projectID), "cuts", cutID, "video")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", errors.Wrap(errors.ErrStorageError, "failed to create video directory", err)
	}

	path := filepath.Join(dir, filename)
	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", errors.Wrap(errors.ErrStorageError, "failed to write video file", err)
	}

	return path, nil
}

func (s *LocalStorage) SaveCharacterImage(ctx context.Context, projectID, characterID string, data []byte, filename string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	dir := filepath.Join(s.projectPath(projectID), "characters")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", errors.Wrap(errors.ErrStorageError, "failed to create characters directory", err)
	}

	ext := filepath.Ext(filename)
	if ext == "" {
		ext = ".png"
	}
	path := filepath.Join(dir, fmt.Sprintf("%s_face%s", characterID, ext))
	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", errors.Wrap(errors.ErrStorageError, "failed to write character image file", err)
	}

	return path, nil
}

func (s *LocalStorage) GetFile(ctx context.Context, path string) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !strings.HasPrefix(path, s.basePath) {
		path = filepath.Join(s.basePath, path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errors.FileNotFound(path)
		}
		return nil, errors.Wrap(errors.ErrStorageError, "failed to read file", err)
	}

	return data, nil
}

func (s *LocalStorage) DeleteFile(ctx context.Context, path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !strings.HasPrefix(path, s.basePath) {
		path = filepath.Join(s.basePath, path)
	}

	if err := os.Remove(path); err != nil {
		if os.IsNotExist(err) {
			return errors.FileNotFound(path)
		}
		return errors.Wrap(errors.ErrStorageError, "failed to delete file", err)
	}

	return nil
}

func (s *LocalStorage) CopyFile(ctx context.Context, src, dst string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	srcFile, err := os.Open(src)
	if err != nil {
		if os.IsNotExist(err) {
			return errors.FileNotFound(src)
		}
		return errors.Wrap(errors.ErrStorageError, "failed to open source file", err)
	}
	defer srcFile.Close()

	dstDir := filepath.Dir(dst)
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return errors.Wrap(errors.ErrStorageError, "failed to create destination directory", err)
	}

	dstFile, err := os.Create(dst)
	if err != nil {
		return errors.Wrap(errors.ErrStorageError, "failed to create destination file", err)
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return errors.Wrap(errors.ErrStorageError, "failed to copy file", err)
	}

	return nil
}

func (s *LocalStorage) GetProjectDir(projectID string) string {
	return s.projectPath(projectID)
}

func (s *LocalStorage) GetCutDir(projectID, cutID string) string {
	return filepath.Join(s.projectPath(projectID), "cuts", cutID)
}
