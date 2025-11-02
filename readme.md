# Systems at Scale

A collection of distributed systems algorithms and implementations, designed for understanding and building scalable systems.

## Overview

This repository contains implementations of various distributed systems concepts and algorithms commonly used in large-scale applications. Each implementation focuses on practical, working code that demonstrates core principles.

## Projects

### Consistent Hashing

**Location:** `hashing/consistent-hashing/`

A Go implementation of consistent hashing, a distributed hashing scheme used in distributed caching systems, load balancers, and distributed storage systems.

#### Features

- **Hash Ring**: Circular linked list implementation representing the hash ring
- **Server Management**: Dynamic addition and removal of cache servers
- **Key-Value Storage**: Per-user key-value storage distributed across servers
- **Data Migration**: Automatic data redistribution when servers are removed

#### Architecture

The implementation uses:
- A circular hash ring (`HashRing`) where each node represents a cache server
- Server stores (`ServerStore`) that map user IDs to their key-value data
- Hash function that distributes users across available servers using modulo operation
- Server naming convention: `c0`, `c1`, `c2`, etc.

#### How It Works

1. **Initialization**: Create a hash ring with multiple cache servers
2. **Setting Keys**: Keys are stored on servers based on user ID hash
3. **Getting Keys**: Keys are retrieved from the server determined by user ID hash
4. **Server Removal**: When a server is removed, its data is migrated to the next available server

#### Usage

```bash
cd hashing
go run main.go
```

The demo will:
- Initialize 5 cache servers (c0-c4)
- Store random key-value pairs for 10 different users
- Retrieve a value for demonstration
- Remove a server and show data migration
- Attempt retrieval again after server removal

#### Code Structure

```
hashing/
├── consistent-hashing/
│   └── consistent-hashing.go  # Core implementation
├── main.go                     # Entry point
└── go.mod                      # Go module definition
```

## Requirements

- Go 1.24.4 or higher

## Future Additions

This repository will continue to grow with more distributed systems implementations:
- Load balancing algorithms
- Consensus algorithms (Raft, Paxos)
- Distributed locking
- Message queues
- Replication strategies
- And more...

## Contributing

Contributions are welcome! This is a learning repository focused on understanding systems at scale through practical implementations.

- Ankit Ydv 😎