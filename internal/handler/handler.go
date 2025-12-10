package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"website-availability-checker/internal/domain"
	"website-availability-checker/internal/service"
)

type Handler struct {
	service *service.LinkService
}

func NewHandler(service *service.LinkService) *Handler {
	return &Handler{
		service: service,
	}
}

type LinksRequest struct {
	Links []string `json:"links"`
}

func (h *Handler) CheckAvailability(w http.ResponseWriter, r *http.Request) {
	var req LinksRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if len(req.Links) == 0 {
		writeError(w, http.StatusBadRequest, "no links provided")
		return
	}

	id, links, err := h.service.CheckLinks(req.Links)
	if err != nil {
		log.Print(err)
		writeError(w, http.StatusInternalServerError, "failed to check links")
		return
	}

	res := domain.LinksInfo{
		Links:    links,
		LinksNum: id,
	}

	writeJSON(w, http.StatusOK, res)
}

type ReportRequest struct {
	LinksList []int `json:"links_list"`
}

func (h *Handler) GenerateReport(w http.ResponseWriter, r *http.Request) {
	var req ReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if len(req.LinksList) == 0 {
		writeError(w, http.StatusBadRequest, "no link ids provided")
		return
	}

	pdfData, err := h.service.GenerateReport(req.LinksList)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate pdf report")
		return
	}

	writePDF(w, http.StatusOK, pdfData)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writePDF(w http.ResponseWriter, status int, pdfData []byte) {
	w.Header().Set("Content-Type", "application/pdf")
	w.WriteHeader(status)
	w.Write(pdfData)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
