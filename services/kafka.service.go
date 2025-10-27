package services

import (
	"log"
	"strings"
	"time"

	"github.com/IBM/sarama"
)

type KafkaService struct {
}

func EmitService(topic string, message []byte) {

	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	config.Producer.Retry.Max = 5

	producer, err := sarama.NewSyncProducer([]string{"localhost:9092"}, config)
	if err != nil {
		log.Println(err)
	}

	msg := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.StringEncoder(message),
	}

	_, _, err = producer.SendMessage(msg)
	if err != nil {
		log.Println(err)
	}
}

func (kafka *KafkaService) ConsumService(topic string, timeout time.Duration, filter string) string {
	config := sarama.NewConfig()
	consumer, err := sarama.NewConsumer([]string{"localhost:9092"}, config)
	if err != nil {
		log.Println("Error creating Kafka consumer:", err)
		return "Error: cannot connect to Kafka"
	}
	defer consumer.Close()

	partitionConsumer, err := consumer.ConsumePartition(topic, 0, sarama.OffsetOldest)
	if err != nil {
		log.Println("Error consuming partition:", err)
		return "Error: cannot consume partition"
	}
	defer partitionConsumer.Close()

	var messages []string
	timer := time.After(timeout)

	for {
		select {
		case msg := <-partitionConsumer.Messages():
			text := string(msg.Value)
			// filter pesan yang mengandung 'filter'
			if strings.Contains(text, filter) {
				messages = append(messages, text)
			}
		case <-timer:
			if len(messages) == 0 {
				return "Tidak ada notifikasi"
			}
			return strings.Join(messages, ", ")
		}
	}
}
