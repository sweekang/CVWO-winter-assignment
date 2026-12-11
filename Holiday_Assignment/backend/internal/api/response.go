package api

import (
	"encoding/json"
	"log"
	"net/http"
)

func ToResponse(data any, message string) *Response {
	return &Response{
		Payload:  Payload{Data: data},
		Messages: []string{message},
	}
}

func ToErrorResponse(status int, message string) *Response {
	response := ToResponse(nil, message)
	response.ErrorCode = status
	return response
}

func WriteResponse(w http.ResponseWriter, status int, data any, message string) {
	WriteJSON(w, status, ToResponse(data, message))
}

func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, ToErrorResponse(status, message))
}

// transforms Response struct to JSON
func WriteJSON(w http.ResponseWriter, status int, response any) {
	// write to JSON, handle errors.
	body, err := json.Marshal(response)
	if err != nil {
		log.Printf("encode response: %v", err)
		status = http.StatusInternalServerError
		body, err = json.Marshal(ToErrorResponse(status, "Unable to encode response"))
		if err != nil {
			log.Printf("encode error response: %v", err)
			return
		}
	}

	// set headers
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_, err = w.Write(body)
	if err != nil {
		log.Printf("write response: %v", err)
	}
}
