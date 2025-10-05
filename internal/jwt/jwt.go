package jwt

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"game-server/internal/utils"
)

type Header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

type Claim struct {
	PlayerName string `json:"playerName"`
	GameId     int    `json:"gameId"`
	Exp        int64  `json:"exp"`
}

type Token struct {
	Header    Header
	Claim     Claim
	Signature []byte
}

func (t *Token) EncodeToken() (string, error) {
	headerBytes, err := json.Marshal(t.Header)
	if err != nil {
		return "", fmt.Errorf("error marshaling token header: %v", err)
	}
	headerString := base64.RawURLEncoding.EncodeToString(headerBytes)

	claimBytes, err := json.Marshal(t.Claim)
	if err != nil {
		return "", fmt.Errorf("error marshaling token header: %v", err)
	}
	claimString := base64.RawURLEncoding.EncodeToString(claimBytes)

	token := fmt.Sprintf("%s.%s", headerString, claimString)

	return token, nil
}

func (t *Token) SignToken(token string, privateKey *rsa.PrivateKey) error {
	hash := sha256.Sum256([]byte(token))

	signatureBytes, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hash[:])
	if err != nil {
		return fmt.Errorf("err signing token with private key: %v", err)
	}
	t.Signature = signatureBytes
	return nil
}

func (t *Token) AssambleToken(token string) string {
	encSignature := base64.RawURLEncoding.EncodeToString(t.Signature)
	jwtToken := fmt.Sprintf("%s.%s", token, encSignature)
	return jwtToken
}

func (t *Token) DecodeToken(token string) error {
	tokenSlices := utils.SplitString(token, '.')

	// Check for correct number of parts (header, payload, signature)
	if len(tokenSlices) != 3 {
		return fmt.Errorf("invalid token format: expected 3 parts, got %d", len(tokenSlices))
	}

	for i, enc := range tokenSlices {
		decodeSlice, err := base64.RawURLEncoding.DecodeString(enc)
		if err != nil {
			return fmt.Errorf("error decoding token slice: %v ", err)
		}

		switch i {
		case 0: // Header
			err = json.Unmarshal(decodeSlice, &t.Header)
		case 1: // Claims (Payload)
			err = json.Unmarshal(decodeSlice, &t.Claim)
		case 2: // Signature
			t.Signature = decodeSlice
		}

		if err != nil {
			return fmt.Errorf("error unmarshaling token slice: %v ", err)
		}
	}
	return nil
}

func (t *Token) CheckSignature(token string, pubKey *rsa.PublicKey) error {
	tokenSlices := utils.SplitString(token, '.')

	// Check for correct number of parts (header, payload, signature)
	if len(tokenSlices) != 3 {
		return fmt.Errorf("invalid token format: expected 3 parts, got %d", len(tokenSlices))
	}

	hash := sha256.Sum256([]byte(fmt.Sprintf("%s.%s", tokenSlices[0], tokenSlices[1])))

	decodeKey, err := base64.RawURLEncoding.DecodeString(tokenSlices[len(tokenSlices)-1])
	if err != nil {
		return fmt.Errorf("error decoding public key: %v", err)
	}

	err = rsa.VerifyPKCS1v15(pubKey, crypto.SHA256, hash[:], decodeKey)
	if err != nil {
		return fmt.Errorf("error checking public key signature: %v", err)
	}

	return nil
}
