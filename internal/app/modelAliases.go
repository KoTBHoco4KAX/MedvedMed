package app

import "medved-triage/internal/model"

// Алиасы сохраняют компактные имена в бизнес-логике, но модели живут в internal/model.
type finalCard = model.FinalCard
type progress = model.Progress
type chatMessage = model.ChatMessage
type chatState = model.ChatState
type authRequest = model.AuthRequest
type authResponse = model.AuthResponse
type meResponse = model.MeResponse
type answerRequest = model.AnswerRequest
type qaPair = model.QAPair
type consultationSummary = model.ConsultationSummary
type consultationRecord = model.ConsultationRecord
type aiClarification = model.AIClarification
type apiError = model.APIError
type coreUser = model.CoreUser
type emergencyHit = model.EmergencyHit
type emergencyRule = model.EmergencyRule
type optionRedFlag = model.OptionRedFlag
type stepSpec = model.StepSpec
type deepSeekMessage = model.DeepSeekMessage
type deepSeekRequest = model.DeepSeekRequest
type deepSeekResponse = model.DeepSeekResponse
