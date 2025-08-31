package kafka

import (
	"encoding/json"
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"log"
	"strings"
)

const (
	consumerGroup      = "notifyConsumer"
	kafkaTopicName     = "notify"
	sessionTimeOut     = 6000
	autoCommitInterval = 10000
	noTimeOut          = -1
)

type MessageHandler interface {
	HandleGroupMessage(msg GroupNotify) error
	HandleProductMessage(msg ProductNotify) error
}

type Consumer interface {
	Start()
	Stop() error
}

type consumer struct {
	handler   MessageHandler
	consumer  *kafka.Consumer
	isWorking bool
}

func NewConsumer(addr []string, handler MessageHandler) (*consumer, error) {
	kfg := &kafka.ConfigMap{
		"bootstrap.servers":        strings.Join(addr, ","),
		"group.id":                 consumerGroup,
		"session.timeout.ms":       sessionTimeOut,
		"enable.auto.offset.store": false,
		"enable.auto.commit":       true,
		"auto.commit.interval.ms":  autoCommitInterval,
		"auto.offset.reset":        "earliest",
	}

	c, err := kafka.NewConsumer(kfg)
	if err != nil {
		return nil, err
	}

	if err = c.Subscribe(kafkaTopicName, nil); err != nil {
		return nil, err
	}

	return &consumer{
		consumer:  c,
		isWorking: true,
		handler:   handler,
	}, nil
}

func (c *consumer) Start() {
	for c.isWorking {
		kafkaMsg, err := c.consumer.ReadMessage(noTimeOut)
		if err != nil {
			log.Printf("error to read message: %v", err)
		}

		if kafkaMsg == nil {
			continue
		}

		switch kafkaMsg.TopicPartition.Partition {
		case 0: //product
			var productMsg ProductNotify
			if err = json.Unmarshal(kafkaMsg.Value, &productMsg); err != nil {
				log.Printf("error unmarshaling message: %v", err)
				continue
			}

			if err = c.handler.HandleProductMessage(productMsg); err != nil {
				log.Printf("error to handle product message: %v", err)
			}
		case 1: //group
			var groupMsg GroupNotify
			if err = json.Unmarshal(kafkaMsg.Value, &groupMsg); err != nil {
				log.Printf("error to unmarshaling message: %v", err)
				continue
			}

			if err = c.handler.HandleGroupMessage(groupMsg); err != nil {
				log.Printf("error to handle group message: %v", err)
			}
		default:
			log.Printf("Unknown partition: %d", kafkaMsg.TopicPartition.Partition)
		}

		if _, err = c.consumer.CommitMessage(kafkaMsg); err != nil {
			log.Printf("Error committing message to consumer: %v", err)
		}
	}
}

func (c *consumer) Stop() error {
	c.isWorking = false
	if _, err := c.consumer.Commit(); err != nil {
		return err
	}
	return c.consumer.Close()
}
