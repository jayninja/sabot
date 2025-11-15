package client

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"net"
	"strconv"

	"sabot/pkg/common"
)

// Client represents a Sabot client
type Client struct {
	ID           int
	Identifier   string
	PublicKey    []byte
	PrivateKey   []byte
	ServerAddrs  []string
	PIRParams    *common.PIRPublicParams
	TotalClients int
	SendRate     int // Number of clients to contact per round
	ReceiveRate  int // Number of notifications to process per round
}

// ClientContact represents contact information for another client
type ClientContact struct {
	ID         int
	Identifier string
	PublicKey  []byte
}

// NewClient creates a new client instance
func NewClient(identifier string, serverAddrs []string) (*Client, error) {
	if len(serverAddrs) != common.NumServers {
		return nil, fmt.Errorf("expected %d server addresses, got %d", common.NumServers, len(serverAddrs))
	}

	// Generate a real key pair
	publicKey, privateKey, err := generateKeyPair()
	if err != nil {
		return nil, fmt.Errorf("failed to generate key pair: %w", err)
	}

	return &Client{
		Identifier:   identifier,
		PublicKey:    publicKey,
		PrivateKey:   privateKey,
		ServerAddrs:  serverAddrs,
		SendRate:     1, // Default: contact 1 client per round
		ReceiveRate:  1, // Default: process 1 notification per round
	}, nil
}

// Register registers the client with all servers
func (c *Client) Register() error {
	for i, serverAddr := range c.ServerAddrs {
		if err := c.registerWithServer(i, serverAddr); err != nil {
			return fmt.Errorf("failed to register with server %d: %w", i, err)
		}
	}

	// Set up the PIR database with the client's information
	if err := c.setupPIRDatabase(); err != nil {
		return fmt.Errorf("failed to set up PIR database: %w", err)
	}

	// Get PIR public parameters from the first server
	if err := c.getPIRPublicParams(); err != nil {
		return fmt.Errorf("failed to get PIR public parameters: %w", err)
	}

	fmt.Printf("Successfully registered with ID: %d\n", c.ID)
	return nil
}

// setupPIRDatabase sets up the PIR database on all servers
func (c *Client) setupPIRDatabase() error {
	// Create a list of clients (just this client for now)
	clients := []*common.ClientInfo{
		{
			ID:         c.ID,
			Identifier: c.Identifier,
			PublicKey:  c.PublicKey,
		},
	}

	// Send the setup request to all servers
	for i, serverAddr := range c.ServerAddrs {
		conn, err := net.Dial("tcp", serverAddr)
		if err != nil {
			return fmt.Errorf("failed to connect to server %d: %w", i, err)
		}
		defer conn.Close()

		req := common.SetupPIRDatabaseRequest{
			Clients: clients,
		}

		reqBytes, err := json.Marshal(req)
		if err != nil {
			return fmt.Errorf("failed to marshal setup PIR database request: %w", err)
		}

		msg := common.Message{
			Type:    common.SetupPIRDatabase,
			Payload: reqBytes,
		}

		encoder := json.NewEncoder(conn)
		decoder := json.NewDecoder(conn)

		if err := encoder.Encode(msg); err != nil {
			return fmt.Errorf("failed to encode message: %w", err)
		}

		var resp common.SetupPIRDatabaseResponse
		if err := decoder.Decode(&resp); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}

		if !resp.Success {
			return fmt.Errorf("failed to set up PIR database on server %d", i)
		}
	}

	return nil
}

// registerWithServer registers the client with a specific server
func (c *Client) registerWithServer(serverID int, serverAddr string) error {
	conn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		return fmt.Errorf("failed to connect to server: %w", err)
	}
	defer conn.Close()

	req := common.RegistrationRequest{
		Identifier: c.Identifier,
		PublicKey:  c.PublicKey,
	}

	reqBytes, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal registration request: %w", err)
	}

	msg := common.Message{
		Type:    common.Register,
		Payload: reqBytes,
	}

	encoder := json.NewEncoder(conn)
	decoder := json.NewDecoder(conn)

	if err := encoder.Encode(msg); err != nil {
		return fmt.Errorf("failed to encode message: %w", err)
	}

	var resp common.RegistrationResponse
	if err := decoder.Decode(&resp); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("registration failed")
	}

	// Store the client ID from the first server
	if serverID == 0 {
		c.ID = resp.ClientID
	} else if c.ID != resp.ClientID {
		return fmt.Errorf("server %d assigned different client ID: %d (expected %d)", serverID, resp.ClientID, c.ID)
	}

	return nil
}

// getPIRPublicParams retrieves the PIR public parameters from the first server
func (c *Client) getPIRPublicParams() error {
	conn, err := net.Dial("tcp", c.ServerAddrs[0])
	if err != nil {
		return fmt.Errorf("failed to connect to server: %w", err)
	}
	defer conn.Close()

	req := common.GetPIRPublicParamsRequest{}
	reqBytes, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal get PIR public params request: %w", err)
	}

	msg := common.Message{
		Type:    common.GetPIRPublicParams,
		Payload: reqBytes,
	}

	encoder := json.NewEncoder(conn)
	decoder := json.NewDecoder(conn)

	if err := encoder.Encode(msg); err != nil {
		return fmt.Errorf("failed to encode message: %w", err)
	}

	var resp common.GetPIRPublicParamsResponse
	if err := decoder.Decode(&resp); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	c.PIRParams = resp.Params
	return nil
}

// SenderRetrieval performs the sender retrieval phase of the Sabot protocol
func (c *Client) SenderRetrieval(identifiers []string) ([]ClientContact, error) {
	if len(identifiers) > c.SendRate {
		return nil, fmt.Errorf("too many identifiers: got %d, max %d", len(identifiers), c.SendRate)
	}

	// Pad with own identifier if needed
	for len(identifiers) < c.SendRate {
		identifiers = append(identifiers, c.Identifier)
	}

	contacts := make([]ClientContact, 0, len(identifiers))

	// For each identifier, perform PIR to get the client's information
	for _, identifier := range identifiers {
		contact, err := c.retrieveByIdentifier(identifier)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve client by identifier %s: %w", identifier, err)
		}
		contacts = append(contacts, *contact)
	}

	return contacts, nil
}

// retrieveByIdentifier retrieves a client's information by identifier using PIR
func (c *Client) retrieveByIdentifier(identifier string) (*ClientContact, error) {
	// Create a PIR query for the identifier
	// In a real implementation, this would use the PIR public parameters
	// For simplicity, we're using a mock PIR database on the server
	db := common.NewPIRDatabase()
	var state *common.PIRState
	var query *common.PIRQuery
	var err error
	state, query, err = common.GenerateKeywordPIRQuery(identifier, db, len(c.ServerAddrs))
	if err != nil {
		return nil, fmt.Errorf("failed to generate PIR query: %w", err)
	}

	// Send the query to each server and collect the answers
	answers := make([]*common.PIRAnswer, len(c.ServerAddrs))
	for i, serverAddr := range c.ServerAddrs {
		conn, err := net.Dial("tcp", serverAddr)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to server %d: %w", i, err)
		}
		defer conn.Close()

		req := common.SenderRetrievalRequest{
			Query: &common.PIRQuery{
				Shares: query.Shares,
			},
		}

		reqBytes, err := json.Marshal(req)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal sender retrieval request: %w", err)
		}

		msg := common.Message{
			Type:    common.SenderRetrieval,
			Payload: reqBytes,
		}

		encoder := json.NewEncoder(conn)
		decoder := json.NewDecoder(conn)

		if err := encoder.Encode(msg); err != nil {
			return nil, fmt.Errorf("failed to encode message: %w", err)
		}

		var resp common.SenderRetrievalResponse
		if err := decoder.Decode(&resp); err != nil {
			return nil, fmt.Errorf("failed to decode response: %w", err)
		}

		answers[i] = resp.Answer
	}

	// Reconstruct the result from the answers
	result, err := common.ReconstructPIRResult(state, answers)
	if err != nil {
		return nil, fmt.Errorf("failed to reconstruct PIR result: %w", err)
	}

	// Parse the result
	// Format: <id><identifier><public key>
	// For simplicity, we'll assume the result is correctly formatted
	// In a real implementation, we would need to parse the result more carefully
	if len(result) < 4 { // Minimum length for a valid result
		return nil, fmt.Errorf("invalid PIR result: too short")
	}

	// Extract the client ID (first byte)
	id := int(result[0])

	// Extract the identifier (next bytes until null terminator)
	var identifierEnd int
	for identifierEnd = 1; identifierEnd < len(result); identifierEnd++ {
		if result[identifierEnd] == 0 {
			break
		}
	}
	extractedIdentifier := string(result[1:identifierEnd])

	// Extract the public key (remaining bytes)
	publicKey := result[identifierEnd+1:]

	return &ClientContact{
		ID:         id,
		Identifier: extractedIdentifier,
		PublicKey:  publicKey,
	}, nil
}

// SenderNotification performs the sender notification phase of the Sabot protocol
func (c *Client) SenderNotification(contacts []ClientContact) error {
	// Create a notification vector
	vector := make([]byte, c.TotalClients)
	
	// Set bits for the clients we want to contact
	for _, contact := range contacts {
		if contact.ID > 0 && contact.ID <= c.TotalClients {
			vector[contact.ID-1] = 1
		}
	}

	// Generate shares of the notification vector
	shares, err := common.GenerateShares(vector, len(c.ServerAddrs))
	if err != nil {
		return fmt.Errorf("failed to generate shares: %w", err)
	}

	// Send each share to the corresponding server
	for i, serverAddr := range c.ServerAddrs {
		conn, err := net.Dial("tcp", serverAddr)
		if err != nil {
			return fmt.Errorf("failed to connect to server %d: %w", i, err)
		}
		defer conn.Close()

		req := common.NotificationShareRequest{
			ClientID: c.ID,
			Share:    shares[i],
		}

		reqBytes, err := json.Marshal(req)
		if err != nil {
			return fmt.Errorf("failed to marshal sender notification request: %w", err)
		}

		msg := common.Message{
			Type:    common.SenderNotification,
			Payload: reqBytes,
		}

		encoder := json.NewEncoder(conn)
		decoder := json.NewDecoder(conn)

		if err := encoder.Encode(msg); err != nil {
			return fmt.Errorf("failed to encode message: %w", err)
		}

		var resp map[string]bool
		if err := decoder.Decode(&resp); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}

		if !resp["success"] {
			return fmt.Errorf("failed to send notification to server %d", i)
		}
	}

	return nil
}

// ReceiverRetrieval performs the receiver retrieval phase of the Sabot protocol
func (c *Client) ReceiverRetrieval() ([]int, error) {
	// Get notification shares from all servers
	senderIndices := make([]int, 0)
	
	// For each server, get the sender notification shares
	for i, serverAddr := range c.ServerAddrs {
		conn, err := net.Dial("tcp", serverAddr)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to server %d: %w", i, err)
		}
		defer conn.Close()

		// Get the client's row from the sender matrix
		// In a real implementation, this would be done using PIR
		// For simplicity, we're using a direct request
		msg := common.Message{
			Type:    common.GetNotifications,
			Payload: []byte(strconv.Itoa(c.ID)),
		}

		encoder := json.NewEncoder(conn)
		decoder := json.NewDecoder(conn)

		if err := encoder.Encode(msg); err != nil {
			return nil, fmt.Errorf("failed to encode message: %w", err)
		}

		var resp common.NotificationResult
		if err := decoder.Decode(&resp); err != nil {
			return nil, fmt.Errorf("failed to decode response: %w", err)
		}

		// In a real implementation, this would be the share of the notification vector
		// For simplicity, we're using the sender IDs directly
		senderIndices = append(senderIndices, resp.SenderIDs...)
	}

	// Limit the number of indices to the receive rate
	if len(senderIndices) > c.ReceiveRate {
		// Randomly select indices
		// For simplicity, we'll just take the first c.ReceiveRate indices
		senderIndices = senderIndices[:c.ReceiveRate]
	}

	return senderIndices, nil
}

// ReceiverNotification performs the receiver notification phase of the Sabot protocol
func (c *Client) ReceiverNotification(senderIndices []int) error {
	// Create a notification vector
	vector := make([]byte, c.TotalClients)
	
	// Set bits for the clients we want to acknowledge
	for _, index := range senderIndices {
		if index > 0 && index <= c.TotalClients {
			vector[index-1] = 1
		}
	}

	// Generate shares of the notification vector
	shares, err := common.GenerateShares(vector, len(c.ServerAddrs))
	if err != nil {
		return fmt.Errorf("failed to generate shares: %w", err)
	}

	// Send each share to the corresponding server
	for i, serverAddr := range c.ServerAddrs {
		conn, err := net.Dial("tcp", serverAddr)
		if err != nil {
			return fmt.Errorf("failed to connect to server %d: %w", i, err)
		}
		defer conn.Close()

		req := common.NotificationShareRequest{
			ClientID: c.ID,
			Share:    shares[i],
		}

		reqBytes, err := json.Marshal(req)
		if err != nil {
			return fmt.Errorf("failed to marshal receiver notification request: %w", err)
		}

		msg := common.Message{
			Type:    common.ReceiverNotification,
			Payload: reqBytes,
		}

		encoder := json.NewEncoder(conn)
		decoder := json.NewDecoder(conn)

		if err := encoder.Encode(msg); err != nil {
			return fmt.Errorf("failed to encode message: %w", err)
		}

		var resp map[string]bool
		if err := decoder.Decode(&resp); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}

		if !resp["success"] {
			return fmt.Errorf("failed to send notification to server %d", i)
		}
	}

	return nil
}

// LookupByIdentifier looks up a client by their identifier (e.g., email)
// This is a legacy method that doesn't use PIR
func (c *Client) LookupByIdentifier(identifier string) (*common.ClientInfo, error) {
	conn, err := net.Dial("tcp", c.ServerAddrs[0])
	if err != nil {
		return nil, fmt.Errorf("failed to connect to server: %w", err)
	}
	defer conn.Close()

	req := common.RetrievalRequest{
		Query: identifier,
	}

	reqBytes, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal retrieval request: %w", err)
	}

	msg := common.Message{
		Type:    common.RetrieveClientByIdentifier,
		Payload: reqBytes,
	}

	encoder := json.NewEncoder(conn)
	decoder := json.NewDecoder(conn)

	if err := encoder.Encode(msg); err != nil {
		return nil, fmt.Errorf("failed to encode message: %w", err)
	}

	var resp common.RetrievalResponse
	if err := decoder.Decode(&resp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("client not found")
	}

	return resp.ClientInfo, nil
}

// LookupByIndex looks up a client by their index/ID
// This is a legacy method that doesn't use PIR
func (c *Client) LookupByIndex(index int) (*common.ClientInfo, error) {
	conn, err := net.Dial("tcp", c.ServerAddrs[0])
	if err != nil {
		return nil, fmt.Errorf("failed to connect to server: %w", err)
	}
	defer conn.Close()

	req := common.RetrievalRequest{
		Query: strconv.Itoa(index),
	}

	reqBytes, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal retrieval request: %w", err)
	}

	msg := common.Message{
		Type:    common.RetrieveClientByIndex,
		Payload: reqBytes,
	}

	encoder := json.NewEncoder(conn)
	decoder := json.NewDecoder(conn)

	if err := encoder.Encode(msg); err != nil {
		return nil, fmt.Errorf("failed to encode message: %w", err)
	}

	var resp common.RetrievalResponse
	if err := decoder.Decode(&resp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("client not found")
	}

	return resp.ClientInfo, nil
}

// SendNotification notifies another client of interest to communicate
// This is a legacy method that doesn't use the Sabot protocol
func (c *Client) SendNotification(recipientID int, totalClients int) error {
	conn, err := net.Dial("tcp", c.ServerAddrs[0])
	if err != nil {
		return fmt.Errorf("failed to connect to server: %w", err)
	}
	defer conn.Close()

	// Create notification vector
	vector := make([]byte, totalClients)
	if recipientID > 0 && recipientID <= totalClients {
		vector[recipientID-1] = 1 // Set bit for recipient
	}

	notif := common.NotificationVector{
		SenderID: c.ID,
		Vector:   vector,
	}

	notifBytes, err := json.Marshal(notif)
	if err != nil {
		return fmt.Errorf("failed to marshal notification: %w", err)
	}

	msg := common.Message{
		Type:    common.SendNotification,
		Payload: notifBytes,
	}

	encoder := json.NewEncoder(conn)
	decoder := json.NewDecoder(conn)

	if err := encoder.Encode(msg); err != nil {
		return fmt.Errorf("failed to encode message: %w", err)
	}

	var resp map[string]bool
	if err := decoder.Decode(&resp); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	if !resp["success"] {
		return fmt.Errorf("failed to send notification")
	}

	return nil
}

// CheckNotifications checks who wants to communicate with this client
// This is a legacy method that doesn't use the Sabot protocol
func (c *Client) CheckNotifications() ([]int, error) {
	conn, err := net.Dial("tcp", c.ServerAddrs[0])
	if err != nil {
		return nil, fmt.Errorf("failed to connect to server: %w", err)
	}
	defer conn.Close()

	msg := common.Message{
		Type:    common.GetNotifications,
		Payload: []byte(strconv.Itoa(c.ID)),
	}

	encoder := json.NewEncoder(conn)
	decoder := json.NewDecoder(conn)

	if err := encoder.Encode(msg); err != nil {
		return nil, fmt.Errorf("failed to encode message: %w", err)
	}

	var result common.NotificationResult
	if err := decoder.Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result.SenderIDs, nil
}

// generateKeyPair generates an RSA key pair
func generateKeyPair() ([]byte, []byte, error) {
	// Generate a new RSA key pair
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, nil, err
	}

	// Convert the private key to PKCS#1 DER format
	privateKeyBytes := x509.MarshalPKCS1PrivateKey(privateKey)

	// Convert the public key to PKCS#1 DER format
	publicKeyBytes := x509.MarshalPKCS1PublicKey(&privateKey.PublicKey)

	return publicKeyBytes, privateKeyBytes, nil
}
