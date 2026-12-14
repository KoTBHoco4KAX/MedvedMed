package app

import "medved-triage/internal/model"

func newAPIError(status int, message string) *apiError {
	return &model.APIError{Status: status, Message: message}
}
