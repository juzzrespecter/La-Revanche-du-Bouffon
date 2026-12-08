package utils

import (
	"bufio"
	"encoding/hex"
	"errors"
	"fmt"
	"os"

	"golang.org/x/term"
)

var (
	ErrArgParse    = errors.New("error: one must be provided: -g, -k")
	ErrKeyLength   = errors.New("key string too short (must be >64 characters)")
	ErrKeyEncode   = errors.New("key must be encoded in base16")
	ErrMismatchKey = errors.New("Bad password")
)

func ReadInput() ([]byte, error) {
	fmt.Println("Enter encryption key: ")
	if term.IsTerminal(int(os.Stdin.Fd())) {
		key, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			return nil, err
		}
		return key, nil
	}
	key, err := bufio.NewReader(os.Stdin).ReadBytes('\n')
	if err != nil {
		return nil, err
	}
	return key, nil
}

// Longitud mínima de clave y codificada en base 16.
func ValidateInput(key string) ([]byte, error) {
	if len(key) < 64 {
		return nil, ErrKeyLength
	}
	decoded, err := hex.DecodeString(key)
	if err != nil {
		return nil, ErrKeyEncode
	}
	return decoded, nil
}
