package handlers

import (
	"github.com/jst-Frenzy/colectiveShopping/apiGateway/internal/gatewayService"
	"github.com/labstack/echo/v4"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
)

type GatewayHandler struct {
	serv *gatewayService.GatewayService
}

func NewGatewayHandler(service *gatewayService.GatewayService) *GatewayHandler {
	return &GatewayHandler{serv: service}
}

func (h *GatewayHandler) RedirectAuthService(ctx echo.Context) error {
	targetURL, _ := url.Parse(os.Getenv("AUTH_SERVICE_URL"))
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	req := ctx.Request()
	res := ctx.Response()

	req.URL.Path = strings.TrimPrefix(req.URL.Path, "/auth")
	req.Host = targetURL.Host
	req.URL.Host = targetURL.Host
	req.URL.Scheme = targetURL.Scheme

	proxy.ServeHTTP(res, req)

	return nil
}

func (h *GatewayHandler) RedirectGroupService(ctx echo.Context) error {
	targetURL, _ := url.Parse(os.Getenv("GROUP_SERVICE_URL"))
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	req := ctx.Request()
	res := ctx.Response()

	req.Host = targetURL.Host
	req.URL.Host = targetURL.Host
	req.URL.Scheme = targetURL.Scheme

	proxy.ServeHTTP(res, req)

	return nil
}

func (h *GatewayHandler) RedirectProductService(ctx echo.Context) error {
	targetURL, _ := url.Parse(os.Getenv("PRODUCT_SERVICE_URL"))
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	req := ctx.Request()
	res := ctx.Response()

	req.Host = targetURL.Host
	req.URL.Host = targetURL.Host
	req.URL.Scheme = targetURL.Scheme

	proxy.ServeHTTP(res, req)

	return nil
}
