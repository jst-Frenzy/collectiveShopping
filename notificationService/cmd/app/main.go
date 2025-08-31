package main

import (
	"github.com/jst-Frenzy/colectiveShopping/notificationService/database"
	"github.com/jst-Frenzy/colectiveShopping/notificationService/internal/kafka"
	"github.com/jst-Frenzy/colectiveShopping/notificationService/internal/mailing"
	"github.com/jst-Frenzy/colectiveShopping/notificationService/internal/notificationService"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	database.InitRedis()

	repo := notificationService.NewRepository(database.RedisDB)
	sender := mailing.NewSender(os.Getenv("EMAIL"), os.Getenv("EMAIL_PASSWORD"))
	serv := notificationService.NewService(repo, sender)

	consumer, err := kafka.NewConsumer([]string{"kafka:9092"}, serv)
	if err != nil {
		log.Fatalf("error to create consumer")
	}

	consumer.Start()

	signChan := make(chan os.Signal, 1)
	signal.Notify(signChan, syscall.SIGINT, syscall.SIGTERM)

	<-signChan
	log.Fatal(consumer.Stop())
}
