package admission

import (
	"encoding/json/v2"
	"strings"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type facts struct {
	release, maintenanceTag         protocol.Tag
	server, web, caddy, maintenance protocol.Hash
	observer                        protocol.Hash
	bundle                          protocol.Hash
}

func observerDigest(o *protocol.ObserverState) protocol.Hash {
	if o == nil {
		return ""
	}
	return o.Digest
}

func candidateFacts(c protocol.Candidate) facts {
	return facts{
		release: c.Release.Tag, server: c.Server, web: c.Web, caddy: c.Caddy,
		maintenanceTag: c.Maintenance.Tag, maintenance: c.Maintenance.Digest,
		observer: observerDigest(c.Observer), bundle: c.BundleHash,
	}
}

func installedFacts(i protocol.Installed) facts {
	return facts{
		release: i.Release.Tag, server: i.Server, web: i.Web, caddy: i.Caddy,
		maintenanceTag: i.Maintenance.Tag, maintenance: i.Maintenance.Digest,
		observer: observerDigest(i.Observer), bundle: i.BundleHash,
	}
}

func unchanged(i protocol.Installed, m Measured, minimum protocol.Tag) error {
	same := installedFacts(i) == candidateFacts(m.Candidate) &&
		i.MinimumTag == minimum && m.Candidate.MinimumTag == minimum
	return refuseUnless(same, protocol.CodeDrift)
}

type releaseRecord struct {
	ReleaseTag       protocol.Tag `json:"release_tag"`
	ServerImage      string       `json:"server_image"`
	WebImage         string       `json:"web_image"`
	CaddyImage       string       `json:"caddy_image"`
	MaintenanceImage string       `json:"maintenance_image"`
	MaintenanceTag   protocol.Tag `json:"maintenance_tag"`
}

func recordAgrees(raw []byte, i protocol.Installed) error {
	var r releaseRecord
	if err := json.Unmarshal(raw, &r); err != nil {
		return refuse(protocol.CodeDrift)
	}
	same := r.ReleaseTag == i.Release.Tag && r.MaintenanceTag == i.Maintenance.Tag &&
		imageDigest(r.ServerImage) == i.Server && imageDigest(r.WebImage) == i.Web &&
		imageDigest(r.CaddyImage) == i.Caddy && imageDigest(r.MaintenanceImage) == i.Maintenance.Digest
	return refuseUnless(same, protocol.CodeDrift)
}

func imageDigest(image string) protocol.Hash {
	_, digest, _ := strings.Cut(image, "@")
	return protocol.Hash(digest)
}
