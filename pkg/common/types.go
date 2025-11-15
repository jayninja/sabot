package common

const (
	ServerPort = "8080"
	NumServers = 2 // Number of servers in the Sabot protocol
)

// ClientInfo represents client registration data
type ClientInfo struct {
	ID         int
	Identifier string  // e.g., email address
	PublicKey  []byte  // Contact information for the ACN
}

// NotificationVector represents a client's notification vector (who they want to contact)
type NotificationVector struct {
	SenderID int
	Vector   []byte // Bits indicating who the client wants to contact
}

// Message types for client-server communication
type MessageType int

const (
	Register MessageType = iota
	RetrieveClientByIdentifier
	RetrieveClientByIndex
	SendNotification
	GetNotifications
	SenderRetrieval
	SenderNotification
	ReceiverRetrieval
	ReceiverNotification
	SetupPIRDatabase
	GetPIRPublicParams
)

// Message is the wrapper for all client-server communications
type Message struct {
	Type    MessageType
	Payload []byte
}

// RegistrationRequest contains data sent during registration
type RegistrationRequest struct {
	Identifier string
	PublicKey  []byte
}

// RegistrationResponse sent back to client after registration
type RegistrationResponse struct {
	ClientID int
	Success  bool
}

// RetrievalRequest for retrieving client info
type RetrievalRequest struct {
	Query string  // Either identifier or index as string
}

// RetrievalResponse containing requested client info
type RetrievalResponse struct {
	ClientInfo *ClientInfo
	Success    bool
}

// NotificationResult returned to client after checking notifications
type NotificationResult struct {
	SenderIDs []int
}

// PIRPublicParams contains the public parameters for PIR
type PIRPublicParams struct {
	IndexParams  []byte
	KeywordParams []byte
}

// SenderRetrievalRequest contains a PIR query for sender retrieval
type SenderRetrievalRequest struct {
	Query *PIRQuery
}

// SenderRetrievalResponse contains a PIR answer for sender retrieval
type SenderRetrievalResponse struct {
	Answer *PIRAnswer
}

// ReceiverRetrievalRequest contains a PIR query for receiver retrieval
type ReceiverRetrievalRequest struct {
	Query *PIRQuery
}

// ReceiverRetrievalResponse contains a PIR answer for receiver retrieval
type ReceiverRetrievalResponse struct {
	Answer *PIRAnswer
}

// NotificationShareRequest contains a share of a notification vector
type NotificationShareRequest struct {
	ClientID int
	Share    XSSShare
}

// NotificationShareResponse contains shares of notification vectors for a client
type NotificationShareResponse struct {
	Shares []XSSShare
}

// SetupPIRDatabaseRequest contains the registered clients for PIR database setup
type SetupPIRDatabaseRequest struct {
	Clients []*ClientInfo
}

// SetupPIRDatabaseResponse indicates if the PIR database setup was successful
type SetupPIRDatabaseResponse struct {
	Success bool
}

// GetPIRPublicParamsRequest requests the public parameters for PIR
type GetPIRPublicParamsRequest struct{}

// GetPIRPublicParamsResponse contains the public parameters for PIR
type GetPIRPublicParamsResponse struct {
	Params *PIRPublicParams
}
