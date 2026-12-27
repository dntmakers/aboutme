package app

import (
	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/config"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/trackapi"
)

type TrackDependencies struct {
	Config   config.Config
	Pool     *store.Pool
	Sessions *auth.SessionManager
	Resumes  *resumeapi.Service
}

func NewTracks(deps TrackDependencies) *trackapi.Service {
	return trackapi.New(deps.Pool, resume.NewIdempotencyStore(deps.Pool), trackapi.Options{
		Sessions: deps.Sessions, PublicOrigin: deps.Config.PublicOrigin,
		ReadLimit: deps.Resumes.ReadAdmission(), WriteLimit: deps.Resumes.WriteAdmission(),
	})
}
