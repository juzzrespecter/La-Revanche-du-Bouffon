package keystore

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha512"
	"errors"
	"fmt"
	"ft_otp/internal/utils"
	"os"
)

func encryptKey(plaintext, key []byte) ([]byte, error) {
	// KDF ??
	hash := sha512.Sum512(key)
	b, err := aes.NewCipher(hash[:32])
	if err != nil {
		return nil, err
	}

	aesgcm, err := cipher.NewGCM(b)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aesgcm.NonceSize())
	_, err = rand.Read(nonce)
	if err != nil {
		return nil, err
	}
	ciphertext := aesgcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

func decryptKey(ciphertext, key []byte) ([]byte, error) {
	hash := sha512.Sum512(key)
	b, err := aes.NewCipher(hash[:32])
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(b)
	if err != nil {
		return nil, err
	}

	ns := gcm.NonceSize()
	if len(ciphertext) < ns+gcm.Overhead() {
		return nil, errors.New("malformed encrypted key")
	}
	nonce, ct := ciphertext[:ns], ciphertext[ns:]
	plaintext, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return nil, utils.ErrMismatchKey
	}
	return plaintext, nil
}

// AES GCM
func EncryptKey(key, passwd []byte) error {
	const (
		keyFile = "ft_otp.key"
	)
	fd, err := os.OpenFile(keyFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("EncryptKey: %w", err)
	}
	defer fd.Close()
	encryptedKey, err := encryptKey(key, passwd)
	if err != nil {
		return fmt.Errorf("EncryptKey: %w", err)
	}
	if n, err := fd.Write(encryptedKey); err != nil || n != len(encryptedKey) {
		return fmt.Errorf("EncryptKey: %w", err)
	}
	return nil
}

func DecryptKey(key string, passwd []byte) ([]byte, error) {
	encKey, err := os.ReadFile(key)
	if err != nil {
		return nil, fmt.Errorf("DecryptKey: %w", err)
	}
	plaintext, err := decryptKey(encKey, passwd)
	if err != nil {
		return nil, fmt.Errorf("DecryptKey: %w", err)
	}
	return plaintext, nil
}
