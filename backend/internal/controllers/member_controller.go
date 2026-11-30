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

type MemberController struct {
	service *services.MemberService
}

func NewMemberController(service *services.MemberService) *MemberController {
	return &MemberController{service: service}
}

func (c *MemberController) Index(w http.ResponseWriter, r *http.Request) {
	activeOnly := r.URL.Query().Get("active_only") == "true"
	search := r.URL.Query().Get("q")

	members, err := c.service.List(activeOnly, search)
	if err != nil {
		response.InternalError(w, "Gagal memuat daftar anggota")
		return
	}
	response.OK(w, members, "")
}

func (c *MemberController) Show(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "ID anggota tidak valid")
		return
	}
	member, err := c.service.GetByID(id)
	if errors.Is(err, repositories.ErrNotFound) {
		response.NotFound(w, "Anggota tidak ditemukan")
		return
	}
	if err != nil {
		response.InternalError(w, "Gagal memuat detail anggota")
		return
	}
	response.OK(w, member, "")
}

func (c *MemberController) Store(w http.ResponseWriter, r *http.Request) {
	var req models.CreateMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Format JSON tidak valid")
		return
	}
	member, err := c.service.Create(req)
	if err != nil {
		var valErr services.ValidationError
		if errors.As(err, &valErr) {
			response.BadRequest(w, valErr.Message)
			return
		}
		response.InternalError(w, "Gagal menambahkan anggota")
		return
	}
	response.Created(w, member, "Anggota berhasil ditambahkan")
}

func (c *MemberController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "ID anggota tidak valid")
		return
	}
	var req models.UpdateMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Format JSON tidak valid")
		return
	}
	member, err := c.service.Update(id, req)
	if errors.Is(err, repositories.ErrNotFound) {
		response.NotFound(w, "Anggota tidak ditemukan")
		return
	}
	if err != nil {
		response.InternalError(w, "Gagal memperbarui anggota")
		return
	}
	response.OK(w, member, "Data anggota diperbarui")
}

func (c *MemberController) Destroy(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "ID anggota tidak valid")
		return
	}
	err = c.service.Delete(id)
	if errors.Is(err, repositories.ErrNotFound) {
		response.NotFound(w, "Anggota tidak ditemukan")
		return
	}
	if err != nil {
		response.InternalError(w, "Gagal menghapus anggota")
		return
	}
	response.OK(w, nil, "Anggota berhasil dihapus")
}

func (c *MemberController) SettleArrears(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "ID anggota tidak valid")
		return
	}
	count, err := c.service.SettleArrears(id)
	if errors.Is(err, repositories.ErrNotFound) {
		response.NotFound(w, "Anggota tidak ditemukan")
		return
	}
	if err != nil {
		response.InternalError(w, "Gagal melunasi tunggakan")
		return
	}
	response.OK(w, map[string]int64{"settled_count": count}, "Semua tunggakan ditandai lunas")
}
