// Package auth valida tokens de sesión simples.
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// Sign firma un usuario con una clave.
func Sign(user string, key []byte) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(user))
	return user + "." + hex.EncodeToString(m.Sum(nil))
}

// Verify devuelve el usuario si el token es válido.
func Verify(token string, key []byte) (string, bool) {
	user, _, ok := strings.Cut(token, ".")
	if !ok {
		return "", false
	}
	return user, hmac.Equal([]byte(Sign(user, key)), []byte(token))
}
