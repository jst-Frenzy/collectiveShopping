package handlers

import (
	"github.com/labstack/echo/v4"
	"log"
)

type errorResponse struct {
	Message string `json:"message"`
}

func NewErrorResponse(ctx echo.Context, statusCode int, message string) error {
	log.Printf(message)
	return ctx.JSON(statusCode, errorResponse{Message: message})
}
