package main

import (
	"log"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

func main() {
	log.Println("Hello Producer")

	p, err := kafka.NewProducer(&kafka.ConfigMap{"bootstrap.servers": "localhost:9092"})
	if err != nil {
		panic(err)
	}

	defer p.Close()

	go func () {
		for e := range p.Events() {
			switch ev := e.(type){
			case *kafka.Message:
				// Message delivery report
				if ev.TopicPartition.Error != nil {
					log.Printf("Delivery failed: %v\n", ev.TopicPartition)
				} else { 
					log.Printf("Delivered message to %v\n", ev.TopicPartition)
				}
			case kafka.Error:
				// Basic client instance-level error (broker failure, auth issues,etc.)
				// Errors must be informational. 
				log.Printf("Error :%v\n", ev)
			}
		}
	}()

	// Produce messages to topic (ASYNC)
	topic := "MyTopic"
	p.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{Topic: &topic, Partition: kafka.PartitionAny},
		Value: 				[]byte("Hello From Go Producer!"),
	}, nil)

	// Wait for message deliveries before shutting down. 
	p.Flush(15 * 1000)
}	