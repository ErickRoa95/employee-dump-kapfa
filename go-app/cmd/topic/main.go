package main

import (
	"context"
	"flag"
	"log"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

// Command line flags
var (
	host        = flag.String("bootstrap", "localhost:9092", "Host:port of the kafka cluster running.")
	topic = flag.String("topic", "", "Name of the KafkaTopic")
	action 	= flag.String("action", "", "Support create/describe/delete topics actions.")
)

func main(){
	flag.Parse() //parse command line flags.

	log.Printf("=== Topic Management High-level CLI tool ===\n\n")
	log.Printf("== Kafka Host: %s\n", *host)
	log.Printf("== Topic: %s ", *topic)
	log.Printf("== Action: %s\n ", *action)

	// Create Admin Client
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

	switch *action{
	case "create":
		results, err := a.CreateTopics(
		ctx,
		[]kafka.TopicSpecification{{
			Topic:             *topic,
			NumPartitions: 3,
			ReplicationFactor: 1}},
		//Admin Options
		kafka.SetAdminOperationTimeout(maxDur))

		if err != nil {
			panic("Failed to create Topic: " + err.Error())
		}
		// Print results from CreatTopics calll. 
		for _, result := range results {
			log.Printf("Topic Created: %s", result)
		}
	case "delete":
		results, err := a.DeleteTopics(ctx, []string{*topic}, kafka.SetAdminOperationTimeout(maxDur))
		if err != nil {
			log.Fatalf("Failed to delete topics: %v\n", err)
		}

		// Print results from CreatTopics calll. 
		for _, result := range results {
			log.Printf("Topic: %s", result)
		}
	case "describe":
		// Todo something. 
	default:
		log.Fatalf("Invalid action: %s. We only support 'created', 'delete' or 'describe'\n", *action)
	}
	
	log.Println("=== Topic Management CLI tool completed ===")
}