package kafka

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	kafka "github.com/segmentio/kafka-go"
)

var (
	kafkaConsumer *kafka.Reader
	kafkaProducer *kafka.Writer
)

const (
	kafkaURL   = "localhost:9092"
	kafkaTopic = "default-topic"
)

// for consumer
func getKafkaReader(kafkaURL, topic, groupID string) *kafka.Reader {
	brokers := strings.Split(kafkaURL, ",")
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		GroupID:        groupID,
		Topic:          topic,
		MinBytes:       10e3, // 10KB
		MaxBytes:       10e6, // 10MB
		CommitInterval: time.Second,
		StartOffset:    kafka.FirstOffset,
	})
}

// for producer
func getKafkaWriter(kafkaURL, topic string) *kafka.Writer {
	return &kafka.Writer{
		Addr:     kafka.TCP(kafkaURL),
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	}
}

func InitKafka() {
	// kafkaConsumer = getKafkaReader(kafkaURL, kafkaTopic, "default-group")
	kafkaProducer = getKafkaWriter(kafkaURL, kafkaTopic)
	defer kafkaProducer.Close()

	testMessage := kafka.Message{
		Key:   []byte("action"),
		Value: []byte("buy"),
	}

	err := kafkaProducer.WriteMessages(context.Background(), testMessage)
	if err != nil {
		fmt.Printf(" Error: %s\n", err)
	}

}

type StockInfo struct {
	Message string `json:"message"`
	Type    string `json:"type"`
}

func newStock(msg string, typeMsg string) *StockInfo {
	s := StockInfo{
		Message: msg,
		Type:    typeMsg,
	}
	return &s
}

func actionStock(c *gin.Context) {

}
