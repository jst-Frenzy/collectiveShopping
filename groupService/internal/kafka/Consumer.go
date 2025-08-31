package kafka

import (
	"encoding/json"
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"log"
	"strings"
)

const (
	consumerGroup      = "userCacheForGroups"
	kafkaTopicName     = "users"
	sessionTimeOut     = 6000
	autoCommitInterval = 10000
	noTimeOut          = -1
)

type Consumer interface {
	Start()
	SetHandler(handler MessageHandler)
	Stop() error
}

type MessageHandler interface {
	HandleMessage(event UserCache) error
}

type consumer struct {
	consumer  *kafka.Consumer
	handler   MessageHandler
	isWorking bool
}

func NewConsumer(adr []string) (*consumer, error) {
	conf := kafka.ConfigMap{
		"bootstrap.servers":        strings.Join(adr, ","),
		"group.id":                 consumerGroup,
		"session.timeout.ms":       sessionTimeOut,
		"enable.auto.offset.store": false,
		"enable.auto.commit":       true,
		"auto.commit.interval.ms":  autoCommitInterval,
		"auto.offset.reset":        "earliest",
	}

	c, err := kafka.NewConsumer(&conf)
	if err != nil {
		return nil, err
	}

	if err = c.Subscribe(kafkaTopicName, nil); err != nil {
		return nil, err
	}

	return &consumer{consumer: c,
		isWorking: true,
	}, nil
}

func (c *consumer) Start() {
	for c.isWorking {
		kafkaMsg, err := c.consumer.ReadMessage(noTimeOut)
		if err != nil {
			log.Printf("Error reading message from consumer: %v", err)
		}
		if kafkaMsg == nil {
			continue
		}
		var userCache UserCache
		if err = json.Unmarshal(kafkaMsg.Value, &userCache); err != nil {
			log.Printf("Error unmarshalling user cache: %v", err)
			continue
		}
		if err = c.handler.HandleMessage(userCache); err != nil {
			log.Printf("Error handling message: %v", err)
			continue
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

func (c *consumer) SetHandler(handler MessageHandler) {
	c.handler = handler
}
