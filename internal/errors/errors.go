package errors

import (
	"fmt"
)

type ErrorCode string

const (
	ErrProjectNotFound     ErrorCode = "PROJECT_NOT_FOUND"
	ErrCutNotFound         ErrorCode = "CUT_NOT_FOUND"
	ErrCharacterNotFound   ErrorCode = "CHARACTER_NOT_FOUND"
	ErrImageNotFound       ErrorCode = "IMAGE_NOT_FOUND"
	ErrImageGenerationFail ErrorCode = "IMAGE_GENERATION_FAILED"
	ErrVideoGenerationFail ErrorCode = "VIDEO_GENERATION_FAILED"
	ErrInvalidState        ErrorCode = "INVALID_STATE"
	ErrQuotaExceeded       ErrorCode = "QUOTA_EXCEEDED"
	ErrInvalidInput        ErrorCode = "INVALID_INPUT"
	ErrFileNotFound        ErrorCode = "FILE_NOT_FOUND"
	ErrUnsupportedFormat   ErrorCode = "UNSUPPORTED_FORMAT"
	ErrStorageError        ErrorCode = "STORAGE_ERROR"
	ErrAPIError            ErrorCode = "API_ERROR"
)

type MVError struct {
	Code    ErrorCode
	Message string
	Cause   error
}

func (e *MVError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s (cause: %v)", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *MVError) Unwrap() error {
	return e.Cause
}

func New(code ErrorCode, message string) *MVError {
	return &MVError{
		Code:    code,
		Message: message,
	}
}

func Wrap(code ErrorCode, message string, cause error) *MVError {
	return &MVError{
		Code:    code,
		Message: message,
		Cause:   cause,
	}
}

func ProjectNotFound(id string) *MVError {
	return New(ErrProjectNotFound, fmt.Sprintf("project not found: %s", id))
}

func CutNotFound(id string) *MVError {
	return New(ErrCutNotFound, fmt.Sprintf("cut not found: %s", id))
}

func CharacterNotFound(id string) *MVError {
	return New(ErrCharacterNotFound, fmt.Sprintf("character not found: %s", id))
}

func ImageNotFound(id string) *MVError {
	return New(ErrImageNotFound, fmt.Sprintf("image not found: %s", id))
}

func InvalidState(current, expected string) *MVError {
	return New(ErrInvalidState, fmt.Sprintf("invalid state: current=%s, expected=%s", current, expected))
}

func InvalidInput(message string) *MVError {
	return New(ErrInvalidInput, message)
}

func FileNotFound(path string) *MVError {
	return New(ErrFileNotFound, fmt.Sprintf("file not found: %s", path))
}

func UnsupportedFormat(format string) *MVError {
	return New(ErrUnsupportedFormat, fmt.Sprintf("unsupported format: %s", format))
}

func ImageGenerationFailed(cause error) *MVError {
	return Wrap(ErrImageGenerationFail, "image generation failed", cause)
}

func VideoGenerationFailed(cause error) *MVError {
	return Wrap(ErrVideoGenerationFail, "video generation failed", cause)
}

func QuotaExceeded(message string) *MVError {
	return New(ErrQuotaExceeded, message)
}

func StorageError(cause error) *MVError {
	return Wrap(ErrStorageError, "storage error", cause)
}

func APIError(cause error) *MVError {
	return Wrap(ErrAPIError, "API error", cause)
}
