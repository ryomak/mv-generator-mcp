package domain

import (
	"time"
)

type Project struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	MusicInfo   *MusicInfo      `json:"music_info,omitempty"`
	Storyboard  *Storyboard     `json:"storyboard,omitempty"`
	Characters  []Character     `json:"characters,omitempty"`
	Settings    ProjectSettings `json:"settings"`
	Status      ProjectStatus   `json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type MusicInfo struct {
	FilePath string        `json:"file_path"`
	Title    string        `json:"title"`
	Artist   string        `json:"artist"`
	Duration time.Duration `json:"duration"`
	BPM      float64       `json:"bpm"`
	Sections []Section     `json:"sections"`
	Lyrics   string        `json:"lyrics,omitempty"`
}

type Section struct {
	Name          string        `json:"name"`
	StartTime     time.Duration `json:"start_time"`
	EndTime       time.Duration `json:"end_time"`
	Mood          string        `json:"mood,omitempty"`
	LyricsExcerpt string        `json:"lyrics_excerpt,omitempty"`
	SuggestedCuts int           `json:"suggested_cuts,omitempty"`
}

type ProjectSettings struct {
	DefaultResolution  string       `json:"default_resolution"`
	DefaultAspectRatio string       `json:"default_aspect_ratio"`
	VisualStyle        *VisualStyle `json:"visual_style,omitempty"`
}

type ProjectStatus string

const (
	ProjectStatusDraft      ProjectStatus = "draft"
	ProjectStatusInProgress ProjectStatus = "in_progress"
	ProjectStatusCompleted  ProjectStatus = "completed"
)

func NewProject(id, name string, settings ProjectSettings) *Project {
	now := time.Now()
	return &Project{
		ID:          id,
		Name:        name,
		Settings:    settings,
		Status:      ProjectStatusDraft,
		Characters:  []Character{},
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func (p *Project) SetMusicInfo(info *MusicInfo) {
	p.MusicInfo = info
	p.UpdatedAt = time.Now()
}

func (p *Project) SetStoryboard(sb *Storyboard) {
	p.Storyboard = sb
	p.Status = ProjectStatusInProgress
	p.UpdatedAt = time.Now()
}

func (p *Project) AddCharacter(c Character) {
	p.Characters = append(p.Characters, c)
	p.UpdatedAt = time.Now()
}

func (p *Project) GetCharacter(id string) *Character {
	for i := range p.Characters {
		if p.Characters[i].ID == id {
			return &p.Characters[i]
		}
	}
	return nil
}
