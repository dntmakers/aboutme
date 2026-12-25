package app

import (
	"fmt"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/skillevidence"
	"danny.vn/aboutme/apps/server/internal/skillevidenceapi"
	"danny.vn/aboutme/apps/server/internal/store"
)

type SkillEvidenceDependencies struct {
	Pool     *store.Pool
	Sessions *auth.SessionManager
	Resumes  *resumeapi.Service
	Evidence skillevidenceapi.EvidenceCapability
}

func NewSkillEvidence(deps SkillEvidenceDependencies) (*skillevidenceapi.Service, error) {
	aliases, err := skillevidence.LoadAliases()
	if err != nil {
		return nil, fmt.Errorf("load skill aliases: %w", err)
	}
	return skillevidenceapi.New(deps.Pool, skillevidenceapi.Options{
		Sessions: deps.Sessions, ReadLimit: deps.Resumes.ReadAdmission(),
		Documents: deps.Resumes, Evidence: deps.Evidence, Aliases: aliases,
	}), nil
}
