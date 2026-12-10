package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	handlerHelper "sispentri/backend/handler/helper"
	"sispentri/backend/models/dto"
	"sispentri/backend/service"
)

type PatientHandler struct {
	service service.UserService
}

func NewPatientHandler(service service.UserService) *PatientHandler {
	return &PatientHandler{service: service}
}

func (h *PatientHandler) Create(c *gin.Context) {
	var request dto.PatientRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "data yang dikirim tidak valid",
		})
		return
	}

	if err := h.service.CreatePatient(c.Request.Context(), request); err != nil {
		handlerHelper.WriteError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "pasien berhasil ditambahkan",
	})
}

func (h *PatientHandler) Delete(c *gin.Context) {
	request := c.Param("id")
	idPatient, err := strconv.Atoi(request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "id patient tidak valid, pastikan angka",
		})
		return
	}
	if err := h.service.DeletePatient(c.Request.Context(), idPatient); err != nil {
		handlerHelper.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "berhasil menghapus pasien",
	})
}

func (h *PatientHandler) Update(c *gin.Context) {
	var request dto.PatientRequest

	idRaw := c.Param("id")
	idPatient, err := strconv.Atoi(idRaw)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "id patient tidak valid, pastikan angka",
		})
		return
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "data yang dikirim tidak valid",
		})
		return
	}

	if err := h.service.UpdatePatient(c.Request.Context(), idPatient, request); err != nil {
		handlerHelper.WriteError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "pasien berhasil di update",
	})
}
