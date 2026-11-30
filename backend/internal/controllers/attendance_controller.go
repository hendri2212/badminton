package controllers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"badminton-tracker/internal/models"
	"badminton-tracker/internal/repositories"
	"badminton-tracker/internal/services"
	"badminton-tracker/pkg/response"
)

type AttendanceController struct {
	service *services.AttendanceService
}

func NewAttendanceController(service *services.AttendanceService) *AttendanceController {
	return &AttendanceController{service: service}
}

func (c *AttendanceController) Toggle(w http.ResponseWriter, r *http.Request) {
	sessionID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "ID sesi tidak valid")
		return
	}

	var req models.ToggleAttendanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Format JSON tidak valid")
		return
	}

	detail, err := c.service.TogglePresence(sessionID, req)
	if errors.Is(err, repositories.ErrNotFound) {
		response.NotFound(w, "Sesi atau anggota tidak ditemukan")
		return
	}
	if err != nil {
		response.InternalError(w, "Gagal memperbarui kehadiran")
		return
	}
	response.OK(w, detail, "Kehadiran diperbarui")
}

func (c *AttendanceController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "ID kehadiran tidak valid")
		return
	}

	var req models.UpdateAttendanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Format JSON tidak valid")
		return
	}

	item, err := c.service.UpdateAttendance(id, req)
	if errors.Is(err, repositories.ErrNotFound) {
		response.NotFound(w, "Data kehadiran tidak ditemukan")
		return
	}
	if err != nil {
		var valErr services.ValidationError
		if errors.As(err, &valErr) {
			response.BadRequest(w, valErr.Message)
			return
		}
		response.InternalError(w, "Gagal memperbarui iuran")
		return
	}
	response.OK(w, item, "Status iuran diperbarui")
}
