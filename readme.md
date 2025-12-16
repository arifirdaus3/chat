# Task 1 (Chat System Design)
## Tech Stack

Language: Golang

- Good memory efficiency
Goroutines use small, dynamically growing stacks, allowing thousands of concurrent WebSocket connections without excessive memory overhead.
- Low CPU usage
Go is optimized for IO-bound workloads. The runtime efficiently parks goroutines while waiting on network IO, minimizing CPU usage when connections are idle.
- **High throughput**
Go’s networking stack and scheduler efficiently handle large numbers of concurrent connections, enabling fast message delivery and fan-out across rooms.

Pubsub: Kafka

- Horizontal scalability
- Message consistency and ordering
- Durability and fault tolerance

Protocol: Websocket

- Full-duplex, real-time communication
- Low latency, minimal overhead
- Efficient resource usage at scale

Database: 

- Postgresql for relation data
    - Strong consistency and transactions
    - Relational
- Cassandra to store chat
    - Horizontal scalability by design
    - High availability and fault tolerance
    - Write-optimized for message streams (High Throughput)

## Data Relation

![data-relation.png](./docs/images/data-relation.png)

```sql
Table users {
  id uuid [pk]
  name text
  email text
  created_at timestamptz
  updated_at timestamptz
  deleted_at timestamptz
}

Table channels {
  id uuid [pk]
  name text
  description text
  type text
  created_at timestamptz
  updated_at timestamptz
  deleted_at timestamptz
}

Table user_channels {
  id uuid [pk]
  user_id uuid
  channel_id uuid
  last_read_chat_id uuid
  created_at timestamptz
}

Table chats {
  id uuid [pk]
  user_id uuid
  channel_id uuid
  message jsonb
  created_at timestamptz
  updated_at timestamptz
  deleted_at timestamptz
}

Ref: user_channels.user_id > users.id
Ref: user_channels.channel_id > channels.id
Ref: user_channels.last_read_chat_id > chats.id
Ref: chat.user_id > users.id
Ref: chat.channel_id > channels.id
```

### Users

Stores user account information

### Channels

Stores communication channels for both direct and group conversations. 
• `type` (text): Channel type - either "direct" (1-on-1) or "group"

### User Channels

Junction table managing user access to channels and tracking read status.

**Purpose:**

- Controls channel access authorization
- Tracks user's last read message for unread indicators

### Chats

Stores all chat messages with flexible JSON-based content structure.

**Note:** The `message` field uses JSONB for extensibility, supporting various content types (text, attachments, rich media, etc.)

## Data Flow: A message is sent and received (for chat)

### Connect To Kafka

![image.png](./docs/images/connect-to-kafka-sequence.png)
![image.png](./docs/images/connect-to-kafka-diagram.png)


Each Golang Service that connect to kafka will be in different consumer group so it will always get message when there is message that being published.

### User Connect To Websocket

![image.png](./docs/images/connect-to-kafka-sequence.png)
![image.png](./docs/images/connect-to-kafka-diagram.png)


For simplicity, we only use 1 service to keep the session and verify user, in production we can split to microservices, let say user and chat.

### Send Message

![image.png](./docs/images/send-message-sequence.png)
![image.png](./docs/images/send-message-diagram.png)


### Receive Message

![image.png](./docs/images/receive-message-sequence.png)
![image.png](./docs/images/receive-message-diagram.png)


### Full Data Flow

![image.png](./docs/images/full-flow-diagram.png)

## Scaling and Mitigation

### Horizontal Scaling

**WebSocket Layer:**

- Deploy multiple Golang WebSocket instances behind the API Gateway
- Each instance subscribes to Kafka

**Kafka:**

- Scale consumer groups - each WebSocket instance is a consumer in the group
- Increase partition count as traffic grows

**Cassandra:**

- Partition messages by chat_id + time_bucket for even distribution
- Replication factor of 3+ across multiple data centers

**API Gateway:**

- Use cloud load balancers (AWS ALB, GCP Load Balancer) with health checks
- Connection draining on instance shutdown (30-60s grace period)

### Fault Tolerance

**Node Crashes:**

- Health checks every 10-30s to detect failed instances
- Auto-restart with orchestration (Kubernetes, ECS)
- Client automatic reconnection with exponential backoff (1s, 2s, 4s, 8s...)
- Add graceful shutdown

**Connection Loss:**

- Client-side: Store last received message ID, request missed messages on reconnect
- Server-side: Keep message buffer in Kafka (retention 7+ days) for replay
- Implement heartbeat/ping-pong every 30s to detect dead connections
- Circuit breaker pattern for downstream dependencies (PostgreSQL, Cassandra)

**Message Delivery:**

- At-least-once delivery guarantee via Kafka acknowledgments

### Load Balancing

- Use distributed websocket and API Gateway for load balancing the distributed websocket

## Further Consideration

- Add distributed monitoring system (logger, metric, tracer)
- Split to microservices and communicate through gRPC (single responsibility)
- Optimize config for postgresql, cassandra, and Kafka.

# Task 2 (Chat Client Library)

A simple and efficient Go WebSocket client package for real-time messaging.

## Installation

```bash
go get github.com/arifirdaus3/chat
```

## Usage

### Basic Example

```go
package main

import (
    "fmt"
    "github.com/arifirdaus3/chat"
)

func main() {
    // Create a new chat client
    client, err := chat.NewChat(chat.Config{
        APIKey:   "your-api-key",
        Endpoint: "ws://localhost:8080/ws",
    })
    if err != nil {
        panic(err)
    }
    defer client.Close()

    // Send a message
    err = client.SendMessage("channel1", "Hello, World!")
    if err != nil {
        panic(err)
    }
    
    fmt.Println("Message sent successfully!")
}
```
## Examples

You can try the example implementation included in this package:

### Running the Server

First, start the WebSocket server:

```bash
go run ./example/server/main.go
```

The server will start on `ws://localhost:8080/ws` and accept connections with the API key `test`.

### Running the Client

In a separate terminal, run the client:

```bash
go run ./example/client/main.go
```

The client will connect to the server and send 1000 messages across two concurrent connections.

### Example Structure

```
example/
├── server/
│   └── main.go    # WebSocket server implementation
└── client/
    └── main.go    # Client usage example
```

## Testing

Run the unit tests:

```bash
go test -v
```

Run tests with coverage:

```bash
go test -v -cover
```

Current test coverage: **91.7%**

## Author

[@arifirdaus3](https://github.com/arifirdaus3)
