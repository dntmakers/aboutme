package app

import (
	"log/slog"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/config"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/sharedreview"
	"danny.vn/aboutme/apps/server/internal/sharedreviewapi"
	"danny.vn/aboutme/apps/server/internal/store"
)

type SharedReviewDependencies struct {
	Config    config.Config
	Pool      *store.Pool
	Projector *docmigrate.Projector
	Logger    *slog.Logger
	Sessions  *auth.SessionManager
	Resumes   *resumeapi.Service
}

func NewSharedReviews(deps SharedReviewDependencies) (*sharedreviewapi.Service, error) {
	reviews, err := sharedreview.New(deps.Pool, deps.Projector, nil)
	if err != nil {
		return nil, err
	}
	return sharedreviewapi.New(sharedreviewapi.Dependencies{
		Reviews: reviews, Sessions: deps.Sessions, PublicOrigin: deps.Config.PublicOrigin,
		TrustedProxies: api.TrustedProxies(deps.Config.TrustedProxyCIDRs), Logger: deps.Logger,
		ReadLimit: deps.Resumes.ReadAdmission(), WriteLimit: deps.Resumes.WriteAdmission(),
	})
}
