package helper

import (
	"encoding/json"
	"net/http"
)

func SendJSON(w http.ResponseWriter, payload any) {
	SendJSONStatus(w, http.StatusOK, payload)
}

func SendJSONStatus(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func DecodeJSON(r *http.Request, v any) {
}

func SendError(w http.ResponseWriter, message string, code int) {
	SendJSONStatus(w, code, map[string]string{"msg": message})
}
