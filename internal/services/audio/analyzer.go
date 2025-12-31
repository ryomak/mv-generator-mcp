package audio

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/ryomak/mv-generator-mcp/internal/domain"
)

// Analyzer provides audio analysis functionality
type Analyzer struct{}

// NewAnalyzer creates a new audio analyzer
func NewAnalyzer() *Analyzer {
	return &Analyzer{}
}

// AnalysisResult contains the results of audio analysis
type AnalysisResult struct {
	Duration    time.Duration    `json:"duration"`
	BPM         float64          `json:"bpm"`
	Mood        string           `json:"mood"`
	Energy      float64          `json:"energy"`
	Sections    []domain.Section `json:"sections"`
	SampleRate  int              `json:"sample_rate"`
	Channels    int              `json:"channels"`
	BitRate     int              `json:"bit_rate"`
}

// FFProbeOutput represents the ffprobe JSON output structure
type FFProbeOutput struct {
	Format struct {
		Duration   string            `json:"duration"`
		BitRate    string            `json:"bit_rate"`
		Tags       map[string]string `json:"tags"`
	} `json:"format"`
	Streams []struct {
		SampleRate string `json:"sample_rate"`
		Channels   int    `json:"channels"`
	} `json:"streams"`
}

// Analyze analyzes an audio file and returns analysis results
func (a *Analyzer) Analyze(ctx context.Context, audioPath string) (*AnalysisResult, error) {
	// Get basic audio info using ffprobe
	info, err := a.getAudioInfo(ctx, audioPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get audio info: %w", err)
	}

	// Estimate BPM (simplified - in production, use a proper BPM detection library)
	bpm := a.estimateBPM(info.Duration)

	// Estimate mood based on audio characteristics
	mood, energy := a.estimateMood(info)

	// Generate sections based on duration
	sections := a.generateSections(info.Duration)

	return &AnalysisResult{
		Duration:   info.Duration,
		BPM:        bpm,
		Mood:       mood,
		Energy:     energy,
		Sections:   sections,
		SampleRate: info.SampleRate,
		Channels:   info.Channels,
		BitRate:    info.BitRate,
	}, nil
}

// AudioInfo contains basic audio file information
type AudioInfo struct {
	Duration   time.Duration
	SampleRate int
	Channels   int
	BitRate    int
	Tags       map[string]string
}

// getAudioInfo uses ffprobe to get audio file information
func (a *Analyzer) getAudioInfo(ctx context.Context, audioPath string) (*AudioInfo, error) {
	cmd := exec.CommandContext(ctx, "ffprobe",
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		audioPath,
	)

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ffprobe failed: %w", err)
	}

	var probeOutput FFProbeOutput
	if err := json.Unmarshal(output, &probeOutput); err != nil {
		return nil, fmt.Errorf("failed to parse ffprobe output: %w", err)
	}

	// Parse duration
	durationSec, _ := strconv.ParseFloat(probeOutput.Format.Duration, 64)
	duration := time.Duration(durationSec * float64(time.Second))

	// Parse bit rate
	bitRate, _ := strconv.Atoi(probeOutput.Format.BitRate)

	// Get stream info
	sampleRate := 44100
	channels := 2
	if len(probeOutput.Streams) > 0 {
		sr, _ := strconv.Atoi(probeOutput.Streams[0].SampleRate)
		if sr > 0 {
			sampleRate = sr
		}
		if probeOutput.Streams[0].Channels > 0 {
			channels = probeOutput.Streams[0].Channels
		}
	}

	return &AudioInfo{
		Duration:   duration,
		SampleRate: sampleRate,
		Channels:   channels,
		BitRate:    bitRate,
		Tags:       probeOutput.Format.Tags,
	}, nil
}

// estimateBPM provides a rough BPM estimate
// In production, use a proper BPM detection algorithm
func (a *Analyzer) estimateBPM(duration time.Duration) float64 {
	// Default to common BPM ranges based on typical music
	// This is a placeholder - real implementation would analyze audio
	return 120.0 // Common tempo
}

// estimateMood estimates the mood based on audio characteristics
func (a *Analyzer) estimateMood(info *AudioInfo) (string, float64) {
	// This is a simplified implementation
	// In production, use ML-based audio analysis or external APIs

	// Default to a neutral mood with medium energy
	mood := "neutral"
	energy := 0.5

	// Check tags for genre hints
	if info.Tags != nil {
		genre := strings.ToLower(info.Tags["genre"])
		switch {
		case strings.Contains(genre, "rock") || strings.Contains(genre, "metal"):
			mood = "energetic"
			energy = 0.8
		case strings.Contains(genre, "pop") || strings.Contains(genre, "dance"):
			mood = "happy"
			energy = 0.7
		case strings.Contains(genre, "jazz") || strings.Contains(genre, "blues"):
			mood = "calm"
			energy = 0.4
		case strings.Contains(genre, "classical"):
			mood = "peaceful"
			energy = 0.3
		case strings.Contains(genre, "hip") || strings.Contains(genre, "rap"):
			mood = "energetic"
			energy = 0.75
		case strings.Contains(genre, "electronic") || strings.Contains(genre, "edm"):
			mood = "intense"
			energy = 0.85
		case strings.Contains(genre, "ambient"):
			mood = "dreamy"
			energy = 0.25
		case strings.Contains(genre, "sad") || strings.Contains(genre, "ballad"):
			mood = "sad"
			energy = 0.3
		}
	}

	return mood, energy
}

// generateSections creates music sections based on duration
func (a *Analyzer) generateSections(duration time.Duration) []domain.Section {
	sections := []domain.Section{}

	totalSeconds := duration.Seconds()

	// Generate typical song structure
	// Intro (10%), Verse 1 (15%), Chorus 1 (15%), Verse 2 (15%), Chorus 2 (15%), Bridge (10%), Outro (20%)

	type sectionDef struct {
		name       string
		percentage float64
		mood       string
	}

	structure := []sectionDef{
		{"intro", 0.10, "peaceful"},
		{"verse1", 0.15, "neutral"},
		{"chorus1", 0.15, "energetic"},
		{"verse2", 0.15, "neutral"},
		{"chorus2", 0.15, "energetic"},
		{"bridge", 0.10, "calm"},
		{"outro", 0.20, "peaceful"},
	}

	var currentTime time.Duration

	for _, def := range structure {
		sectionDuration := time.Duration(totalSeconds * def.percentage * float64(time.Second))
		endTime := currentTime + sectionDuration

		if endTime > duration {
			endTime = duration
		}

		section := domain.Section{
			Name:      def.name,
			StartTime: currentTime,
			EndTime:   endTime,
			Mood:      def.mood,
		}

		sections = append(sections, section)
		currentTime = endTime

		if currentTime >= duration {
			break
		}
	}

	return sections
}

// SuggestVisualStyle suggests a visual style based on audio analysis
func (a *Analyzer) SuggestVisualStyle(result *AnalysisResult) *domain.VisualStyle {
	return domain.SuggestVisualStyleFromMood(result.Mood)
}

// GetBeatInterval returns the interval between beats based on BPM
func (a *Analyzer) GetBeatInterval(bpm float64) time.Duration {
	if bpm <= 0 {
		bpm = 120 // Default
	}
	return time.Duration(60.0/bpm * float64(time.Second))
}

// CheckFFmpegAvailable checks if ffmpeg and ffprobe are available
func CheckFFmpegAvailable() error {
	if _, err := exec.LookPath("ffprobe"); err != nil {
		return fmt.Errorf("ffprobe not found: %w", err)
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return fmt.Errorf("ffmpeg not found: %w", err)
	}
	return nil
}
