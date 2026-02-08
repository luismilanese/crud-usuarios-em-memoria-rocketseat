package api

import (
	"encoding/json"
	"net/http"
)

func SendJson(w http.ResponseWriter, resp Response, status int) {
	w.Header().Set("Content-Type", "application/json")

	data, err := json.Marshal(resp)
	if err != nil {
		errorMsg := "error while marshaling:" + err.Error()
		SendJson(
			w,
			Response{Error: errorMsg},
			http.StatusInternalServerError,
		)
		return
	}

	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		SendJson(
			w,
			Response{Error: "error while responding:" + err.Error()},
			http.StatusInternalServerError,
		)
		return
	}
}
