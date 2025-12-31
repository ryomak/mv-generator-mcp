package domain

import (
	"fmt"
	"strings"
)

// VisualStyle defines the visual style settings for the entire MV project
type VisualStyle struct {
	// Basic style
	StylePreset string `json:"style_preset"` // cinematic, anime, abstract, cyberpunk, fantasy, retro
	SubStyle    string `json:"sub_style"`    // noir, pastel, neon, etc.

	// Color settings
	ColorMood    string        `json:"color_mood"`              // warm, cool, neutral
	ColorPalette *ColorPalette `json:"color_palette,omitempty"` // Detailed color palette

	// Lighting
	LightingStyle string `json:"lighting_style"` // natural, dramatic, soft, hard
	TimeOfDay     string `json:"time_of_day"`    // dawn, day, golden_hour, dusk, night

	// Texture and detail
	TextureStyle string `json:"texture_style"` // smooth, grainy, painted
	DetailLevel  string `json:"detail_level"`  // minimal, medium, high

	// Atmosphere
	Atmosphere string `json:"atmosphere"` // dreamy, gritty, clean, vintage, ethereal
}

// ColorPalette defines the color scheme for the MV
type ColorPalette struct {
	PrimaryColor string `json:"primary_color"` // HEX color code
	AccentColor  string `json:"accent_color"`  // HEX color code
	Harmony      string `json:"harmony"`       // complementary, analogous, triadic
}

// ToPrompt generates a prompt modifier string from the visual style
func (v *VisualStyle) ToPrompt() string {
	if v == nil {
		return ""
	}

	parts := []string{}

	// Style preset
	if v.StylePreset != "" {
		stylePrompt := stylePresetToPrompt(v.StylePreset)
		if stylePrompt != "" {
			parts = append(parts, stylePrompt)
		}
	}

	// Sub style
	if v.SubStyle != "" {
		subStylePrompt := subStyleToPrompt(v.SubStyle)
		if subStylePrompt != "" {
			parts = append(parts, subStylePrompt)
		}
	}

	// Color mood
	if v.ColorMood != "" {
		colorPrompt := colorMoodToPrompt(v.ColorMood)
		if colorPrompt != "" {
			parts = append(parts, colorPrompt)
		}
	}

	// Color palette
	if v.ColorPalette != nil {
		palettePrompt := v.ColorPalette.ToPrompt()
		if palettePrompt != "" {
			parts = append(parts, palettePrompt)
		}
	}

	// Lighting
	if v.LightingStyle != "" {
		lightingPrompt := lightingStyleToPrompt(v.LightingStyle)
		if lightingPrompt != "" {
			parts = append(parts, lightingPrompt)
		}
	}

	// Time of day
	if v.TimeOfDay != "" {
		timePrompt := timeOfDayToPrompt(v.TimeOfDay)
		if timePrompt != "" {
			parts = append(parts, timePrompt)
		}
	}

	// Texture
	if v.TextureStyle != "" {
		texturePrompt := textureStyleToPrompt(v.TextureStyle)
		if texturePrompt != "" {
			parts = append(parts, texturePrompt)
		}
	}

	// Detail level
	if v.DetailLevel != "" {
		detailPrompt := detailLevelToPrompt(v.DetailLevel)
		if detailPrompt != "" {
			parts = append(parts, detailPrompt)
		}
	}

	// Atmosphere
	if v.Atmosphere != "" {
		atmospherePrompt := atmosphereToPrompt(v.Atmosphere)
		if atmospherePrompt != "" {
			parts = append(parts, atmospherePrompt)
		}
	}

	return strings.Join(parts, ", ")
}

// ToPrompt generates a prompt modifier string from the color palette
func (p *ColorPalette) ToPrompt() string {
	if p == nil {
		return ""
	}

	parts := []string{}

	if p.PrimaryColor != "" {
		parts = append(parts, fmt.Sprintf("primary color %s", p.PrimaryColor))
	}

	if p.AccentColor != "" {
		parts = append(parts, fmt.Sprintf("accent color %s", p.AccentColor))
	}

	if p.Harmony != "" {
		parts = append(parts, fmt.Sprintf("%s color harmony", p.Harmony))
	}

	if len(parts) == 0 {
		return ""
	}

	return strings.Join(parts, ", ")
}

// Style preset mappings
var stylePresetPrompts = map[string]string{
	"cinematic": "cinematic shot, professional filmmaking, film quality",
	"anime":     "anime style, japanese animation aesthetic, vibrant colors",
	"abstract":  "abstract art, motion graphics, artistic composition",
	"cyberpunk": "cyberpunk aesthetic, futuristic, neon lights, high tech",
	"fantasy":   "fantasy art, magical atmosphere, ethereal lighting",
	"retro":     "retro aesthetic, vintage style, nostalgic feel",
}

func stylePresetToPrompt(preset string) string {
	if prompt, ok := stylePresetPrompts[preset]; ok {
		return prompt
	}
	return preset + " style"
}

// Sub style mappings
var subStylePrompts = map[string]string{
	"noir":    "film noir style, high contrast, dramatic shadows",
	"pastel":  "soft pastel colors, gentle tones, watercolor-like quality",
	"neon":    "neon lights, vibrant glow, electric colors",
	"minimal": "minimalist design, clean lines, simple composition",
	"gothic":  "gothic style, dark romantic, ornate details",
	"pop":     "pop art style, bold colors, graphic design elements",
}

func subStyleToPrompt(subStyle string) string {
	if prompt, ok := subStylePrompts[subStyle]; ok {
		return prompt
	}
	return subStyle + " style"
}

// Color mood mappings
var colorMoodPrompts = map[string]string{
	"warm":    "warm color palette, orange and red tones, inviting atmosphere",
	"cool":    "cool color palette, blue and cyan tones, calm atmosphere",
	"neutral": "neutral color palette, balanced tones, natural colors",
	"vibrant": "vibrant colors, saturated hues, bold color choices",
	"muted":   "muted colors, desaturated tones, subtle palette",
}

func colorMoodToPrompt(mood string) string {
	if prompt, ok := colorMoodPrompts[mood]; ok {
		return prompt
	}
	return mood + " colors"
}

// Lighting style mappings
var lightingStylePrompts = map[string]string{
	"natural":  "natural lighting, realistic illumination",
	"dramatic": "dramatic lighting, high contrast, deep shadows",
	"soft":     "soft lighting, diffused light, gentle shadows",
	"hard":     "hard lighting, sharp shadows, strong directional light",
	"rim":      "rim lighting, backlit subject, silhouette edges",
	"ambient":  "ambient lighting, even illumination, no harsh shadows",
}

func lightingStyleToPrompt(style string) string {
	if prompt, ok := lightingStylePrompts[style]; ok {
		return prompt
	}
	return style + " lighting"
}

// Time of day mappings
var timeOfDayPrompts = map[string]string{
	"dawn":        "dawn lighting, early morning light, pink and orange sky",
	"day":         "daylight, bright natural light, clear visibility",
	"golden_hour": "golden hour, warm sunset light, long shadows",
	"dusk":        "dusk lighting, twilight colors, fading light",
	"night":       "night scene, dark environment, artificial lights",
	"blue_hour":   "blue hour, deep blue sky, magical atmosphere",
}

func timeOfDayToPrompt(time string) string {
	if prompt, ok := timeOfDayPrompts[time]; ok {
		return prompt
	}
	return time + " lighting"
}

// Texture style mappings
var textureStylePrompts = map[string]string{
	"smooth":  "smooth textures, clean surfaces, polished look",
	"grainy":  "film grain, textured look, analog feel",
	"painted": "painted texture, brush strokes visible, artistic surface",
	"digital": "digital art style, clean rendering, CGI quality",
}

func textureStyleToPrompt(texture string) string {
	if prompt, ok := textureStylePrompts[texture]; ok {
		return prompt
	}
	return texture + " texture"
}

// Detail level mappings
var detailLevelPrompts = map[string]string{
	"minimal": "minimal detail, simplified forms, clean design",
	"medium":  "medium detail, balanced complexity",
	"high":    "highly detailed, intricate elements, rich textures",
	"ultra":   "ultra high detail, 8K resolution, photorealistic quality",
}

func detailLevelToPrompt(level string) string {
	if prompt, ok := detailLevelPrompts[level]; ok {
		return prompt
	}
	return level + " detail"
}

// Atmosphere mappings
var atmospherePrompts = map[string]string{
	"dreamy":   "dreamy atmosphere, soft focus, ethereal mood",
	"gritty":   "gritty atmosphere, raw aesthetic, urban feel",
	"clean":    "clean atmosphere, crisp visuals, pristine environment",
	"vintage":  "vintage atmosphere, retro mood, nostalgic feeling",
	"ethereal": "ethereal atmosphere, magical glow, otherworldly beauty",
	"intense":  "intense atmosphere, high energy, dynamic mood",
	"peaceful": "peaceful atmosphere, serene environment, calm mood",
}

func atmosphereToPrompt(atmosphere string) string {
	if prompt, ok := atmospherePrompts[atmosphere]; ok {
		return prompt
	}
	return atmosphere + " atmosphere"
}

// Style presets - predefined visual style configurations
var StylePresets = map[string]*VisualStyle{
	"cinematic_noir": {
		StylePreset:   "cinematic",
		SubStyle:      "noir",
		ColorMood:     "cool",
		LightingStyle: "dramatic",
		TextureStyle:  "grainy",
		DetailLevel:   "high",
		Atmosphere:    "gritty",
	},
	"anime_pastel": {
		StylePreset:   "anime",
		SubStyle:      "pastel",
		ColorMood:     "warm",
		LightingStyle: "soft",
		TextureStyle:  "smooth",
		DetailLevel:   "high",
		Atmosphere:    "dreamy",
	},
	"cyberpunk_neon": {
		StylePreset:   "cyberpunk",
		SubStyle:      "neon",
		ColorMood:     "cool",
		LightingStyle: "hard",
		TimeOfDay:     "night",
		TextureStyle:  "digital",
		DetailLevel:   "ultra",
		Atmosphere:    "gritty",
	},
	"fantasy_ethereal": {
		StylePreset:   "fantasy",
		SubStyle:      "minimal",
		ColorMood:     "vibrant",
		LightingStyle: "soft",
		TimeOfDay:     "golden_hour",
		TextureStyle:  "painted",
		DetailLevel:   "high",
		Atmosphere:    "ethereal",
	},
	"retro_pop": {
		StylePreset:   "retro",
		SubStyle:      "pop",
		ColorMood:     "vibrant",
		LightingStyle: "natural",
		TextureStyle:  "grainy",
		DetailLevel:   "medium",
		Atmosphere:    "vintage",
	},
}

// GetStylePreset returns a predefined visual style by name
func GetStylePreset(name string) *VisualStyle {
	if style, ok := StylePresets[name]; ok {
		// Return a copy to avoid mutation
		copy := *style
		return &copy
	}
	return nil
}

// GetAvailablePresets returns a list of available preset names
func GetAvailablePresets() []string {
	presets := make([]string, 0, len(StylePresets))
	for name := range StylePresets {
		presets = append(presets, name)
	}
	return presets
}

// SuggestVisualStyleFromMood suggests a visual style based on music mood
func SuggestVisualStyleFromMood(mood string) *VisualStyle {
	switch mood {
	case "energetic", "intense":
		return &VisualStyle{
			StylePreset:   "cyberpunk",
			SubStyle:      "neon",
			ColorMood:     "vibrant",
			LightingStyle: "dramatic",
			Atmosphere:    "intense",
			DetailLevel:   "high",
		}
	case "calm", "peaceful":
		return &VisualStyle{
			StylePreset:   "cinematic",
			SubStyle:      "minimal",
			ColorMood:     "cool",
			LightingStyle: "soft",
			Atmosphere:    "peaceful",
			DetailLevel:   "medium",
		}
	case "sad", "melancholic":
		return &VisualStyle{
			StylePreset:   "cinematic",
			SubStyle:      "noir",
			ColorMood:     "muted",
			LightingStyle: "soft",
			TimeOfDay:     "blue_hour",
			Atmosphere:    "dreamy",
			DetailLevel:   "high",
		}
	case "happy", "joyful":
		return &VisualStyle{
			StylePreset:   "anime",
			SubStyle:      "pastel",
			ColorMood:     "warm",
			LightingStyle: "natural",
			TimeOfDay:     "day",
			Atmosphere:    "dreamy",
			DetailLevel:   "high",
		}
	case "dark", "mysterious":
		return &VisualStyle{
			StylePreset:   "cinematic",
			SubStyle:      "gothic",
			ColorMood:     "cool",
			LightingStyle: "dramatic",
			TimeOfDay:     "night",
			Atmosphere:    "gritty",
			DetailLevel:   "high",
		}
	case "romantic":
		return &VisualStyle{
			StylePreset:   "cinematic",
			SubStyle:      "pastel",
			ColorMood:     "warm",
			LightingStyle: "soft",
			TimeOfDay:     "golden_hour",
			Atmosphere:    "dreamy",
			DetailLevel:   "high",
		}
	default:
		// Default style
		return &VisualStyle{
			StylePreset:   "cinematic",
			ColorMood:     "neutral",
			LightingStyle: "natural",
			DetailLevel:   "high",
			Atmosphere:    "clean",
		}
	}
}
