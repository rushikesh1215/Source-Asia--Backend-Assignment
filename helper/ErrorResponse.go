package helper

import (
	"encoding/json"
	"net/http"
)


type ErrorRes struct {
	Status  int    `json:"status" validate:"required"`
	Message string `json:"message" validate:"required"`
	 
}

func SendJSONError(w http.ResponseWriter, message string, statusCode int){
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errResponse := ErrorRes{
		Status:  statusCode,
		Message: message,
	}

	
	json.NewEncoder(w).Encode(errResponse)
}
type SuccessRes struct {
	Status  int    `json:"status" validate:"required"`
	Message string `json:"message" validate:"required"`
	 
}

func SendJSONSuccess(w http.ResponseWriter, message string, statusCode int){
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	successRes := SuccessRes{
		Status:  statusCode,
		Message: message,
		
	}

	
	json.NewEncoder(w).Encode(successRes)
}