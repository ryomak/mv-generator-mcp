package veo

import (
	"time"
)

type Config struct {
	ProjectID string
	Location  string
	Model     string
}

type GenerateVideoRequest struct {
	Prompt          string
	Image           []byte
	ImageMIMEType   string
	DurationSeconds int32
	AspectRatio     string
	Resolution      string
	GenerateAudio   bool
	NegativePrompt  string
	Seed            *uint32
}

type GenerateVideoResult struct {
	VideoURL   string
	VideoBytes []byte
	Duration   time.Duration
}

type VideoOption func(*GenerateVideoRequest)

func WithDuration(seconds int32) VideoOption {
	return func(r *GenerateVideoRequest) {
		r.DurationSeconds = seconds
	}
}

func WithResolution(resolution string) VideoOption {
	return func(r *GenerateVideoRequest) {
		r.Resolution = resolution
	}
}

func WithAspectRatio(ratio string) VideoOption {
	return func(r *GenerateVideoRequest) {
		r.AspectRatio = ratio
	}
}

func WithAudio(enable bool) VideoOption {
	return func(r *GenerateVideoRequest) {
		r.GenerateAudio = enable
	}
}

func WithNegativePrompt(prompt string) VideoOption {
	return func(r *GenerateVideoRequest) {
		r.NegativePrompt = prompt
	}
}

func WithSeed(seed uint32) VideoOption {
	return func(r *GenerateVideoRequest) {
		r.Seed = &seed
	}
}
