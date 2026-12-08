package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base32"
	"encoding/hex"
	"testing"
	"time"

	h "ft_otp/internal/HMAC"
	"ft_otp/internal/keystore"
	"ft_otp/internal/utils"
	to "ft_otp/pkg/totp"

	"github.com/pquerna/otp/totp"
)

// HMAC generation using same key
func TestHMAC(t *testing.T) {
	key := make([]byte, 64)
	msg := make([]byte, 8)

	rand.Read(msg)
	rand.Read(key)
	key = []byte(hex.EncodeToString(key))

	ourMac := h.HMAC(key, msg)
	theirMac := hmac.New(sha1.New, key)
	theirMac.Write(msg)
	expectedMac := theirMac.Sum(nil)
	if !bytes.Equal(ourMac, expectedMac) {
		t.Errorf("Expected MAC value: %v, got %v\n", expectedMac, ourMac)
	}
}

// TOTP code generation
func TestTOTP(t *testing.T) {
	K := make([]byte, 64)
	rand.Read(K)

	K_2 := base32.StdEncoding.EncodeToString(K)
	theirOTP, _ := totp.GenerateCode(K_2, time.Now())
	ourOTP := to.TOTP(K)
	if theirOTP != ourOTP {
		t.Errorf("Expected OTP value: %s, got %s\n", theirOTP, ourOTP)
	}
}

func TestTOTPAdvanced(t *testing.T) {
	for _, n := range []int{32, 33, 63, 64, 65, 124, 1004} {
		K := make([]byte, n)
		rand.Read(K)

		got := to.TOTP(K)
		want, err := totp.GenerateCode(base32.StdEncoding.EncodeToString(K), time.Now())
		if err != nil {
			t.Errorf("n=%d: %v", n, err)
		}
		if got != want {
			t.Errorf("n=%d: ours %s theirs %s", n, got, want)
		}
	}
}

func TestTOTPEncryptionDoesNotObliterateKey(t *testing.T) {
	for _, n := range []int{20, 31, 32, 33, 63, 64, 65, 120} {
		K := make([]byte, n)
		rand.Read(K)

		//		key := hex.EncodeToString(K)
		passwd := []byte("bolognesa")
		keystore.EncryptKey(K, passwd)
		then, err := keystore.DecryptKey("./ft_otp.key", passwd)
		if err != nil {
			t.Errorf("%d: %v", n, err)
		}
		if len(then) != n {
			t.Errorf("length mismatch: %d != %d", n, len(then))
		}
	}
}

func TestTOTPKeyLen(t *testing.T) {
	for _, n := range []int{0, 15, 16, 20, 31} {
		K := make([]byte, n)
		rand.Read(K)

		hexKey := hex.EncodeToString(K)
		_, err := utils.ValidateInput(hexKey)
		if err == nil {
			t.Errorf("n=%d: key len should fail (%d)", n, len(hexKey))
		}
	}
}
