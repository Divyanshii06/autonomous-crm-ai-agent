package streaming

import (
	"fmt"
	"log"
	"os"

	"github.com/segmentio/kafka-go"
)

// KafkaProducer wraps Kafka producer functionality
type KafkaProducer struct {
	writer *kafka.Writer
}

// KafkaConsumer wraps Kafka consumer functionality
type KafkaConsumer struct {
	reader *kafka.Reader
}

// NewKafkaProducer creates a new Kafka producer
func NewKafkaProducer() (*KafkaProducer, error) {
	kafkaBrokers := os.Getenv("KAFKA_BROKERS")
	if kafkaBrokers == "" {
		kafkaBrokers = "localhost:9092"
	}

	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers: []string{kafkaBrokers},
		Topic:   "crm-data",
		Balancer: &kafka.LeastBytes{},
	})

	log.Printf("Kafka producer initialized with broker: %s", kafkaBrokers)
	return &KafkaProducer{writer: writer}, nil
}

// Produce sends a message to Kafka
func (kp *KafkaProducer) Produce(topic, key, value string) error {
	message := kafka.Message{
		Key:   []byte(key),
		Value: []byte(value),
	}

	if err := kp.writer.WriteMessages(message); err != nil {
		log.Printf("Error producing message: %v", err)
		return fmt.Errorf("failed to produce message: %w", err)
	}

	log.Printf("Message produced to topic %s with key %s", topic, key)
	return nil
}

// Close closes the producer
func (kp *KafkaProducer) Close() error {
	return kp.writer.Close()
}

// NewKafkaConsumer creates a new Kafka consumer
func NewKafkaConsumer() (*KafkaConsumer, error) {
	kafkaBrokers := os.Getenv("KAFKA_BROKERS")
	if kafkaBrokers == "" {
		kafkaBrokers = "localhost:9092"
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        []string{kafkaBrokers},
		Topic:          "crm-data",
		GroupID:        "apexflow-consumer-group",
		CommitInterval: 0, // Disable auto-commit
		StartOffset:    kafka.LastOffset,
	})

	log.Printf("Kafka consumer initialized with broker: %s", kafkaBrokers)
	return &KafkaConsumer{reader: reader}, nil
}

// Consume reads a message from Kafka
func (kc *KafkaConsumer) Consume() (string, string, error) {
	message, err := kc.reader.ReadMessage(nil)
	if err != nil {
		log.Printf("Error consuming message: %v", err)
		return "", "", fmt.Errorf("failed to consume message: %w", err)
	}

	key := string(message.Key)
	value := string(message.Value)
	log.Printf("Message consumed from topic %s: key=%s", message.Topic, key)
	return key, value, nil
}

// Close closes the consumer
func (kc *KafkaConsumer) Close() error {
	return kc.reader.Close()
}

// MockProduceEvent is a mock for testing
func MockProduceEvent(topic, key, value string) {
	log.Printf("[MOCK] Producing to topic: %s, key: %s, value: %s", topic, key, value)
}

// MockConsumeEvent is a mock for testing
func MockConsumeEvent(topic string) (string, string) {
	log.Printf("[MOCK] Consuming from topic: %s", topic)
	return "mock_key", "mock_value"
}
