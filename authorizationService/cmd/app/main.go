package main

import (
	"github.com/go-playground/validator/v10"
	"github.com/jst-Frenzy/colectiveShopping/authorization/internal/authorizationService"
	"github.com/jst-Frenzy/colectiveShopping/authorization/internal/customValidator"
	"github.com/jst-Frenzy/colectiveShopping/authorization/internal/database"
	"github.com/jst-Frenzy/colectiveShopping/authorization/internal/handlers"
	"github.com/jst-Frenzy/colectiveShopping/authorization/internal/kafka"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"log"
)

func main() {
	database.InitPostgres()
	database.InitRedis()

	AuthPostgresRepo := authorizationService.NewAuthPostgresRepository(database.PostgresDB)
	AuthRedisRepo := authorizationService.NewRedisRepository(database.RedisDB)
	KafkaProducer := kafka.NewProducer([]string{"kafka:9092"})
	defer KafkaProducer.Close()
	AuthServ := authorizationService.NewAuthService(AuthPostgresRepo, AuthRedisRepo, KafkaProducer)
	AuthHandler := handlers.NewHandler(AuthServ)

	e := echo.New()

	e.Validator = &customValidator.CustomValidator{Validator: validator.New()}

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.POST("/signup", AuthHandler.SignUp)
	e.POST("/signin", AuthHandler.SignIn)
	e.POST("/refresh", AuthHandler.Refresh)

	if err := e.Start(":8080"); err != nil {
		log.Fatalf("Can not to start Auth server: %v", err)
	}
}
