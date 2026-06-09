package routes

import (
	"net/http"
	"strings"
)

func userIDFromRequest(r *http.Request) string {
	return strings.TrimSpace(r.Header.Get(internalUserIDHeader))
}

func requestCanAccessUser(r *http.Request, ownerUserID string) bool {
	requestUserID := userIDFromRequest(r)
	if ownerUserID == "" {
		return requestUserID == ""
	}
	return ownerUserID == requestUserID
}
