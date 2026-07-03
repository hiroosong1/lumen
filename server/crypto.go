package main

import (
	"crypto/sha1"
	"encoding/base64"
)

func sha1Hash(s string) []byte {
	h := sha1.Sum([]byte(s))
	return h[:]
}

func b64EncodeStr(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}
