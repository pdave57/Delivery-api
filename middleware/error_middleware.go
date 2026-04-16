package middleware

import (
	"deliver-api/utils"
	"net/http"
)

type Apphandler func(w http.ResponseWriter, r *http.Request) error

func ErrorMiddleware(next Apphandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := next(w, r)
		if err != nil {
			utils.JSON(w, http.StatusBadRequest, utils.ApiResponse{
				Success: false,
				Message: err.Error(),
			})
			return 
		}
	}
}