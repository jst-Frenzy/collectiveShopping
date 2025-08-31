package main

import (
	"github.com/go-playground/validator/v10"
	"github.com/jst-Frenzy/orderService/internal/ProductService"
	"github.com/jst-Frenzy/orderService/internal/customValidator"
	"github.com/jst-Frenzy/orderService/internal/dataBase"
	"github.com/jst-Frenzy/orderService/internal/handlers"
	"github.com/jst-Frenzy/orderService/internal/kafka"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	dataBase.InitPostgres()
	dataBase.InitRedis()

	postgresRepo := ProductService.NewPostgresRepository(dataBase.PostgresDB)
	redisRepo := ProductService.NewRedisRepository(dataBase.RedisDB)
	productProducer := kafka.NewProducer([]string{"kafka:9092"})
	productServ := ProductService.NewProductService(postgresRepo, redisRepo, productProducer)
	productHandler := handlers.NewHandler(productServ)

	consumer, err := kafka.NewConsumer([]string{"kafka:9092"})
	if err != nil {
		log.Fatalf("Consumer init Failed: %v", err)
	}
	consumer.SetHandler(productServ)

	e := echo.New()

	e.Validator = &customValidator.CustomValidator{Validator: validator.New()}

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	products := e.Group("/products")
	{
		products.GET("/all", productHandler.GetAllProducts)
		products.GET("/search", productHandler.SearchProduct)
		products.POST("/add", productHandler.AddProduct)
		products.POST("/addToGroup", productHandler.AddProductToGroup)
		products.PATCH("/updateStatus", productHandler.UpdateProductStatus)
		products.DELETE("/deleteFromGroup", productHandler.DeleteProductFromGroup)
	}

	go consumer.Start()

	go func() {
		if err = e.Start(":8082"); err != nil {
			log.Fatalf("Error starting server: %v", err)
		}
	}()

	signChan := make(chan os.Signal, 1)
	signal.Notify(signChan, syscall.SIGINT, syscall.SIGTERM)

	<-signChan
	log.Fatal(consumer.Stop())
}
