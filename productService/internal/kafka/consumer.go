package kafka

import (
	"encoding/json"
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"log"
	"strings"
)

const (
	consumerGroup      = "groupCacheForProducts"
	kafkaTopicName     = "groups"
	sessionTimeOut     = 6000
	autoCommitInterval = 10000
	noTimeOut          = -1
)

type MessageHandler interface {
	HandleMessage(groupData GroupCache) error
}

type Consumer interface {
	Start()
	Stop() error
	SetHandler(handler MessageHandler)
}

type consumer struct {
	consumer  *kafka.Consumer
	handler   MessageHandler
	isWorking bool
}

func NewConsumer(addr []string) (*consumer, error) {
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

	return &consumer{consumer: c, isWorking: true}, nil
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

		var groupData GroupCache
		if err = json.Unmarshal(kafkaMsg.Value, &groupData); err != nil {
			log.Printf("Error unmarshaling msg: %v", err)
			continue
		}

		if err = c.handler.HandleMessage(groupData); err != nil {
			log.Printf("Error handle message: %v", err)
			continue
		}

		if _, err = c.consumer.CommitMessage(kafkaMsg); err != nil {
			log.Printf("Error to commiting message: %v", err)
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
