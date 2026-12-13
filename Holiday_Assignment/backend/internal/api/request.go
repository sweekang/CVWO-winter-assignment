package api

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

const maxJSONBodyBytes = 64 * 1024

func ReadJSON(w http.ResponseWriter, r *http.Request, destination any) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		WriteError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return false
	}
	if r.ContentLength > maxJSONBodyBytes {
		WriteError(w, http.StatusRequestEntityTooLarge, "JSON body exceeds the size limit")
		return false
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err = decoder.Decode(destination)
	if err != nil {
		writeJSONReadError(w, err)
		return false
	}

	var extra any
	err = decoder.Decode(&extra)
	if err != io.EOF {
		writeJSONReadError(w, err)
		return false
	}
	return true
}

func writeJSONReadError(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		WriteError(w, http.StatusRequestEntityTooLarge, "JSON body exceeds the size limit")
		return
	}
	WriteError(w, http.StatusBadRequest, "Body must contain one JSON object with the expected fields")
}
