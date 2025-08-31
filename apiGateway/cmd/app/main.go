package main

import (
	"github.com/jst-Frenzy/colectiveShopping/apiGateway/internal/gatewayService"
	"github.com/jst-Frenzy/colectiveShopping/apiGateway/internal/handlers"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"log"
	"os"
)

func main() {
	e := echo.New()

	service := gatewayService.NewGatewayService(os.Getenv("SIGNING_KEY"))
	handler := handlers.NewGatewayHandler(service)

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	public := e.Group("/auth")
	{
		public.POST("/signin", handler.RedirectAuthService)
		public.POST("/signup", handler.RedirectAuthService)
		public.POST("/refresh", handler.RedirectAuthService)
	}

	protectedGroups := e.Group("/group")
	protectedGroups.Use(handler.UserIdentity)
	{
		protectedGroups.POST("/create", handler.RedirectGroupService)
		protectedGroups.POST("/addUser", handler.RedirectGroupService)
		protectedGroups.DELETE("/deleteUser", handler.RedirectGroupService)
		protectedGroups.PATCH("/changeRole", handler.RedirectGroupService)
	}

	protectedProducts := e.Group("/products")
	protectedProducts.Use(handler.UserIdentity)
	{
		protectedProducts.GET("/all", handler.RedirectProductService)
		protectedProducts.GET("/search", handler.RedirectProductService)
		protectedProducts.POST("/add", handler.RedirectProductService)
		protectedProducts.POST("/addToGroup", handler.RedirectProductService)
		protectedProducts.PATCH("/updateStatus", handler.RedirectProductService)
		protectedProducts.DELETE("/deleteFromGroup", handler.RedirectProductService)
	}

	if err := e.Start(":8000"); err != nil {
		log.Fatal("Can not to start server: %v", err)
	}
}
