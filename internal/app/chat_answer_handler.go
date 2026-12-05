package app

import "net/http"

func (a *app) handleChatAnswer(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	sess, ok := a.requireSession(w, r)
	if !ok {
		return
	}
	payload, ok := decodeAnswer(w, r)
	if !ok {
		return
	}

	state, err := a.answer(r.Context(), sess, payload.Answer)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, state)
}
