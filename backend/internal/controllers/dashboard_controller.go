package controllers

import (
	"net/http"

	"badminton-tracker/internal/services"
	"badminton-tracker/pkg/response"
)

type DashboardController struct {
	attendanceService *services.AttendanceService
}

func NewDashboardController(attendanceService *services.AttendanceService) *DashboardController {
	return &DashboardController{attendanceService: attendanceService}
}

func (c *DashboardController) Summary(w http.ResponseWriter, r *http.Request) {
	summary, err := c.attendanceService.GetDashboardSummary()
	if err != nil {
		response.InternalError(w, "Gagal memuat ringkasan dashboard")
		return
	}
	response.OK(w, summary, "")
}
