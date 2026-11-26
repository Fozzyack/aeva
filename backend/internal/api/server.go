package api

import (
	"net/http"

	"github.com/Fozzyack/m/internal/helper"
)

type ServerHandler struct {
}

func NewServerHandler() *ServerHandler {
	return &ServerHandler{}
}

func (sh *ServerHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	helper.SendJSON(w, map[string]string{"msg": "Server is Healthy"})
}
