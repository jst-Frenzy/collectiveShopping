package kafka

import (
	"encoding/json"
	"errors"
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"log"
	"strings"
)

const flushTimeout = 2000

type Producer interface {
	SendMessage(userData UserData, topic string) error
	Close()
}

type producer struct {
	producer *kafka.Producer
}

func NewProducer(adr []string) *producer {
	conf := kafka.ConfigMap{
		"bootstrap.servers": strings.Join(adr, ","),
	}

	p, err := kafka.NewProducer(&conf)

	if err != nil {
		log.Fatalf("Error creating the producer: %v", err)
	}

	return &producer{producer: p}
}

func (p *producer) SendMessage(userData UserData, topic string) error {
	byteData, err := json.Marshal(userData)
	if err != nil {
		return err
	}

	msg := &kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &topic,
			Partition: kafka.PartitionAny,
		},
		Value: byteData,
	}

	kafkaChan := make(chan kafka.Event)

	if err = p.producer.Produce(msg, kafkaChan); err != nil {
		return err
	}

	e := <-kafkaChan
	switch ev := e.(type) {
	case *kafka.Message:
		return nil
	case kafka.Error:
		return ev
	default:
		return errors.New("unknown event")
	}
}

func (p *producer) Close() {
	p.producer.Flush(flushTimeout)
	p.producer.Close()
}
