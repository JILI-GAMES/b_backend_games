package security

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"os"
)

var (
	encryptionKey []byte
	encryptionIV  []byte
)


func Initialize() error {

	keyStr := os.Getenv("UNITY_CBC_ENCRYPTION_KEY")
	if keyStr == "" {
		return errors.New("UNITY_CBC_ENCRYPTION_KEY environment variable not set")
	}
	encryptionKey = []byte(keyStr)


	ivStr := os.Getenv("UNITY_CBC_ENCRYPTION_IV")
	if ivStr == "" {
		return errors.New("UNITY_CBC_ENCRYPTION_IV environment variable not set")
	}
	encryptionIV = []byte(ivStr)


	if len(encryptionKey) != 16 {
		return errors.New("unity CBC encryption key must be 16 bytes")
	}
	if len(encryptionIV) != 16 {
		return errors.New("unity CBC encryption IV must be 16 bytes")
	}

	log.Println("Unity CBC encryption system initialized with environment variables")
	return nil
}


func EncryptToken(token string) (string, error) {

	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return "", err
	}


	padding := aes.BlockSize - (len(token) % aes.BlockSize)
	padtext := make([]byte, len(token)+padding)
	copy(padtext, token)
	for i := len(token); i < len(padtext); i++ {
		padtext[i] = byte(padding)
	}


	ciphertext := make([]byte, len(padtext))
	mode := cipher.NewCBCEncrypter(block, encryptionIV)
	mode.CryptBlocks(ciphertext, padtext)


	encodedCiphertext := base64.StdEncoding.EncodeToString(ciphertext)

	return encodedCiphertext, nil
}


func DecryptToken(encryptedToken string) (string, error) {

	ciphertext, err := base64.StdEncoding.DecodeString(encryptedToken)
	if err != nil {
		return "", errors.New("failed to decode ciphertext")
	}


	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return "", err
	}


	mode := cipher.NewCBCDecrypter(block, encryptionIV)
	plaintext := make([]byte, len(ciphertext))
	mode.CryptBlocks(plaintext, ciphertext)


	padding := int(plaintext[len(plaintext)-1])
	if padding < 1 || padding > aes.BlockSize {
		return "", errors.New("invalid padding")
	}

	return string(plaintext[:len(plaintext)-padding]), nil
}


func DecryptRequestCBC(body []byte) ([]byte, error) {
	decryptedData, err := DecryptToken(string(body))
	if err != nil {
		return nil, err
	}

	return []byte(decryptedData), nil
}


func EncryptResponseCBC(data interface{}) ([]byte, error) {

	responseJSON, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}


	encryptedData, err := EncryptToken(string(responseJSON))
	if err != nil {
		return nil, err
	}


	return []byte(encryptedData), nil
}
