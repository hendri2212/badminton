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

type SessionController struct {
	service *services.SessionService
}

func NewSessionController(service *services.SessionService) *SessionController {
	return &SessionController{service: service}
}

func (c *SessionController) Index(w http.ResponseWriter, r *http.Request) {
	sessions, err := c.service.List()
	if err != nil {
		response.InternalError(w, "Gagal memuat daftar sesi latihan")
		return
	}
	response.OK(w, sessions, "")
}

func (c *SessionController) Show(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "ID sesi tidak valid")
		return
	}
	detail, err := c.service.GetDetail(id)
	if errors.Is(err, repositories.ErrNotFound) {
		response.NotFound(w, "Sesi latihan tidak ditemukan")
		return
	}
	if err != nil {
		response.InternalError(w, "Gagal memuat detail sesi")
		return
	}
	response.OK(w, detail, "")
}

func (c *SessionController) Store(w http.ResponseWriter, r *http.Request) {
	var req models.CreateSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Format JSON tidak valid")
		return
	}
	session, err := c.service.Create(req)
	if err != nil {
		var valErr services.ValidationError
		if errors.As(err, &valErr) {
			response.BadRequest(w, valErr.Message)
			return
		}
		response.InternalError(w, "Gagal membuat sesi latihan")
		return
	}
	response.Created(w, session, "Sesi latihan berhasil dibuat")
}

func (c *SessionController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "ID sesi tidak valid")
		return
	}
	var req models.UpdateSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Format JSON tidak valid")
		return
	}
	detail, err := c.service.Update(id, req)
	if errors.Is(err, repositories.ErrNotFound) {
		response.NotFound(w, "Sesi latihan tidak ditemukan")
		return
	}
	if err != nil {
		var valErr services.ValidationError
		if errors.As(err, &valErr) {
			response.BadRequest(w, valErr.Message)
			return
		}
		response.InternalError(w, "Gagal memperbarui sesi")
		return
	}
	response.OK(w, detail, "Sesi latihan diperbarui")
}

func (c *SessionController) Recalculate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "ID sesi tidak valid")
		return
	}
	detail, err := c.service.RecalculateFees(id)
	if errors.Is(err, repositories.ErrNotFound) {
		response.NotFound(w, "Sesi latihan tidak ditemukan")
		return
	}
	if err != nil {
		response.InternalError(w, "Gagal menghitung ulang iuran")
		return
	}
	response.OK(w, detail, "Iuran peserta berhasil dihitung ulang")
}

func (c *SessionController) Destroy(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "ID sesi tidak valid")
		return
	}
	err = c.service.Delete(id)
	if errors.Is(err, repositories.ErrNotFound) {
		response.NotFound(w, "Sesi latihan tidak ditemukan")
		return
	}
	if err != nil {
		response.InternalError(w, "Gagal menghapus sesi")
		return
	}
	response.OK(w, nil, "Sesi latihan dihapus")
}
