package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"example.com/field-observation-hub/internal/service"
)

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func readJSON(request *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, request.Body, 1024*1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	return nil
}

func writeError(writer http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch service.KindOf(err) {
	case "invalid":
		status = http.StatusBadRequest
	case "missing":
		status = http.StatusNotFound
	case "conflict":
		status = http.StatusConflict
	}
	var typed *service.Error
	if !errors.As(err, &typed) {
		typed = &service.Error{Kind: "internal", Message: "unexpected server error"}
	}
	writeJSON(writer, status, map[string]string{"error": typed.Message, "kind": typed.Kind})
}
