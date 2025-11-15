package server

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"log"
	"net"
	"strconv"
	"sync"

	"sabot/pkg/common"
)

// Server represents a Sabot server
type Server struct {
	clients             map[int]*common.ClientInfo    // Clients by ID
	clientsByEmail      map[string]*common.ClientInfo // Clients by email
	senderMatrix        [][]common.XSSShare           // Sender notification matrix shares
	receiverMatrix      [][]common.XSSShare           // Receiver notification matrix shares
	indexPIRDatabase    *common.PIRDatabase           // PIR database for index-based queries
	keywordPIRDatabase  *common.PIRDatabase           // PIR database for keyword-based queries
	pirPublicParams     *common.PIRPublicParams       // Public parameters for PIR
	serverID            int                           // ID of this server (0-based)
	nextClientID        int
	mu                  sync.RWMutex
}

// NewServer creates a new server instance
func NewServer(serverID int) *Server {
	return &Server{
		clients:            make(map[int]*common.ClientInfo),
		clientsByEmail:     make(map[string]*common.ClientInfo),
		indexPIRDatabase:   common.NewPIRDatabase(),
		keywordPIRDatabase: common.NewPIRDatabase(),
		pirPublicParams:    &common.PIRPublicParams{},
		serverID:           serverID,
		nextClientID:       1, // Start IDs at 1
	}
}

// Run starts the server
func (s *Server) Run() {
	// Use different ports for each server
	port := common.ServerPort
	if s.serverID > 0 {
		// Convert port to int, add server ID, convert back to string
		portInt, _ := strconv.Atoi(common.ServerPort)
		port = strconv.Itoa(portInt + s.serverID)
	}

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	defer listener.Close()

	log.Printf("Server %d listening on port %s", s.serverID, port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}

		go s.handleConnection(conn)
	}
}

// handleConnection processes client connections
func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	decoder := json.NewDecoder(conn)
	encoder := json.NewEncoder(conn)

	var msg common.Message
	if err := decoder.Decode(&msg); err != nil {
		log.Printf("Error decoding message: %v", err)
		return
	}

	switch msg.Type {
	case common.Register:
		s.handleRegistration(encoder, msg.Payload)
	case common.RetrieveClientByIdentifier:
		s.handleRetrieveByIdentifier(encoder, msg.Payload)
	case common.RetrieveClientByIndex:
		s.handleRetrieveByIndex(encoder, msg.Payload)
	case common.SendNotification:
		s.handleSendNotification(encoder, msg.Payload)
	case common.GetNotifications:
		s.handleGetNotifications(encoder, msg.Payload)
	case common.SetupPIRDatabase:
		s.handleSetupPIRDatabase(encoder, msg.Payload)
	case common.GetPIRPublicParams:
		s.handleGetPIRPublicParams(encoder, msg.Payload)
	case common.SenderRetrieval:
		s.handleSenderRetrieval(encoder, msg.Payload)
	case common.SenderNotification:
		s.handleSenderNotification(encoder, msg.Payload)
	case common.ReceiverRetrieval:
		s.handleReceiverRetrieval(encoder, msg.Payload)
	case common.ReceiverNotification:
		s.handleReceiverNotification(encoder, msg.Payload)
	default:
		log.Printf("Unknown message type: %d", msg.Type)
	}
}

// handleRegistration registers a new client
func (s *Server) handleRegistration(encoder *json.Encoder, payload []byte) {
	var req common.RegistrationRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		log.Printf("Error unmarshaling registration request: %v", err)
		encoder.Encode(common.RegistrationResponse{Success: false})
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if client already exists
	if _, exists := s.clientsByEmail[req.Identifier]; exists {
		encoder.Encode(common.RegistrationResponse{Success: false})
		return
	}

	// Create new client
	clientID := s.nextClientID
	s.nextClientID++

	client := &common.ClientInfo{
		ID:         clientID,
		Identifier: req.Identifier,
		PublicKey:  req.PublicKey,
	}

	// Store client
	s.clients[clientID] = client
	s.clientsByEmail[req.Identifier] = client

	log.Printf("Registered client %s with ID %d", req.Identifier, clientID)
	encoder.Encode(common.RegistrationResponse{
		ClientID: clientID,
		Success:  true,
	})
}

// handleRetrieveByIdentifier retrieves client info by identifier (e.g., email)
func (s *Server) handleRetrieveByIdentifier(encoder *json.Encoder, payload []byte) {
	var req common.RetrievalRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		log.Printf("Error unmarshaling retrieval request: %v", err)
		encoder.Encode(common.RetrievalResponse{Success: false})
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	client, exists := s.clientsByEmail[req.Query]
	if !exists {
		encoder.Encode(common.RetrievalResponse{Success: false})
		return
	}

	// In a real implementation, this would use PIR to protect the privacy of the query
	encoder.Encode(common.RetrievalResponse{
		ClientInfo: client,
		Success:    true,
	})
}

// handleRetrieveByIndex retrieves client info by index/ID
func (s *Server) handleRetrieveByIndex(encoder *json.Encoder, payload []byte) {
	var req common.RetrievalRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		log.Printf("Error unmarshaling retrieval request: %v", err)
		encoder.Encode(common.RetrievalResponse{Success: false})
		return
	}

	clientID, err := strconv.Atoi(req.Query)
	if err != nil {
		encoder.Encode(common.RetrievalResponse{Success: false})
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	client, exists := s.clients[clientID]
	if !exists {
		encoder.Encode(common.RetrievalResponse{Success: false})
		return
	}

	// In a real implementation, this would use PIR to protect the privacy of the query
	encoder.Encode(common.RetrievalResponse{
		ClientInfo: client,
		Success:    true,
	})
}

// handleSendNotification processes a notification vector from a client
func (s *Server) handleSendNotification(encoder *json.Encoder, payload []byte) {
	var notif common.NotificationVector
	if err := json.Unmarshal(payload, &notif); err != nil {
		log.Printf("Error unmarshaling notification: %v", err)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// This is the legacy implementation
	// In the Sabot protocol, we use XOR secret sharing and notification matrices
	encoder.Encode(map[string]bool{"success": true})
}

// handleGetNotifications retrieves notifications for a client
func (s *Server) handleGetNotifications(encoder *json.Encoder, payload []byte) {
	_, err := strconv.Atoi(string(payload))
	if err != nil {
		log.Printf("Error parsing client ID: %v", err)
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	// This is the legacy implementation
	// In the Sabot protocol, we use XOR secret sharing and notification matrices
	result := &common.NotificationResult{
		SenderIDs: []int{},
	}

	encoder.Encode(result)
}

// handleSetupPIRDatabase sets up the PIR databases
func (s *Server) handleSetupPIRDatabase(encoder *json.Encoder, payload []byte) {
	var req common.SetupPIRDatabaseRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		log.Printf("Error unmarshaling setup PIR database request: %v", err)
		encoder.Encode(common.SetupPIRDatabaseResponse{Success: false})
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Reset databases
	s.indexPIRDatabase = common.NewPIRDatabase()
	s.keywordPIRDatabase = common.NewPIRDatabase()

	// Add clients to databases
	for _, client := range req.Clients {
		// For index database: store client identifier and public key
		record := append([]byte(client.Identifier), client.PublicKey...)
		s.indexPIRDatabase.AddRecord(record, "")

		// For keyword database: store client ID, identifier, and public key
		idBytes := []byte(strconv.Itoa(client.ID))
		record = append(idBytes, []byte(client.Identifier)...)
		record = append(record, client.PublicKey...)
		s.keywordPIRDatabase.AddRecord(record, client.Identifier)
	}

	// Initialize notification matrices
	numClients := len(req.Clients)
	s.senderMatrix = make([][]common.XSSShare, numClients)
	s.receiverMatrix = make([][]common.XSSShare, numClients)
	for i := 0; i < numClients; i++ {
		s.senderMatrix[i] = make([]common.XSSShare, numClients)
		s.receiverMatrix[i] = make([]common.XSSShare, numClients)
	}

	// Generate public parameters for PIR
	// In a real implementation, this would be more sophisticated
	s.pirPublicParams = &common.PIRPublicParams{
		IndexParams:   []byte("index-params"),
		KeywordParams: []byte("keyword-params"),
	}

	encoder.Encode(common.SetupPIRDatabaseResponse{Success: true})
}

// handleGetPIRPublicParams returns the public parameters for PIR
func (s *Server) handleGetPIRPublicParams(encoder *json.Encoder, payload []byte) {
	var req common.GetPIRPublicParamsRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		log.Printf("Error unmarshaling get PIR public params request: %v", err)
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	encoder.Encode(common.GetPIRPublicParamsResponse{
		Params: s.pirPublicParams,
	})
}

// handleSenderRetrieval processes a sender retrieval request
func (s *Server) handleSenderRetrieval(encoder *json.Encoder, payload []byte) {
	var req common.SenderRetrievalRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		log.Printf("Error unmarshaling sender retrieval request: %v", err)
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	// Process the PIR query
	if len(req.Query.Shares) <= s.serverID || req.Query.Shares[s.serverID] == nil {
		log.Printf("Invalid PIR query: missing share for server %d", s.serverID)
		return
	}

	answer, err := common.ProcessPIRQuery(s.keywordPIRDatabase, req.Query.Shares[s.serverID])
	if err != nil {
		log.Printf("Error processing PIR query: %v", err)
		return
	}

	encoder.Encode(common.SenderRetrievalResponse{
		Answer: answer,
	})
}

// handleSenderNotification processes a sender notification request
func (s *Server) handleSenderNotification(encoder *json.Encoder, payload []byte) {
	var req common.NotificationShareRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		log.Printf("Error unmarshaling sender notification request: %v", err)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	clientID := req.ClientID
	if clientID <= 0 || clientID > len(s.senderMatrix) {
		log.Printf("Invalid client ID: %d", clientID)
		return
	}

	// Store the notification vector share in the sender matrix
	// The client's column in the matrix is their notification vector
	for i := 0; i < len(s.senderMatrix); i++ {
		if i < len(req.Share) {
			s.senderMatrix[i][clientID-1] = req.Share[i:i+1]
		}
	}

	encoder.Encode(map[string]bool{"success": true})
}

// handleReceiverRetrieval processes a receiver retrieval request
func (s *Server) handleReceiverRetrieval(encoder *json.Encoder, payload []byte) {
	var req common.ReceiverRetrievalRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		log.Printf("Error unmarshaling receiver retrieval request: %v", err)
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	// Process the PIR query
	if len(req.Query.Shares) <= s.serverID || req.Query.Shares[s.serverID] == nil {
		log.Printf("Invalid PIR query: missing share for server %d", s.serverID)
		return
	}

	answer, err := common.ProcessPIRQuery(s.indexPIRDatabase, req.Query.Shares[s.serverID])
	if err != nil {
		log.Printf("Error processing PIR query: %v", err)
		return
	}

	encoder.Encode(common.ReceiverRetrievalResponse{
		Answer: answer,
	})
}

// handleReceiverNotification processes a receiver notification request
func (s *Server) handleReceiverNotification(encoder *json.Encoder, payload []byte) {
	var req common.NotificationShareRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		log.Printf("Error unmarshaling receiver notification request: %v", err)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	clientID := req.ClientID
	if clientID <= 0 || clientID > len(s.receiverMatrix) {
		log.Printf("Invalid client ID: %d", clientID)
		return
	}

	// Store the notification vector share in the receiver matrix
	// The client's column in the matrix is their notification vector
	for i := 0; i < len(s.receiverMatrix); i++ {
		if i < len(req.Share) {
			s.receiverMatrix[i][clientID-1] = req.Share[i:i+1]
		}
	}

	encoder.Encode(map[string]bool{"success": true})
}

// GetSenderNotificationShares returns the sender notification shares for a client
func (s *Server) GetSenderNotificationShares(clientID int) []common.XSSShare {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if clientID <= 0 || clientID > len(s.senderMatrix) {
		return nil
	}

	// Return the client's row from the sender matrix
	return s.senderMatrix[clientID-1]
}

// GetReceiverNotificationShares returns the receiver notification shares for a client
func (s *Server) GetReceiverNotificationShares(clientID int) []common.XSSShare {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if clientID <= 0 || clientID > len(s.receiverMatrix) {
		return nil
	}

	// Return the client's row from the receiver matrix
	return s.receiverMatrix[clientID-1]
}

// GenerateKeyPair generates an RSA key pair for a client
func GenerateKeyPair() ([]byte, []byte, error) {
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
