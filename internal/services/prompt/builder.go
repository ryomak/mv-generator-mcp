package prompt

import (
	"strings"

	"github.com/ryomak/mv-generator-mcp/internal/domain"
)

type Builder struct {
	templates map[string]Template
}

type Template struct {
	Name       string
	BasePrompt string
	StyleHints []string
	Quality    []string
	Negative   []string
}

var GenreTemplates = map[string]Template{
	"cinematic": {
		Name:       "Cinematic",
		BasePrompt: "cinematic shot, professional filmmaking",
		StyleHints: []string{"dramatic lighting", "depth of field", "film grain"},
		Quality:    []string{"8K resolution", "HDR", "photorealistic"},
		Negative:   []string{"amateur", "blurry", "overexposed"},
	},
	"anime": {
		Name:       "Anime Style",
		BasePrompt: "anime style animation, japanese animation",
		StyleHints: []string{"vibrant colors", "cel shading", "expressive"},
		Quality:    []string{"high quality anime", "detailed background"},
		Negative:   []string{"3D render", "realistic", "western cartoon"},
	},
	"abstract": {
		Name:       "Abstract Visual",
		BasePrompt: "abstract art, motion graphics",
		StyleHints: []string{"geometric shapes", "fluid motion", "color gradients"},
		Quality:    []string{"smooth animation", "visual rhythm"},
		Negative:   []string{"realistic", "figurative", "static"},
	},
	"retro": {
		Name:       "Retro/Vintage",
		BasePrompt: "retro aesthetic, vintage style",
		StyleHints: []string{"VHS effect", "80s neon", "synthwave"},
		Quality:    []string{"nostalgic feel", "period accurate"},
		Negative:   []string{"modern", "clean", "minimalist"},
	},
	"cyberpunk": {
		Name:       "Cyberpunk",
		BasePrompt: "cyberpunk aesthetic, futuristic",
		StyleHints: []string{"neon lights", "rain-soaked streets", "holographic displays"},
		Quality:    []string{"high contrast", "detailed technology"},
		Negative:   []string{"natural", "pastoral", "bright daylight"},
	},
	"fantasy": {
		Name:       "Fantasy",
		BasePrompt: "fantasy art, magical atmosphere",
		StyleHints: []string{"ethereal lighting", "mystical elements", "rich colors"},
		Quality:    []string{"detailed illustration", "epic composition"},
		Negative:   []string{"modern", "urban", "mundane"},
	},
}

var DefaultNegativePrompts = map[string][]string{
	"general": {
		"blurry", "low quality", "pixelated", "artifacts",
		"distorted", "deformed", "ugly", "amateur",
	},
	"character": {
		"extra limbs", "missing limbs", "disfigured face",
		"asymmetrical eyes", "bad anatomy", "unnatural pose",
	},
	"video": {
		"flickering", "frame drops", "inconsistent lighting",
		"sudden jumps", "temporal artifacts",
	},
}

var CameraMotionPrompts = map[string]string{
	"pan_left":   "camera panning left smoothly",
	"pan_right":  "camera panning right smoothly",
	"zoom_in":    "camera slowly zooming in",
	"zoom_out":   "camera slowly zooming out",
	"tilt_up":    "camera tilting upward",
	"tilt_down":  "camera tilting downward",
	"dolly":      "dolly camera movement forward",
	"static":     "static camera shot",
	"tracking":   "tracking camera following subject",
	"crane":      "crane shot moving vertically",
	"handheld":   "handheld camera slight movement",
	"orbit":      "camera orbiting around subject",
}

var MoodAtmosphere = map[string]string{
	"happy":     "bright, warm lighting, vibrant colors, joyful atmosphere",
	"sad":       "blue tones, soft shadows, melancholic atmosphere, rain",
	"energetic": "dynamic lighting, bold colors, high contrast, movement",
	"romantic":  "soft pink hues, golden hour lighting, dreamy bokeh",
	"dark":      "low key lighting, deep shadows, noir style, mysterious",
	"peaceful":  "natural light, pastel colors, serene landscape",
	"epic":      "dramatic sky, sweeping vistas, intense atmosphere",
	"dreamy":    "soft focus, ethereal glow, pastel tones, hazy atmosphere",
}

func NewBuilder() *Builder {
	return &Builder{
		templates: GenreTemplates,
	}
}

// Build constructs a final prompt by combining base prompt with visual style
func (b *Builder) Build(cut *domain.Cut, style *domain.VisualStyle) string {
	if cut == nil || cut.BasePrompt == "" {
		return ""
	}

	parts := []string{cut.BasePrompt}

	// Add visual style prompt
	if style != nil {
		stylePrompt := style.ToPrompt()
		if stylePrompt != "" {
			parts = append(parts, stylePrompt)
		}

		// Add template-based enhancements if style preset matches
		if style.StylePreset != "" {
			if template, ok := b.templates[style.StylePreset]; ok {
				parts = append(parts, template.StyleHints...)
				parts = append(parts, template.Quality...)
			}
		}
	}

	// Add camera motion if specified
	if cut.CameraMotion.Type != "" {
		motionPrompt := b.formatCameraMotion(cut.CameraMotion)
		if motionPrompt != "" {
			parts = append(parts, motionPrompt)
		}
	}

	return strings.Join(parts, ", ")
}

// BuildLegacy is for backward compatibility with string-based style
func (b *Builder) BuildLegacy(cut *domain.Cut, stylePreset string) string {
	if cut == nil || cut.BasePrompt == "" {
		return ""
	}

	// Convert string preset to VisualStyle
	var style *domain.VisualStyle
	if stylePreset != "" {
		style = &domain.VisualStyle{StylePreset: stylePreset}
	}

	return b.Build(cut, style)
}

// BuildWithCharacters constructs a prompt with character information
func (b *Builder) BuildWithCharacters(cut *domain.Cut, style *domain.VisualStyle, characters []*domain.Character, expressions map[string]domain.ExpressionPreset) string {
	basePrompt := b.Build(cut, style)

	if len(characters) == 0 {
		return basePrompt
	}

	characterParts := []string{}
	for _, char := range characters {
		expr := domain.ExpressionNeutral
		if e, ok := expressions[char.ID]; ok {
			expr = e
		}
		charPrompt := char.GetPromptWithExpression(expr)
		if charPrompt != "" {
			characterParts = append(characterParts, charPrompt)
		}
	}

	if len(characterParts) > 0 {
		return basePrompt + ", " + strings.Join(characterParts, ", ")
	}

	return basePrompt
}

// BuildWithCharactersLegacy is for backward compatibility
func (b *Builder) BuildWithCharactersLegacy(cut *domain.Cut, stylePreset string, characters []*domain.Character, expressions map[string]domain.ExpressionPreset) string {
	var style *domain.VisualStyle
	if stylePreset != "" {
		style = &domain.VisualStyle{StylePreset: stylePreset}
	}
	return b.BuildWithCharacters(cut, style, characters, expressions)
}

func (b *Builder) formatCameraMotion(cm domain.CameraMotion) string {
	motion, ok := CameraMotionPrompts[cm.Type]
	if !ok {
		motion = CameraMotionPrompts["static"]
	}

	switch cm.Speed {
	case "slow":
		motion = "very slow " + motion
	case "fast":
		motion = "dynamic fast " + motion
	}

	return motion
}

// GetNegativePrompt returns negative prompt based on style
func (b *Builder) GetNegativePrompt(style *domain.VisualStyle, includeCharacter bool) string {
	// Currently disabled to avoid RAI filter issues
	// Can be enabled later with proper negative prompts
	return ""
}

// GetNegativePromptLegacy is for backward compatibility
func (b *Builder) GetNegativePromptLegacy(stylePreset string, includeCharacter bool) string {
	var style *domain.VisualStyle
	if stylePreset != "" {
		style = &domain.VisualStyle{StylePreset: stylePreset}
	}
	return b.GetNegativePrompt(style, includeCharacter)
}

func (b *Builder) GetMoodAtmosphere(mood string) string {
	if atm, ok := MoodAtmosphere[mood]; ok {
		return atm
	}
	return ""
}

func (b *Builder) EnhancePromptWithMood(prompt, mood string) string {
	atm := b.GetMoodAtmosphere(mood)
	if atm == "" {
		return prompt
	}
	return prompt + ", " + atm
}

func (b *Builder) GetAvailableStyles() []string {
	styles := make([]string, 0, len(b.templates))
	for style := range b.templates {
		styles = append(styles, style)
	}
	return styles
}

func (b *Builder) GetStyleDescription(style string) string {
	if template, ok := b.templates[style]; ok {
		return template.Name + ": " + template.BasePrompt
	}
	return ""
}
