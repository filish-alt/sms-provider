package utils

import (
	"context"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
)

// KafkaWriter is a global Kafka writer (producer)
var KafkaWriter *kafka.Writer

// KafkaReaders holds global Kafka readers (consumers)
var KafkaReaders map[string]*kafka.Reader

// InitKafka initializes Kafka producer and consumers
func InitKafka() {
	if AppConfig == nil {
		fmt.Println("Config not loaded, loading now...")
		LoadConfig()
	}

	// Initialize Writer (Producer)
	// We use a shared writer for all topics for efficiency if the library supports it, or separate per topic.
	// kafka-go's Writer is thread-safe and can write to multiple topics if Topic is not set in Config,
	// but usually it's better to set the topic per message or have one writer.
	// However, kafka-go Writer struct has a Topic field. If set, it's fixed. If not, it can be set per message.
	// Let's create a generic writer for now, or one for SMS.
	// For simplicity, let's create a Writer that can write to any topic (leave Topic empty in config).
	KafkaWriter = &kafka.Writer{
		Addr:     kafka.TCP(AppConfig.KafkaBrokers...),
		Balancer: &kafka.LeastBytes{},
	}

	// Initialize Readers map
	KafkaReaders = make(map[string]*kafka.Reader)
	fmt.Println("Kafka Writer initialized")
}

// GetKafkaReader creates or returns an existing reader for a topic/group
func GetKafkaReader(topic, groupID string) *kafka.Reader {
	key := fmt.Sprintf("%s-%s", topic, groupID)
	if reader, ok := KafkaReaders[key]; ok {
		return reader
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  AppConfig.KafkaBrokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})

	KafkaReaders[key] = reader
	return reader
}

// ProduceMessage sends a message to a Kafka topic
func ProduceMessage(ctx context.Context, topic string, key, value []byte) error {
	msg := kafka.Message{
		Topic: topic,
		Key:   key,
		Value: value,
		Time:  time.Now(),
	}

	return KafkaWriter.WriteMessages(ctx, msg)
}

// CloseKafka closes all Kafka connections
func CloseKafka() {
	if KafkaWriter != nil {
		if err := KafkaWriter.Close(); err != nil {
			fmt.Printf("Error closing Kafka writer: %v\n", err)
		}
	}

	for key, reader := range KafkaReaders {
		if err := reader.Close(); err != nil {
			fmt.Printf("Error closing Kafka reader %s: %v\n", key, err)
		}
	}
}
