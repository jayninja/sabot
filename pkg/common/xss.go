package common

import (
	"crypto/rand"
)

// XSSShare represents a share of a secret in XOR Secret Sharing
type XSSShare []byte

// GenerateShares splits a secret into k shares using XOR Secret Sharing
// The secret can only be reconstructed if all k shares are combined
func GenerateShares(secret []byte, k int) ([]XSSShare, error) {
	shares := make([]XSSShare, k)
	
	// Generate k-1 random shares
	for i := 0; i < k-1; i++ {
		shares[i] = make([]byte, len(secret))
		if _, err := rand.Read(shares[i]); err != nil {
			return nil, err
		}
	}
	
	// Compute the last share as XOR of all other shares and the secret
	lastShare := make([]byte, len(secret))
	copy(lastShare, secret)
	
	for i := 0; i < k-1; i++ {
		for j := 0; j < len(secret); j++ {
			lastShare[j] ^= shares[i][j]
		}
	}
	
	shares[k-1] = lastShare
	
	return shares, nil
}

// CombineShares reconstructs the original secret from all shares
func CombineShares(shares []XSSShare) []byte {
	if len(shares) == 0 {
		return nil
	}
	
	// Initialize result with the first share
	result := make([]byte, len(shares[0]))
	copy(result, shares[0])
	
	// XOR with all other shares
	for i := 1; i < len(shares); i++ {
		for j := 0; j < len(result); j++ {
			result[j] ^= shares[i][j]
		}
	}
	
	return result
}
