# employee-dump-kapfa
A simple repository to put in practice the theory on how Kafka Producers and Kafka Consumers worked.

## Pre-requisites

To be able to use Kafka there is a couple of thing that we need to do before starting kafka on CLI. 
* Install kafka using [brew.](https://learn.conduktor.io/kafka/how-to-install-apache-kafka-on-mac-with-homebrew/)
* Start Kafka using [KRAFT mode.](https://learn.conduktor.io/kafka/how-to-install-apache-kafka-on-linux-without-zookeeper-kraft-mode/)
* Please take into consideration, that the default PORT for a kafka-server is 9092.

When kafka is installed with brew, based on which chip the MacOs has, the binary files will be on a different path. 
```
# Intel Chip
/usr/local/Cellar/kafka/<VERSION>/bin

# Apple Sillicon
/opt/homebrew/Cellar/kafka/<VERSION>/bin
```

## Using Kafka CLI 

### Start Kafka Server
To start a Kafka Server, we need to format the Storage to use for topics and then start the server. This can be done with the following commands:
```
# Generate Random uuid
./kafka/<version>/bin/kafka-storage randcom-uuid
==> This will return a random UUID.

#Format storage using UUID value.
./kafka/<version>/bin/kafka-storage format
  -t <uuid>
  -c ./kafka/<version>/bin/kraft/server.properties

#Start Kafka server
./kafka/<version>/bin/kafka-server-start /config/krft/server.properties
```


### Kafka Topic

Before anything, is required to create a Topic which will be the most important component in Kafka ecosystem. 

To create a Kafka topic we use the following command
```
# Create Topic
./kafka/<version>/bin/kafka-topics
  --boostrapserver localhost:9092
  --topic MyTopic
  --create

# Describe Topic
./kafka/<version>/bin/kafka-topics
  --boostrapserver localhost:9092
  --topic MyTopic
  --describe

# Delete Topic
./kafka/<version>/bin/kafka-topics
  --boostrapserver localhost:9092
  --topic MyTopic
  --delete
```

### Kafka Producer

To start a Kafka Producer use the following  CLI command:
```
# Kafka Producer
./kafka/<version>/bin/kafka-console-producer
  --boostrap-server localhost:9092
  --topic MyTopic
  --property parse.key=true
  --property key.separator=:
```

### Kafka Consumer
To start a kafka Consumer use thje following command:
```
# Kafka Consumer
./kafka/<version>/bin/kafka-console-consumer
  --bootstrap-server localhost:9092
  --topic <topic>
  --group <groupd_id>
  --formatter kafka.tools.DefaultMessageFormatter
  --property print.timestamp=true
  --property print.key=true
  --property print.value=true
  --property print.partition=true
  --from-beginning
```

#Kafka Consumer.
To configure conumer groups with kafka CLI use the following command:
```
#Kafka Consumer Group
./kafka/<version>/bin/kafka-consumer-groups
  --bootstrap-server localhost:9092
  --group <group_id>
  --reset-offsets
  --topic <topic>
  --to_earliest
  --dry-run
  --execute
```
