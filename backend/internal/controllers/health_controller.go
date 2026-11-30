package controllers

import (
	"net/http"

	"badminton-tracker/pkg/response"
)

type HealthController struct{}

func NewHealthController() *HealthController {
	return &HealthController{}
}

func (c *HealthController) Check(w http.ResponseWriter, r *http.Request) {
	response.OK(w, map[string]string{
		"status": "ok",
		"app":    "badminton-tracker",
	}, "Server berjalan normal")
}
