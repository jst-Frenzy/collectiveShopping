package handlers

import (
	"github.com/jst-Frenzy/colectiveShopping/authorization/internal/authorizationService"
	"github.com/labstack/echo/v4"
	"net/http"
)

type AuthHandler struct {
	serv *authorizationService.AuthService
}

func NewHandler(service *authorizationService.AuthService) *AuthHandler {
	return &AuthHandler{serv: service}
}

func (h *AuthHandler) SignUp(ctx echo.Context) error {
	var userData authorizationService.User
	if err := ctx.Bind(&userData); err != nil {
		return newErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	if err := ctx.Validate(userData); err != nil {
		return newErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	id, err := h.serv.SignUp(userData)

	if err != nil {
		return newErrorResponse(ctx, http.StatusInternalServerError, err.Error())
	}

	return ctx.JSON(http.StatusOK, map[string]interface{}{"id": id})
}

func (h *AuthHandler) SignIn(ctx echo.Context) error {
	var userData authorizationService.SignInData
	if err := ctx.Bind(&userData); err != nil {
		return newErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	if err := ctx.Validate(userData); err != nil {
		return newErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	tokens, err := h.serv.SignIn(userData.Email, userData.Password)

	if err != nil {
		return newErrorResponse(ctx, http.StatusInternalServerError, err.Error())
	}

	return ctx.JSON(http.StatusOK, map[string]interface{}{"tokens": tokens})
}

func (h *AuthHandler) Refresh(ctx echo.Context) error {
	var token authorizationService.RequestToken
	if err := ctx.Bind(&token); err != nil {
		return newErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	if err := ctx.Validate(token); err != nil {
		return newErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	tokens, err := h.serv.RefreshTokens(token.RefreshToken)
	if err != nil {
		return newErrorResponse(ctx, http.StatusUnauthorized, err.Error())
	}

	return ctx.JSON(http.StatusOK, tokens)
}
