package server

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"math"
)

type cursor struct {
	Version    int    `json:"version"`
	Generation string `json:"generation"`
	Next       uint64 `json:"next"`
}

type cursorError struct{ Status int }

func (e *cursorError) Error() string { return "invalid or stale browsing cursor" }

func encodeCursor(generation string, next uint64) string {
	data, _ := json.Marshal(cursor{Version: 1, Generation: generation, Next: next})
	return base64.RawURLEncoding.EncodeToString(data)
}

func decodeCursor(value, generation string, begin, end uint64) (uint64, error) {
	if len(value) > 256 {
		return 0, &cursorError{400}
	}
	data, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return 0, &cursorError{400}
	}
	var c cursor
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&c) != nil || decoder.Decode(new(any)) != io.EOF || c.Version != 1 || c.Next > math.MaxUint32 {
		return 0, &cursorError{400}
	}
	token, err := hex.DecodeString(c.Generation)
	if err != nil || len(token) != 16 {
		return 0, &cursorError{400}
	}
	if c.Generation != generation {
		return 0, &cursorError{409}
	}
	if c.Next < begin || c.Next > end {
		return 0, &cursorError{400}
	}
	return c.Next, nil
}
