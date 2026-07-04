package api

import (
	"encoding/json"
	"net/http"
)

type ErrorResp struct {
	Error string `json:"error"`
}

func writeJson(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, err error) {
	writeJson(w, ErrorResp{
		Error: err.Error(),
	})
}
