package domain

import (
	"fmt"
	"strings"
	"time"
)

type Character struct {
	ID              string              `json:"id"`
	Name            string              `json:"name"`
	FaceImagePath   string              `json:"face_image_path"`
	Description     string              `json:"description,omitempty"`
	Role            CharacterRole       `json:"role"`
	StyleAttributes CharacterAttributes `json:"style_attributes,omitempty"`
	GeneratedPrompt string              `json:"generated_prompt,omitempty"`
	AssignedCuts    []string            `json:"assigned_cuts,omitempty"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
}

type CharacterRole string

const (
	CharacterRoleProtagonist CharacterRole = "protagonist"
	CharacterRoleSupporting  CharacterRole = "supporting"
	CharacterRoleBackground  CharacterRole = "background"
)

type CharacterAttributes struct {
	HairColor              string   `json:"hair_color,omitempty"`
	HairLength             string   `json:"hair_length,omitempty"`
	HairStyle              string   `json:"hair_style,omitempty"`
	EyeColor               string   `json:"eye_color,omitempty"`
	EyeShape               string   `json:"eye_shape,omitempty"`
	SkinTone               string   `json:"skin_tone,omitempty"`
	FaceShape              string   `json:"face_shape,omitempty"`
	BodyType               string   `json:"body_type,omitempty"`
	Height                 string   `json:"height,omitempty"`
	AgeAppearance          string   `json:"age_appearance,omitempty"`
	ClothingStyle          string   `json:"clothing_style,omitempty"`
	DistinguishingFeatures []string `json:"distinguishing_features,omitempty"`
	Accessories            []string `json:"accessories,omitempty"`
}

type ExpressionPreset string

const (
	ExpressionNeutral    ExpressionPreset = "neutral"
	ExpressionHappy      ExpressionPreset = "happy"
	ExpressionSad        ExpressionPreset = "sad"
	ExpressionAngry      ExpressionPreset = "angry"
	ExpressionSurprised  ExpressionPreset = "surprised"
	ExpressionThoughtful ExpressionPreset = "thoughtful"
	ExpressionDetermined ExpressionPreset = "determined"
	ExpressionPlayful    ExpressionPreset = "playful"
)

var ExpressionPrompts = map[ExpressionPreset]string{
	ExpressionNeutral:    "calm neutral expression",
	ExpressionHappy:      "bright smile, joyful expression, eyes sparkling",
	ExpressionSad:        "melancholic expression, slight frown, teary eyes",
	ExpressionAngry:      "fierce expression, furrowed brows, intense gaze",
	ExpressionSurprised:  "wide eyes, open mouth, shocked expression",
	ExpressionThoughtful: "pensive look, gazing into distance, contemplative",
	ExpressionDetermined: "resolute expression, confident gaze, firm jaw",
	ExpressionPlayful:    "mischievous smile, winking, playful demeanor",
}

func NewCharacter(id, name, faceImagePath string, role CharacterRole) *Character {
	now := time.Now()
	return &Character{
		ID:            id,
		Name:          name,
		FaceImagePath: faceImagePath,
		Role:          role,
		AssignedCuts:  []string{},
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

func (c *Character) GeneratePrompt() string {
	parts := []string{}

	if c.StyleAttributes.AgeAppearance != "" {
		parts = append(parts, c.StyleAttributes.AgeAppearance)
	}

	if c.StyleAttributes.HairColor != "" || c.StyleAttributes.HairStyle != "" || c.StyleAttributes.HairLength != "" {
		hairParts := []string{}
		if c.StyleAttributes.HairLength != "" {
			hairParts = append(hairParts, c.StyleAttributes.HairLength)
		}
		if c.StyleAttributes.HairStyle != "" {
			hairParts = append(hairParts, c.StyleAttributes.HairStyle)
		}
		if c.StyleAttributes.HairColor != "" {
			hairParts = append(hairParts, c.StyleAttributes.HairColor)
		}
		if len(hairParts) > 0 {
			parts = append(parts, strings.Join(hairParts, " ")+" hair")
		}
	}

	if c.StyleAttributes.EyeColor != "" {
		parts = append(parts, c.StyleAttributes.EyeColor+" eyes")
	}

	if c.StyleAttributes.SkinTone != "" {
		parts = append(parts, c.StyleAttributes.SkinTone+" skin")
	}

	if c.StyleAttributes.FaceShape != "" {
		parts = append(parts, c.StyleAttributes.FaceShape+" face")
	}

	if c.StyleAttributes.ClothingStyle != "" {
		parts = append(parts, "wearing "+c.StyleAttributes.ClothingStyle)
	}

	for _, feature := range c.StyleAttributes.DistinguishingFeatures {
		parts = append(parts, feature)
	}

	c.GeneratedPrompt = strings.Join(parts, ", ")
	c.UpdatedAt = time.Now()
	return c.GeneratedPrompt
}

func (c *Character) GetPromptWithExpression(expression ExpressionPreset) string {
	basePrompt := c.GeneratedPrompt
	if basePrompt == "" {
		basePrompt = c.GeneratePrompt()
	}

	exprPrompt, ok := ExpressionPrompts[expression]
	if !ok {
		exprPrompt = ExpressionPrompts[ExpressionNeutral]
	}

	return fmt.Sprintf("%s, %s", basePrompt, exprPrompt)
}

func (c *Character) AssignToCut(cutID string) {
	for _, id := range c.AssignedCuts {
		if id == cutID {
			return
		}
	}
	c.AssignedCuts = append(c.AssignedCuts, cutID)
	c.UpdatedAt = time.Now()
}

func (c *Character) UnassignFromCut(cutID string) {
	for i, id := range c.AssignedCuts {
		if id == cutID {
			c.AssignedCuts = append(c.AssignedCuts[:i], c.AssignedCuts[i+1:]...)
			c.UpdatedAt = time.Now()
			return
		}
	}
}
