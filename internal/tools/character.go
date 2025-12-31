package tools

import (
	"context"
	"os"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ryomak/mv-generator-mcp/internal/domain"
	"github.com/ryomak/mv-generator-mcp/internal/errors"
)

type RegisterCharacterInput struct {
	ProjectID       string                      `json:"project_id" jsonschema:"Project ID"`
	Name            string                      `json:"name" jsonschema:"Character name"`
	FaceImagePath   string                      `json:"face_image_path" jsonschema:"Path to face reference image"`
	Description     string                      `json:"description,omitempty" jsonschema:"Character description"`
	Role            string                      `json:"role,omitempty" jsonschema:"Character role"`
	StyleAttributes *domain.CharacterAttributes `json:"style_attributes,omitempty" jsonschema:"Character style attributes"`
}

type CharacterInfo struct {
	ID              string                      `json:"id"`
	Name            string                      `json:"name"`
	FaceImagePath   string                      `json:"face_image_path"`
	Description     string                      `json:"description"`
	Role            string                      `json:"role"`
	StyleAttributes *domain.CharacterAttributes `json:"style_attributes,omitempty"`
	GeneratedPrompt string                      `json:"generated_prompt"`
}

type RegisterCharacterOutput struct {
	Character CharacterInfo `json:"character"`
	Message   string        `json:"message"`
}

func (h *Handler) RegisterCharacter(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[RegisterCharacterInput]) (*mcp.CallToolResultFor[RegisterCharacterOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if _, err := os.Stat(input.FaceImagePath); os.IsNotExist(err) {
		return nil, errors.FileNotFound(input.FaceImagePath)
	}

	imageData, err := os.ReadFile(input.FaceImagePath)
	if err != nil {
		return nil, errors.Wrap(errors.ErrFileNotFound, "failed to read image", err)
	}

	characterID := "char_" + uuid.New().String()[:6]

	role := domain.CharacterRoleProtagonist
	if input.Role != "" {
		role = domain.CharacterRole(input.Role)
	}

	character := domain.NewCharacter(characterID, input.Name, input.FaceImagePath, role)
	character.Description = input.Description

	if input.StyleAttributes != nil {
		character.StyleAttributes = *input.StyleAttributes
	}

	character.GeneratePrompt()

	savedPath, err := h.storage.SaveCharacterImage(ctx, input.ProjectID, characterID, imageData, input.FaceImagePath)
	if err != nil {
		return nil, err
	}
	character.FaceImagePath = savedPath

	project.AddCharacter(*character)

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	return newResult(RegisterCharacterOutput{
		Character: CharacterInfo{
			ID:              character.ID,
			Name:            character.Name,
			FaceImagePath:   character.FaceImagePath,
			Description:     character.Description,
			Role:            string(character.Role),
			StyleAttributes: &character.StyleAttributes,
			GeneratedPrompt: character.GeneratedPrompt,
		},
		Message: "Character registered. Use mv_assign_character_to_cut to assign to cuts.",
	}), nil
}

type ListCharactersInput struct {
	ProjectID string `json:"project_id" jsonschema:"Project ID"`
}

type CharacterSummary struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Role         string   `json:"role"`
	AssignedCuts []string `json:"assigned_cuts"`
}

type ListCharactersOutput struct {
	Characters []CharacterSummary `json:"characters"`
}

func (h *Handler) ListCharacters(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[ListCharactersInput]) (*mcp.CallToolResultFor[ListCharactersOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	characters := make([]CharacterSummary, len(project.Characters))
	for i, c := range project.Characters {
		characters[i] = CharacterSummary{
			ID:           c.ID,
			Name:         c.Name,
			Role:         string(c.Role),
			AssignedCuts: c.AssignedCuts,
		}
	}

	return newResult(ListCharactersOutput{Characters: characters}), nil
}

type AssignCharacterToCutInput struct {
	ProjectID    string            `json:"project_id" jsonschema:"Project ID"`
	CutID        string            `json:"cut_id" jsonschema:"Cut ID"`
	CharacterIDs []string          `json:"character_ids" jsonschema:"Character IDs to assign"`
	Expressions  map[string]string `json:"expressions,omitempty" jsonschema:"Expression for each character (character_id -> expression)"`
}

type AssignedCharacterInfo struct {
	CharacterID string `json:"character_id"`
	Name        string `json:"name"`
	Expression  string `json:"expression"`
}

type AssignCharacterToCutOutput struct {
	CutID              string                  `json:"cut_id"`
	AssignedCharacters []AssignedCharacterInfo `json:"assigned_characters"`
	UpdatedPrompt      string                  `json:"updated_prompt"`
	Message            string                  `json:"message"`
}

func (h *Handler) AssignCharacterToCut(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[AssignCharacterToCutInput]) (*mcp.CallToolResultFor[AssignCharacterToCutOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if project.Storyboard == nil {
		return nil, errors.InvalidInput("No storyboard exists.")
	}

	cut := project.Storyboard.GetCut(input.CutID)
	if cut == nil {
		return nil, errors.CutNotFound(input.CutID)
	}

	var assignedCharacters []AssignedCharacterInfo
	var characters []*domain.Character
	expressions := make(map[string]domain.ExpressionPreset)

	for _, charID := range input.CharacterIDs {
		character := project.GetCharacter(charID)
		if character == nil {
			return nil, errors.CharacterNotFound(charID)
		}

		expression := domain.ExpressionNeutral
		if input.Expressions != nil {
			if expr, ok := input.Expressions[charID]; ok {
				expression = domain.ExpressionPreset(expr)
			}
		}

		character.AssignToCut(input.CutID)
		characters = append(characters, character)
		expressions[charID] = expression

		assignedCharacters = append(assignedCharacters, AssignedCharacterInfo{
			CharacterID: character.ID,
			Name:        character.Name,
			Expression:  string(expression),
		})
	}

	cut.CharacterIDs = input.CharacterIDs
	cut.FinalPrompt = h.promptBuilder.BuildWithCharacters(cut, project.Settings.VisualStyle, characters, expressions)

	project.Storyboard.UpdateCut(*cut)

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	return newResult(AssignCharacterToCutOutput{
		CutID:              input.CutID,
		AssignedCharacters: assignedCharacters,
		UpdatedPrompt:      cut.FinalPrompt,
		Message:            "Characters assigned to cut. Prompt updated with character information.",
	}), nil
}
