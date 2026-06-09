package routes

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func newAnalysisRunID() string {
	return newRandomHexID()
}

func newAnalysisConversationID() string {
	return "conv_" + newRandomHexID()
}

func newAnalysisMessageID() string {
	return "msg_" + newRandomHexID()
}

func newRandomHexID() string {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		fallback := sha256.Sum256([]byte(strconv.FormatInt(time.Now().UnixNano(), 10)))
		return hex.EncodeToString(fallback[:16])
	}
	return hex.EncodeToString(bytes[:])
}

func limitFromRequest(r *http.Request, fallback, max int) int {
	if fallback <= 0 {
		fallback = 50
	}
	if max <= 0 {
		max = fallback
	}
	limit, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("limit")))
	if err != nil || limit <= 0 {
		return fallback
	}
	if limit > max {
		return max
	}
	return limit
}
