package main

import (
	"github.com/go-playground/validator/v10"
	"github.com/jst-Frenzy/groupService/internal/GroupService"
	"github.com/jst-Frenzy/groupService/internal/customValidator"
	"github.com/jst-Frenzy/groupService/internal/database"
	"github.com/jst-Frenzy/groupService/internal/handlers"
	"github.com/jst-Frenzy/groupService/internal/kafka"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	database.InitPostgres()
	database.InitRedis()

	postgresRepo := GroupService.NewPostgresRepository(database.PostgresDB)
	redisRepo := GroupService.NewRedisRepository(database.RedisDB)
	kafkaProducer := kafka.NewProducer([]string{"kafka:9092"})
	GroupServ := GroupService.NewGroupService(postgresRepo, redisRepo, kafkaProducer)
	handler := handlers.NewHandler(GroupServ)

	consumer, err := kafka.NewConsumer([]string{"kafka:9092"})
	if err != nil {
		log.Fatalf("Consumer init Failed: %v", err)
	}
	consumer.SetHandler(GroupServ)

	e := echo.New()

	e.Validator = &customValidator.CustomValidator{Validator: validator.New()}

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	groups := e.Group("/group")
	{
		groups.POST("/create", handler.CreateGroup)
		groups.POST("/addUser", handler.AddUserToGroup)
		groups.PATCH("/changeRole", handler.ChangeUserRole)
		groups.DELETE("/deleteUser", handler.DeleteUserFromGroup)
	}

	go consumer.Start()

	go func() {
		if err = e.Start(":8081"); err != nil {
			log.Fatalf("Error to start Group Service: %v", err)
		}
	}()

	signChan := make(chan os.Signal, 1)
	signal.Notify(signChan, syscall.SIGINT, syscall.SIGTERM)

	<-signChan
	log.Fatal(consumer.Stop())
}
