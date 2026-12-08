package handlerHelper

import (
	"errors"
	"log"
	"net/http"
	variabel "sispentri/backend/models/var"
	"strings"

	"github.com/gin-gonic/gin"
)

func WriteError(c *gin.Context, err error) {
	if errors.Is(err, variabel.ErrDeviceNotFound) || errors.Is(err, variabel.ErrPatientNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"message": err.Error(),
		})
		return
	}

	if strings.Contains(err.Error(), "500") {
		log.Println("error sistem:", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "ada permasalahan",
		})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{
		"message": err.Error(),
	})
}
