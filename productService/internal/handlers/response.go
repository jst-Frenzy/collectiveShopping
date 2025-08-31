package handlers

import (
	"github.com/labstack/echo/v4"
	"log"
)

type errorResponse struct {
	message string `json:"message"`
}

func NewErrorResponse(ctx echo.Context, statusCode int, message string) error {
	log.Print(message)
	return ctx.JSON(statusCode, errorResponse{message: message})
}
