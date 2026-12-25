package auth

import (
	"maps"
	"net/http"
	"slices"

	"danny.vn/aboutme/apps/server/internal/api"
)

var nativeOperations = map[string]struct{}{
	"getMe":            {},
	"deleteAccount":    {},
	"postAuthLogout":   {},
	"getSessions":      {},
	"deleteSessions":   {},
	"deleteSession":    {},
	"listAgentGrants":  {},
	"revokeAgentGrant": {},

	"reauthNativeSession": {},

	"listResumes":                 {},
	"createResume":                {},
	"getResume":                   {},
	"updateResumeMetadata":        {},
	"deleteResume":                {},
	"publishResume":               {},
	"upsertResumeEntry":           {},
	"deleteResumeEntry":           {},
	"updateResumeSection":         {},
	"updateResumeStructure":       {},
	"updateResumePersonalDetails": {},
	"downloadResumePDF":           {},
	"headResumePDF":               {},
	"uploadResumePhoto":           {},
	"getResumePhoto":              {},
	"updateResumePhotoCrop":       {},
	"deleteResumePhoto":           {},
	"linkResumeProject":           {},
	"refreshResumeProjectEntry":   {},

	"listResumeCheckpoints":   {},
	"getResumeCheckpoint":     {},
	"restoreResumeCheckpoint": {},
	"deleteResumeCheckpoint":  {},
	"clearResumeCheckpoints":  {},

	"listProjects":   {},
	"createProject":  {},
	"getProject":     {},
	"replaceProject": {},
	"deleteProject":  {},

	"listTrackEntries":  {},
	"createTrackEntry":  {},
	"getTrackEntry":     {},
	"replaceTrackEntry": {},
	"deleteTrackEntry":  {},

	"listResumeProposals":   {},
	"acceptResumeProposal":  {},
	"rejectResumeProposal":  {},
	"listProjectProposals":  {},
	"acceptProjectProposal": {},
	"rejectProjectProposal": {},

	"getOwnerEvents":       {},
	"listResumeViewCounts": {},
	"getResumeViewCounts":  {},
}

func NativeOperations() []string {
	return slices.Sorted(maps.Keys(nativeOperations))
}

func RequireOperationSession(m *SessionManager, operation string) api.Middleware {
	if _, listed := nativeOperations[operation]; !listed {
		return RequireSession(m)
	}
	return func(next http.Handler) http.Handler {
		cookie := RequireSession(m)(next)
		bearer := RequireNativeSession(m)(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, present := r.Header["Authorization"]; present {
				bearer.ServeHTTP(w, r)
				return
			}
			cookie.ServeHTTP(w, r)
		})
	}
}
