# Sabot: Efficient and Strongly Anonymous Bootstrapping of Communication Channels

This is an implementation of the Sabot protocol as described in the paper "Sabot: Efficient and Strongly Anonymous Bootstrapping of Communication Channels" by Christoph Coijanovic, Laura Hetz, Kenneth G. Paterson, and Thorsten Strufe.

## Overview

Sabot is a protocol for anonymous bootstrapping of communication channels. It allows clients to register with a server, look up other clients, and notify them of their intent to communicate, all while preserving privacy and anonymity.

The protocol operates in four phases:
1. **Sender Retrieval**: Clients retrieve the contact information of other clients they want to contact.
2. **Sender Notification**: Clients notify the server of their intent to contact other clients.
3. **Receiver Retrieval**: Clients check if anyone wants to contact them.
4. **Receiver Notification**: Clients acknowledge the notifications they've received.

## Features

- **Strong Privacy Guarantees**: Uses Private Information Retrieval (PIR) and XOR Secret Sharing (XSS) to protect client privacy.
- **Efficient Communication**: Minimizes bandwidth overhead compared to previous solutions.
- **Anytrust Model**: Can operate in a setting where at least one server is honest-but-curious.

## Implementation

This implementation includes:

- **XOR Secret Sharing (XSS)**: For splitting notification vectors into shares.
- **Private Information Retrieval (PIR)**: For retrieving client information without revealing which client is being looked up.
- **Client and Server Components**: For the full Sabot protocol flow.

## Requirements

- Go 1.21 or later

## Building

```bash
go build -o sabot-server cmd/server/main.go
go build -o sabot-client cmd/client/main.go
```

## Running

### Server

Start at least two server instances (as required by the Sabot protocol):

```bash
# Start server 0
./sabot-server -id 0

# Start server 1
./sabot-server -id 1
```

### Client

Run the client:

```bash
./sabot-client
```

Follow the prompts to:
1. Enter the server addresses
2. Enter your identifier (e.g., email)
3. Set the total number of clients, send rate, and receive rate
4. Use the menu to interact with the Sabot protocol

## Protocol Flow

A complete protocol flow involves:

1. **Registration**: Clients register with all servers.
2. **Sender Retrieval**: Clients retrieve the contact information of other clients they want to contact.
3. **Sender Notification**: Clients notify the servers of their intent to contact other clients.
4. **Receiver Retrieval**: Clients check if anyone wants to contact them.
5. **Receiver Notification**: Clients acknowledge the notifications they've received.

## Notes

- This implementation includes both the Sabot protocol and legacy methods for comparison.
- The PIR implementation is simplified for demonstration purposes. In a production environment, a more sophisticated PIR library would be used.
- The current implementation uses RSA keys for client authentication. In a real deployment, more advanced authentication mechanisms could be used.

## References

- Coijanovic, C., Hetz, L., Paterson, K. G., & Strufe, T. (2025). Sabot: Efficient and Strongly Anonymous Bootstrapping of Communication Channels. In ACM CCS 2025.
