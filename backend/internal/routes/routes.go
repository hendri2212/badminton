package routes

import (
	"database/sql"
	"net/http"

	"badminton-tracker/internal/controllers"
	"badminton-tracker/internal/middlewares"
	"badminton-tracker/internal/repositories"
	"badminton-tracker/internal/services"
)

func Register(db *sql.DB, corsOrigin string) http.Handler {
	memberRepo := repositories.NewMemberRepository(db)
	sessionRepo := repositories.NewSessionRepository(db)
	attendanceRepo := repositories.NewAttendanceRepository(db)

	memberService := services.NewMemberService(memberRepo, attendanceRepo)
	sessionService := services.NewSessionService(sessionRepo, attendanceRepo)
	attendanceService := services.NewAttendanceService(sessionRepo, memberRepo, attendanceRepo)

	healthCtrl := controllers.NewHealthController()
	dashboardCtrl := controllers.NewDashboardController(attendanceService)
	memberCtrl := controllers.NewMemberController(memberService)
	sessionCtrl := controllers.NewSessionController(sessionService)
	attendanceCtrl := controllers.NewAttendanceController(attendanceService)

	mux := http.NewServeMux()

	// Health & Dashboard
	mux.HandleFunc("GET /api/v1/health", healthCtrl.Check)
	mux.HandleFunc("GET /api/v1/dashboard", dashboardCtrl.Summary)

	// Members
	mux.HandleFunc("GET /api/v1/members", memberCtrl.Index)
	mux.HandleFunc("POST /api/v1/members", memberCtrl.Store)
	mux.HandleFunc("GET /api/v1/members/{id}", memberCtrl.Show)
	mux.HandleFunc("PUT /api/v1/members/{id}", memberCtrl.Update)
	mux.HandleFunc("DELETE /api/v1/members/{id}", memberCtrl.Destroy)
	mux.HandleFunc("POST /api/v1/members/{id}/settle", memberCtrl.SettleArrears)

	// Training Sessions
	mux.HandleFunc("GET /api/v1/sessions", sessionCtrl.Index)
	mux.HandleFunc("POST /api/v1/sessions", sessionCtrl.Store)
	mux.HandleFunc("GET /api/v1/sessions/{id}", sessionCtrl.Show)
	mux.HandleFunc("PUT /api/v1/sessions/{id}", sessionCtrl.Update)
	mux.HandleFunc("DELETE /api/v1/sessions/{id}", sessionCtrl.Destroy)
	mux.HandleFunc("POST /api/v1/sessions/{id}/recalculate", sessionCtrl.Recalculate)

	// Attendances & Iuran Bola
	mux.HandleFunc("POST /api/v1/sessions/{id}/attendances/toggle", attendanceCtrl.Toggle)
	mux.HandleFunc("PATCH /api/v1/attendances/{id}", attendanceCtrl.Update)

	var handler http.Handler = mux
	handler = middlewares.Logger(handler)
	handler = middlewares.CORS(corsOrigin, handler)
	return handler
}
