package ss

import (
	"crypto/md5"
	"encoding/base64"
	"fmt"
	"hash"
)

func evpBytesToKey(password []byte, keyLen int) []byte {
	const md5Len = 16
	count := (keyLen + md5Len - 1) / md5Len
	var derived []byte
	var h []byte
	for i := 0; i < count; i++ {
		if i == 0 {
			h = md5sum(append([]byte{}, password...))
		} else {
			h = md5sum(append(h, password...))
		}
		derived = append(derived, h...)
	}
	return derived[:keyLen]
}

func md5sum(data []byte) []byte {
	h := newMD5()
	h.Write(data)
	return h.Sum(nil)
}

func newMD5() hash.Hash {
	return md5.New()
}

func base64Decode(s string, expectedLen int) ([]byte, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		b, err = base64.URLEncoding.DecodeString(s)
		if err != nil {
			return nil, err
		}
	}
	if len(b) != expectedLen {
		return nil, fmt.Errorf("decoded length %d != expected %d", len(b), expectedLen)
	}
	return b, nil
}

func b64Enc(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}
