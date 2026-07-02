package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"backend-service/internal/config"
	"backend-service/pkg/logger"

	"github.com/segmentio/kafka-go"
	"github.com/sirupsen/logrus"
)

type KafkaProducer struct {
	writer *kafka.Writer
}

type KafkaConsumer struct {
	reader *kafka.Reader
}

type Message struct {
	Topic     string      `json:"topic"`
	Key       string      `json:"key"`
	Value     interface{} `json:"value"`
	Timestamp time.Time   `json:"timestamp"`
}

func NewKafkaProducer(cfg *config.KafkaConfig) *KafkaProducer {
	writer := &kafka.Writer{
		Addr:     kafka.TCP(cfg.Brokers...),
		Balancer: &kafka.LeastBytes{},
	}

	return &KafkaProducer{writer: writer}
}

func (p *KafkaProducer) SendMessage(ctx context.Context, topic, key string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	message := kafka.Message{
		Topic: topic,
		Key:   []byte(key),
		Value: data,
		Time:  time.Now(),
	}

	if err := p.writer.WriteMessages(ctx, message); err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	logger.GetLogger().WithFields(logrus.Fields{
		"topic": topic,
		"key":   key,
	}).Info("Message sent to Kafka")

	return nil
}

func (p *KafkaProducer) Close() error {
	return p.writer.Close()
}

func NewKafkaConsumer(cfg *config.KafkaConfig, topic string) *KafkaConsumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:   cfg.Brokers,
		Topic:     topic,
		GroupID:   cfg.GroupID,
		MinBytes:  10e3,
		MaxBytes:  10e6,
		MaxWait:   1 * time.Second,
	})

	return &KafkaConsumer{reader: reader}
}

func (c *KafkaConsumer) ReadMessage(ctx context.Context) (*Message, error) {
	kafkaMsg, err := c.reader.ReadMessage(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to read message: %w", err)
	}

	var value interface{}
	if err := json.Unmarshal(kafkaMsg.Value, &value); err != nil {
		return nil, fmt.Errorf("failed to unmarshal message value: %w", err)
	}

	message := &Message{
		Topic:     kafkaMsg.Topic,
		Key:       string(kafkaMsg.Key),
		Value:     value,
		Timestamp: kafkaMsg.Time,
	}

	logger.GetLogger().WithFields(logrus.Fields{
		"topic": message.Topic,
		"key":   message.Key,
	}).Info("Message received from Kafka")

	return message, nil
}

func (c *KafkaConsumer) Close() error {
	return c.reader.Close()
}

type KafkaManager struct {
	producer *KafkaProducer
	consumers map[string]*KafkaConsumer
}

func NewKafkaManager(cfg *config.KafkaConfig) *KafkaManager {
	return &KafkaManager{
		producer:  NewKafkaProducer(cfg),
		consumers: make(map[string]*KafkaConsumer),
	}
}

func (km *KafkaManager) GetProducer() *KafkaProducer {
	return km.producer
}

func (km *KafkaManager) GetConsumer(topic string, cfg *config.KafkaConfig) *KafkaConsumer {
	if consumer, exists := km.consumers[topic]; exists {
		return consumer
	}

	consumer := NewKafkaConsumer(cfg, topic)
	km.consumers[topic] = consumer
	return consumer
}

func (km *KafkaManager) Close() error {
	if err := km.producer.Close(); err != nil {
		return fmt.Errorf("failed to close producer: %w", err)
	}

	for topic, consumer := range km.consumers {
		if err := consumer.Close(); err != nil {
			return fmt.Errorf("failed to close consumer for topic %s: %w", topic, err)
		}
	}

	return nil
}
