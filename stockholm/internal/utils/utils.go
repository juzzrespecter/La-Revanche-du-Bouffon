package utils

import (
	"errors"
	"os"
)

var pubkey string = `
-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA1uCSneO9eAUIMBan57VO
nywGQcUfdKEBQQpDodwZqnt98xTUQfnaZ266QPfEscmWmmHuDyuWh/p4Sd+VkPDl
9ygWJtMe8E5UBDf8fS1DVz/jlgxbtc3+03lImNUWv7m9zcDPNASos5Jq0udvr6gK
ZdG2D/UAZ6zcOcG6Sr3Kqi/892pnhMCdPLlxpfBjIGNTu48JHHK5gvJeF46XXm0H
wxAeQlqCtNoBDPn/mOMUwNbspKhw5W4nbsInzRofVSiAJjqhANKdw9sNsCT3TvBi
JI0/MPVYgECUrjPvPh3N481k3IjRHXh7bwrwjOD4nLMVqNvuYOVKBo1zbr0uNezY
cwIDAQAB
-----END PUBLIC KEY-----`

func GetCurrentUserHome() (string, error) {
	home := os.Getenv("HOME")
	if home == "" {
		user := os.Getenv("USER")
		if user == "" {
			return "", errors.New("No se pudo identificar la carpeta de usuario.")
		}
		home = "/home/" + user
	}
	info, err := os.Stat(home)
	switch {
	case err == nil:
		if info.IsDir() {
			return home, nil
		} else {
			return "", errors.New("Home no es un directorio.")
		}
	default:
		return "", err
	}
}
