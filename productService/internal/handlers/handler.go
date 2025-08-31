package handlers

import (
	"github.com/jst-Frenzy/orderService/internal/ProductService"
	"github.com/labstack/echo/v4"
	"net/http"
	"strconv"
)

type Handlers struct {
	serv *ProductService.ProductService
}

func NewHandler(serv *ProductService.ProductService) *Handlers {
	return &Handlers{serv: serv}
}

func (h *Handlers) GetAllProducts(ctx echo.Context) error {
	products, err := h.serv.GetAllProducts()
	if err != nil {
		return NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
	}

	productMap := make(map[string]string)

	for _, element := range products {
		description := element.Description
		productMap[element.Name] = description
	}

	return ctx.JSON(http.StatusOK, productMap)
}

func (h *Handlers) SearchProduct(ctx echo.Context) error {
	searchQuery := ctx.QueryParam("query")
	products, err := h.serv.GetProductsByQuery(searchQuery)
	if err != nil {
		return NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
	}

	productMap := make(map[string]string)

	for _, element := range products {
		description := element.Description
		productMap[element.Name] = description
	}

	return ctx.JSON(http.StatusOK, productMap)
}

func (h *Handlers) AddProduct(ctx echo.Context) error {
	var productData ProductService.Product
	if err := ctx.Bind(&productData); err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	if err := ctx.Validate(&productData); err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	if err := h.serv.AddProduct(&productData); err != nil {
		return NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
	}

	return ctx.JSON(http.StatusCreated, "new product successfully added")
}

func (h *Handlers) AddProductToGroup(ctx echo.Context) error {
	var data ProductService.ProductToGroup
	if err := ctx.Bind(&data); err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	if err := ctx.Validate(&data); err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	adderId, err := strconv.Atoi(ctx.Request().Header.Get("X-User-ID"))
	if err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	if err = h.serv.AddProductToGroup(data, adderId); err != nil {
		return NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
	}

	return ctx.JSON(http.StatusCreated, "product successfully added to group")
}

func (h *Handlers) UpdateProductStatus(ctx echo.Context) error {
	var data ProductService.ProductToGroup
	if err := ctx.Bind(&data); err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	if err := ctx.Validate(data); err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	updaterId, err := strconv.Atoi(ctx.Request().Header.Get("X-User-ID"))
	if err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	if err = h.serv.UpdateProductStatus(data, updaterId); err != nil {
		return NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
	}

	return ctx.NoContent(http.StatusNoContent)
}

func (h *Handlers) DeleteProductFromGroup(ctx echo.Context) error {
	groupID, err := strconv.Atoi(ctx.QueryParam("group_id"))
	if err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	productID, err := strconv.Atoi(ctx.QueryParam("product_id"))
	if err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	deleterId, err := strconv.Atoi(ctx.Request().Header.Get("X-User-ID"))
	if err != nil {
		return NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	if err = h.serv.DeleteProductFromGroup(productID, groupID, deleterId); err != nil {
		return NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
	}

	return ctx.NoContent(http.StatusNoContent)
}
