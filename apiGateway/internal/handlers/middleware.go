package handlers

import (
	"github.com/labstack/echo/v4"
	"net/http"
	"strconv"
	"strings"
)

const (
	authorizationHeader = "Authorization"
	userCtx             = "userId"
)

func (h *GatewayHandler) UserIdentity(next echo.HandlerFunc) echo.HandlerFunc {
	return func(ctx echo.Context) error {
		header := ctx.Request().Header.Get(authorizationHeader)
		if header == "" {
			return newErrorResponse(ctx, http.StatusUnauthorized, "Empty header")
		}

		headerParts := strings.Split(header, " ")
		if len(headerParts) != 2 {
			return newErrorResponse(ctx, http.StatusUnauthorized, "Invalid header")
		}

		userId, err := h.serv.ParseToken(headerParts[1])
		if err != nil {
			return newErrorResponse(ctx, http.StatusUnauthorized, err.Error())
		}

		ctx.Set(userCtx, userId)

		ctx.Request().Header.Set("X-User-ID", strconv.Itoa(userId))

		return next(ctx)
	}
}
