package app

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

const maxAnswerBody = 64 << 10

func requireMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method == method {
		return true
	}
	w.Header().Set("Allow", method)
	writeJSONError(w, http.StatusMethodNotAllowed, "используйте "+method+" "+r.URL.Path)
	return false
}

func decodeAnswer(w http.ResponseWriter, r *http.Request) (answerRequest, bool) {
	var payload answerRequest
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAnswerBody)).Decode(&payload)
	if err != nil && !errors.Is(err, io.EOF) {
		writeJSONError(w, http.StatusBadRequest, `тело запроса должно быть JSON вида {"answer": "..."}`)
		return answerRequest{}, false
	}
	return payload, true
}
