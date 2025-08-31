package handlers

import (
	"github.com/jst-Frenzy/groupService/internal/GroupService"
	"github.com/labstack/echo/v4"
	"net/http"
	"strconv"
)

type Handler struct {
	serv *GroupService.GroupService
}

func NewHandler(serv *GroupService.GroupService) *Handler {
	return &Handler{serv: serv}
}

func (h *Handler) AddUserToGroup(ctx echo.Context) error {
	var userData GroupService.GroupMember
	if err := ctx.Bind(&userData); err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	if err := ctx.Validate(&userData); err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	adderId, err := strconv.Atoi(ctx.Request().Header.Get("X-User-ID"))

	if err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	if err = h.serv.AddUserToGroup(adderId, userData.GroupID, userData.UserID); err != nil {
		return NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
	}

	return ctx.JSON(http.StatusCreated, "User successfully added to group")
}

func (h *Handler) ChangeUserRole(ctx echo.Context) error {
	var userData GroupService.ChangeRole
	if err := ctx.Bind(&userData); err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	if err := ctx.Validate(&userData); err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	changerID, err := strconv.Atoi(ctx.Request().Header.Get("X-User-ID"))
	if err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	changedRole, err := h.serv.ChangeUserRole(changerID, userData)
	if err != nil {
		return NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
	}

	return ctx.JSON(http.StatusOK, map[string]string{"newRole": changedRole})
}

func (h *Handler) CreateGroup(ctx echo.Context) error {
	var groupData GroupService.Group
	if err := ctx.Bind(&groupData); err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	if err := ctx.Validate(&groupData); err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	creatorId, err := strconv.Atoi(ctx.Request().Header.Get("X-User-ID"))
	if err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	groupID, err := h.serv.CreateGroup(groupData, creatorId)
	if err != nil {
		return NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
	}

	return ctx.JSON(http.StatusCreated, map[string]interface{}{
		"id":   groupID,
		"name": groupData.Name,
	})
}

func (h *Handler) DeleteUserFromGroup(ctx echo.Context) error {
	groupID, err := strconv.Atoi(ctx.QueryParam("group_id"))
	if err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	userID, err := strconv.Atoi(ctx.QueryParam("user_id"))
	if err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	deleterID, err := strconv.Atoi(ctx.Request().Header.Get("X-User-ID"))
	if err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	if err = h.serv.DeleteUserFromGroup(deleterID, groupID, userID); err != nil {
		return NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
	}

	return ctx.NoContent(http.StatusNoContent)
}
