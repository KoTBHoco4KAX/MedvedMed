package app

import "net/http"

func (a *app) handleChatReset(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	sess, ok := a.requireSession(w, r)
	if !ok {
		return
	}

	state, err := a.reset(sess)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, state)
}
