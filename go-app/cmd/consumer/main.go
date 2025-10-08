package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

var(
	host = flag.String("bootstrap", "localhost:9092", "Host:port of the kafka cluster running.")
	topic = flag.String("topic", "", "Name of the KafkaTopic")
	group = flag.String("group", "p", "Consumer group id.")
)

func main(){
	flag.Parse()

	timeout := 6000 //session timeout in ms
	sigchan := make(chan os.Signal, 1)
	signal.Notify(sigchan, syscall.SIGINT, syscall.SIGTERM)

	c, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers": *host,
		"group.id": *group,
		"session.timeout.ms": timeout,
		"auto.offset.reset": "latest",
		"enable.auto.commit": true, //automatically commit offsets.
	})
	if err != nil {
		panic(err)	
	}

	log.Printf("Consumer Created: %v\n", c)

	topics := []string{*topic}
	err = c.SubscribeTopics(topics, nil)
	if err != nil {
		log.Printf("Failed to subscribe topics: " + err.Error() +"\n")
	}

	run := true
	for run {
		select{
		case sig := <-sigchan:
			log.Printf("Caugh signal %v: terminating\n", sig)
			run = false //terminate for true loop.
		default:
			ev := c.Poll(100) //poll for events to receive 100ms waiting time. 
			if ev == nil {
				continue //continue loop next iteration if no event detected. 
			}
			switch e := ev.(type){
			case *kafka.Message:
				log.Printf("Message on %s: %s\n", e.TopicPartition, string(e.Value)) // serialize message value to string.
				if e.Headers != nil {
					log.Printf("Headers: %v\n", e.Headers)
				}
				// Store offset of the message manually. Once offset is store, the library
				// take care of periodically commiting it to the broker. 
				_, err := c.StoreMessage(e) //synchronously store message offset
				if err != nil {
					//log.Printf("Failed to store offset: %v\n", err)
				}
			case kafka.Error:
				log.Printf("Error: %v\n", e)

				// Terminate if all broker are down. 
				if e.Code() == kafka.ErrAllBrokersDown {
					run = false
				}
			default:
				log.Printf("Ignored event: %v\n", e)
			}
		}
	}

	log.Printf("Closing consumer")
	c.Close()
}