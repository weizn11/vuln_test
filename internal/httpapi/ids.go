package httpapi

import (
	"crypto/rand"
	"encoding/hex"
)

func resourceID(prefix string) string {
	data := make([]byte, 16)
	if _, err := rand.Read(data); err != nil {
		panic(err)
	}
	return prefix + "-" + hex.EncodeToString(data)
}

func tokenString() string {
	return resourceID("token")
}
