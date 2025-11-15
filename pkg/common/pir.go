package common

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math/big"
)

// PIRDatabase represents a database for Private Information Retrieval
type PIRDatabase struct {
	Records     [][]byte
	KeywordMap  map[string]int // Maps keywords to indices
}

// PIRQuery represents a query for PIR
type PIRQuery struct {
	Shares [][]byte // Shares of the query vector
}

// PIRAnswer represents an answer from a PIR server
type PIRAnswer struct {
	Data []byte
}

// PIRState represents client state during a PIR query
type PIRState struct {
	Index int
	Key   []byte // Used for verification in authenticated PIR
}

// NewPIRDatabase creates a new PIR database
func NewPIRDatabase() *PIRDatabase {
	return &PIRDatabase{
		Records:    make([][]byte, 0),
		KeywordMap: make(map[string]int),
	}
}

// AddRecord adds a record to the PIR database
func (db *PIRDatabase) AddRecord(record []byte, keyword string) int {
	index := len(db.Records)
	db.Records = append(db.Records, record)
	if keyword != "" {
		db.KeywordMap[keyword] = index
	}
	return index
}

// GetRecordByIndex retrieves a record by its index
func (db *PIRDatabase) GetRecordByIndex(index int) ([]byte, error) {
	if index < 0 || index >= len(db.Records) {
		return nil, errors.New("index out of range")
	}
	return db.Records[index], nil
}

// GetRecordByKeyword retrieves a record by its keyword
func (db *PIRDatabase) GetRecordByKeyword(keyword string) ([]byte, error) {
	index, exists := db.KeywordMap[keyword]
	if !exists {
		return nil, errors.New("keyword not found")
	}
	return db.Records[index], nil
}

// GeneratePIRQuery creates a PIR query for the given index
// In a real implementation, this would use a more sophisticated PIR scheme
func GeneratePIRQuery(index int, dbSize int, numServers int) (*PIRState, *PIRQuery, error) {
	// Create a query vector where only the target index is 1, rest are 0
	queryVector := make([]byte, dbSize)
	if index >= 0 && index < dbSize {
		queryVector[index] = 1
	}
	
	// Generate random key for verification (used in authenticated PIR)
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, nil, err
	}
	
	// Split the query vector into shares using XOR secret sharing
	shares, err := GenerateShares(queryVector, numServers)
	if err != nil {
		return nil, nil, err
	}
	
	// Convert XSSShare to []byte for the query
	queryShares := make([][]byte, numServers)
	for i := 0; i < numServers; i++ {
		queryShares[i] = []byte(shares[i])
	}
	
	state := &PIRState{
		Index: index,
		Key:   key,
	}
	
	query := &PIRQuery{
		Shares: queryShares,
	}
	
	return state, query, nil
}

// GenerateKeywordPIRQuery creates a PIR query for the given keyword
func GenerateKeywordPIRQuery(keyword string, db *PIRDatabase, numServers int) (*PIRState, *PIRQuery, error) {
	index, exists := db.KeywordMap[keyword]
	if !exists {
		// If keyword doesn't exist, use a random index to preserve privacy
		max := big.NewInt(int64(len(db.Records)))
		if max.Int64() == 0 {
			return nil, nil, errors.New("database is empty")
		}
		randIndex, err := rand.Int(rand.Reader, max)
		if err != nil {
			return nil, nil, err
		}
		index = int(randIndex.Int64())
	}
	
	return GeneratePIRQuery(index, len(db.Records), numServers)
}

// ProcessPIRQuery processes a PIR query and returns an answer
func ProcessPIRQuery(db *PIRDatabase, queryShare []byte) (*PIRAnswer, error) {
	if len(queryShare) != len(db.Records) {
		return nil, errors.New("query size does not match database size")
	}
	
	// In a real PIR implementation, this would be more sophisticated
	// For simplicity, we're implementing a basic scheme
	
	// XOR all records where the corresponding query bit is 1
	var result []byte
	
	for i, bit := range queryShare {
		if bit == 1 && i < len(db.Records) {
			record := db.Records[i]
			if result == nil {
				result = make([]byte, len(record))
				copy(result, record)
			} else {
				for j := 0; j < len(result) && j < len(record); j++ {
					result[j] ^= record[j]
				}
			}
		}
	}
	
	if result == nil {
		// If no records were selected, return an empty result
		result = make([]byte, 0)
	}
	
	return &PIRAnswer{Data: result}, nil
}

// ReconstructPIRResult combines PIR answers to get the original record
func ReconstructPIRResult(state *PIRState, answers []*PIRAnswer) ([]byte, error) {
	if len(answers) == 0 {
		return nil, errors.New("no answers provided")
	}
	
	// For authenticated PIR, we would verify the result here
	// using the key in the state
	
	// XOR all answers together
	result := make([]byte, len(answers[0].Data))
	copy(result, answers[0].Data)
	
	for i := 1; i < len(answers); i++ {
		answer := answers[i].Data
		for j := 0; j < len(result) && j < len(answer); j++ {
			result[j] ^= answer[j]
		}
	}
	
	return result, nil
}

// VerifyPIRResult verifies the integrity of a PIR result (for authenticated PIR)
func VerifyPIRResult(state *PIRState, result []byte) bool {
	// In a real implementation, this would use cryptographic verification
	// For simplicity, we're just checking a hash
	hash := sha256.Sum256(result)
	expectedHash := sha256.Sum256(append(state.Key, byte(state.Index)))
	
	// This is a simplified verification that doesn't provide real security
	// A real implementation would use proper cryptographic verification
	return binary.BigEndian.Uint64(hash[:8]) == binary.BigEndian.Uint64(expectedHash[:8])
}
