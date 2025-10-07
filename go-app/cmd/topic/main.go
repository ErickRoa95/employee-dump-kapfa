package main

import (
	"context"
	"log"
	"time"

	"github.com/confluentinc/confluent-kafka-go/kafka"
)

func main(){
	a, err := kafka.NewAdminClient(&kafka.ConfigMap{"bootstrap.servers": "localhost:9092"})
	if err != nil {
		panic(err)
	}
	defer a.Close()

	// Conbtext setup 
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create Topic
	maxDur, err := time.ParseDuration("60s")
	if err != nil {
		panic("Parse duration (60s)")
	} 

	topic := "MyTopic"
	results, err := a.CreateTopics(
		ctx,
		[]kafka.TopicSpecification{{
			Topic:             topic,
			NumPartitions: 3,
			ReplicationFactor: 1}},
		//Admin Options
		kafka.SetAdminOperationTimeout(maxDur))

	if err != nil {
		panic("Failed to create Topic: " + err.Error())
	}

	// Print results from CreatTopics calll. 
	for _, result := range results {
		log.Printf("Topic: %s", result)
	}
	
}