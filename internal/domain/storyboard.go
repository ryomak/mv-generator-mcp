package domain

import (
	"time"
)

type Storyboard struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	Cuts      []Cut     `json:"cuts"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Cut struct {
	ID             string        `json:"id"`
	Index          int           `json:"index"`
	StartTime      time.Duration `json:"start_time"`
	EndTime        time.Duration `json:"end_time"`
	Duration       time.Duration `json:"duration"`
	BasePrompt     string        `json:"base_prompt"`
	StylePrompt    string        `json:"style_prompt,omitempty"`
	FinalPrompt    string        `json:"final_prompt"`
	NegativePrompt string        `json:"negative_prompt,omitempty"`
	CameraMotion   CameraMotion  `json:"camera_motion,omitempty"`
	ImageAssets    []ImageAsset  `json:"image_assets,omitempty"`
	VideoAsset     *VideoAsset   `json:"video_asset,omitempty"`
	Status         CutStatus     `json:"status"`
	SectionName    string        `json:"section_name,omitempty"`
	Lyrics         string        `json:"lyrics,omitempty"`
	CharacterIDs   []string      `json:"character_ids,omitempty"`
}

type CameraMotion struct {
	Type      string  `json:"type"`
	Speed     string  `json:"speed"`
	Intensity float64 `json:"intensity"`
}

type ImageAsset struct {
	ID             string    `json:"id"`
	LocalPath      string    `json:"local_path"`
	URL            string    `json:"url,omitempty"`
	ThumbnailPath  string    `json:"thumbnail_path,omitempty"`
	PromptUsed     string    `json:"prompt_used,omitempty"`
	IsSelected     bool      `json:"is_selected"`
	IsUserProvided bool      `json:"is_user_provided"`
	GeneratedAt    time.Time `json:"generated_at"`
}

type VideoAsset struct {
	ID          string        `json:"id"`
	LocalPath   string        `json:"local_path"`
	URL         string        `json:"url,omitempty"`
	Duration    time.Duration `json:"duration"`
	Resolution  string        `json:"resolution"`
	IsApproved  bool          `json:"is_approved"`
	GeneratedAt time.Time     `json:"generated_at"`
	Version     int           `json:"version"`
}

type CutStatus string

const (
	CutStatusPending         CutStatus = "pending"
	CutStatusImageGenerating CutStatus = "image_generating"
	CutStatusImageReady      CutStatus = "image_ready"
	CutStatusImageApproved   CutStatus = "image_approved"
	CutStatusVideoGenerating CutStatus = "video_generating"
	CutStatusVideoReady      CutStatus = "video_ready"
	CutStatusVideoApproved   CutStatus = "video_approved"
	CutStatusCompleted       CutStatus = "completed"
)

func NewStoryboard(id, projectID string) *Storyboard {
	now := time.Now()
	return &Storyboard{
		ID:        id,
		ProjectID: projectID,
		Cuts:      []Cut{},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func (sb *Storyboard) AddCut(cut Cut) {
	cut.Index = len(sb.Cuts)
	sb.Cuts = append(sb.Cuts, cut)
	sb.UpdatedAt = time.Now()
}

func (sb *Storyboard) GetCut(id string) *Cut {
	for i := range sb.Cuts {
		if sb.Cuts[i].ID == id {
			return &sb.Cuts[i]
		}
	}
	return nil
}

func (sb *Storyboard) UpdateCut(cut Cut) bool {
	for i := range sb.Cuts {
		if sb.Cuts[i].ID == cut.ID {
			sb.Cuts[i] = cut
			sb.UpdatedAt = time.Now()
			return true
		}
	}
	return false
}

func (sb *Storyboard) RemoveCut(id string) bool {
	for i := range sb.Cuts {
		if sb.Cuts[i].ID == id {
			sb.Cuts = append(sb.Cuts[:i], sb.Cuts[i+1:]...)
			for j := i; j < len(sb.Cuts); j++ {
				sb.Cuts[j].Index = j
			}
			sb.UpdatedAt = time.Now()
			return true
		}
	}
	return false
}

func (sb *Storyboard) ReorderCuts(cutIDs []string) bool {
	if len(cutIDs) != len(sb.Cuts) {
		return false
	}

	newCuts := make([]Cut, len(cutIDs))
	for i, id := range cutIDs {
		cut := sb.GetCut(id)
		if cut == nil {
			return false
		}
		newCuts[i] = *cut
		newCuts[i].Index = i
	}

	sb.Cuts = newCuts
	sb.UpdatedAt = time.Now()
	return true
}

// MoveCut moves a cut to a new index position
// newIndex should be 0-based. Returns false if cutID not found or newIndex is out of range.
func (sb *Storyboard) MoveCut(cutID string, newIndex int) bool {
	if newIndex < 0 || newIndex >= len(sb.Cuts) {
		return false
	}

	// Find current index
	currentIndex := -1
	for i := range sb.Cuts {
		if sb.Cuts[i].ID == cutID {
			currentIndex = i
			break
		}
	}

	if currentIndex == -1 {
		return false
	}

	if currentIndex == newIndex {
		return true // No change needed
	}

	// Remove cut from current position
	cut := sb.Cuts[currentIndex]
	sb.Cuts = append(sb.Cuts[:currentIndex], sb.Cuts[currentIndex+1:]...)

	// Insert at new position
	sb.Cuts = append(sb.Cuts[:newIndex], append([]Cut{cut}, sb.Cuts[newIndex:]...)...)

	// Update all indices
	for i := range sb.Cuts {
		sb.Cuts[i].Index = i
	}

	sb.UpdatedAt = time.Now()
	return true
}

// SwapCuts swaps the positions of two cuts
func (sb *Storyboard) SwapCuts(cutID1, cutID2 string) bool {
	idx1, idx2 := -1, -1
	for i := range sb.Cuts {
		if sb.Cuts[i].ID == cutID1 {
			idx1 = i
		}
		if sb.Cuts[i].ID == cutID2 {
			idx2 = i
		}
	}

	if idx1 == -1 || idx2 == -1 {
		return false
	}

	// Swap
	sb.Cuts[idx1], sb.Cuts[idx2] = sb.Cuts[idx2], sb.Cuts[idx1]
	sb.Cuts[idx1].Index = idx1
	sb.Cuts[idx2].Index = idx2

	sb.UpdatedAt = time.Now()
	return true
}

func (sb *Storyboard) TotalDuration() time.Duration {
	var total time.Duration
	for _, cut := range sb.Cuts {
		total += cut.Duration
	}
	return total
}
