package kafka

import (
	"encoding/json"
	"errors"
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"log"
	"strings"
)

const (
	flushTimeOut         = 5000 //ms
	groupNotifyPartition = 1
)

type Producer interface {
	SendGroupCache(cache GroupCache, topic string) error
	SendUserNotify(cache UserNotify, topic string) error
	Close()
}

type producer struct {
	producer *kafka.Producer
}

func NewProducer(addr []string) *producer {
	kfg := kafka.ConfigMap{
		"bootstrap.servers": strings.Join(addr, ","),
	}

	p, err := kafka.NewProducer(&kfg)
	if err != nil {
		log.Fatalf("Error creating the producer: %v", err)
	}
	return &producer{producer: p}
}

func (p *producer) SendGroupCache(cache GroupCache, topic string) error {
	byteData, err := json.Marshal(cache)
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

	ch := make(chan kafka.Event)

	if err = p.producer.Produce(msg, ch); err != nil {
		return err
	}

	e := <-ch

	switch ev := e.(type) {
	case *kafka.Message:
		return nil
	case kafka.Error:
		return ev
	default:
		return errors.New("unknown message type")

	}
}

func (p *producer) SendUserNotify(cache UserNotify, topic string) error {
	byteData, err := json.Marshal(cache)
	if err != nil {
		return err
	}

	msg := &kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &topic,
			Partition: groupNotifyPartition,
		},
		Value: byteData,
	}

	ch := make(chan kafka.Event)

	if err = p.producer.Produce(msg, ch); err != nil {
		return err
	}

	e := <-ch

	switch ev := e.(type) {
	case *kafka.Message:
		return nil
	case kafka.Error:
		return ev
	default:
		return errors.New("unknown message type")

	}
}

func (p *producer) Close() {
	p.producer.Flush(flushTimeOut)
	p.producer.Close()
}
