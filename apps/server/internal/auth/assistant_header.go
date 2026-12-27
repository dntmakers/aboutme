package auth

import (
	"net/http"
	"strings"
)

const (
	assistantAccessPrefix  = "amat_"
	assistantRefreshPrefix = "amrt_"
)

func RefusesAuthorization(m *SessionManager, r *http.Request) bool {
	values, present := r.Header["Authorization"]
	if !present {
		return false
	}
	if m == nil || !m.nativeAccess {
		return true
	}
	for _, value := range values {
		if carriesAssistantToken(value) {
			return true
		}
	}
	return false
}

func carriesAssistantToken(value string) bool {
	for _, field := range strings.FieldsFunc(value, func(c rune) bool { return c == ' ' || c == '\t' || c == ',' }) {
		if strings.HasPrefix(field, assistantAccessPrefix) || strings.HasPrefix(field, assistantRefreshPrefix) {
			return true
		}
	}
	return false
}
