package handler

import (
	"Assignment/helper"
	"net/http"
)

func Request(w http.ResponseWriter, r *http.Request) {

	helper.SendJSONSuccess(w, "Request Accepted", http.StatusOK)

}