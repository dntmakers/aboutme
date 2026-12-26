package verify

import (
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sigstore/sigstore-go/pkg/bundle"
	"github.com/sigstore/sigstore-go/pkg/fulcio/certificate"
	"github.com/sigstore/sigstore-go/pkg/root"
	sgverify "github.com/sigstore/sigstore-go/pkg/verify"

	"danny.vn/aboutme/deploy/observer/internal/source"
)

const (
	Issuer       = "https://token.actions.githubusercontent.com"
	RunnerHosted = "github-hosted"

	ProvenancePredicate = "https://slsa.dev/provenance/v1"
	SPDXPredicate       = "https://spdx.dev/Document/v2.3"

	signerPattern = `^https://github\.com/(` + source.OwnerPattern + `)/aboutme/\.github/workflows/release-images\.yml@refs/tags/(v(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*))$`
)

var (
	signerRE = regexp.MustCompile(signerPattern)
	commitRE = regexp.MustCompile(`^[0-9a-f]{40}$`)
	buildRE  = regexp.MustCompile(`^https://github\.com/(` + source.OwnerPattern + `)/aboutme/actions/runs/[0-9]{1,20}/attempts/[0-9]{1,4}$`)
)

func SignerOwner(signerWorkflow string) string {
	if m := signerRE.FindStringSubmatch(signerWorkflow); m != nil {
		return m[1]
	}
	return ""
}

type Signed struct {
	Owner    string
	Subjects []string
	Version  string
	Commit   string
	Signer   string
	LogIndex int64
	BuildURL string
}

func Bundle(trusted root.TrustedMaterial, raw []byte, sum []byte, predicate string) (Signed, error) {
	var b bundle.Bundle
	if err := b.UnmarshalJSON(raw); err != nil {
		return Signed{}, fmt.Errorf("bundle: %w", err)
	}
	sv, err := sgverify.NewVerifier(trusted,
		sgverify.WithSignedCertificateTimestamps(1),
		sgverify.WithTransparencyLog(1),
		sgverify.WithObserverTimestamps(1))
	if err != nil {
		return Signed{}, fmt.Errorf("verifier: %w", err)
	}
	san, err := sgverify.NewSANMatcher("", signerPattern)
	if err != nil {
		return Signed{}, err
	}
	iss, err := sgverify.NewIssuerMatcher(Issuer, "")
	if err != nil {
		return Signed{}, err
	}
	id, err := sgverify.NewCertificateIdentity(san, iss, certificate.Extensions{
		SourceRepositoryIdentifier: source.RepositoryID,
		RunnerEnvironment:          RunnerHosted,
	})
	if err != nil {
		return Signed{}, err
	}
	res, err := sv.Verify(&b, sgverify.NewPolicy(
		sgverify.WithArtifactDigest("sha256", sum),
		sgverify.WithCertificateIdentity(id)))
	if err != nil {
		return Signed{}, fmt.Errorf("verify: %w", err)
	}
	if res.Statement == nil || res.Statement.GetPredicateType() != predicate {
		return Signed{}, errors.New("wrong predicate type")
	}
	if res.Signature == nil || res.Signature.Certificate == nil {
		return Signed{}, errors.New("no certificate")
	}
	got, err := certificateFacts(*res.Signature.Certificate)
	if err != nil {
		return Signed{}, err
	}
	want := hex.EncodeToString(sum)
	for _, s := range res.Statement.GetSubject() {
		if s.GetDigest()["sha256"] == want && !slices.Contains(got.Subjects, s.GetName()) {
			got.Subjects = append(got.Subjects, s.GetName())
		}
	}
	if err = inNamespace(got.Subjects, got.Owner); err != nil {
		return Signed{}, err
	}
	entries, err := b.TlogEntries()
	if err != nil || len(entries) != 1 {
		return Signed{}, errors.New("want exactly one transparency log entry")
	}
	got.LogIndex = entries[0].LogIndex()
	if got.LogIndex < 0 {
		return Signed{}, errors.New("negative log index")
	}
	return got, nil
}

func inNamespace(subjects []string, owner string) error {
	if len(subjects) == 0 {
		return errors.New("no subject names this digest")
	}
	for _, s := range subjects {
		if !source.Valid(owner) || !strings.HasPrefix(s, "ghcr.io/"+owner+"/") {
			return errors.New("a subject is outside the signer's namespace")
		}
	}
	return nil
}

func certificateFacts(c certificate.Summary) (Signed, error) {
	m := signerRE.FindStringSubmatch(c.SubjectAlternativeName)
	if m == nil {
		return Signed{}, errors.New("signer identity does not match")
	}
	owner, version := m[1], m[2]
	run := buildRE.FindStringSubmatch(c.RunInvocationURI)
	switch {
	case c.Issuer != Issuer:
		return Signed{}, errors.New("wrong issuer")
	case c.SourceRepositoryIdentifier != source.RepositoryID:
		return Signed{}, errors.New("wrong source repository identifier")
	case c.SourceRepositoryURI != source.Repository(owner):
		return Signed{}, errors.New("source repository owner differs from the signer's")
	case c.SourceRepositoryOwnerIdentifier != source.OwnerID(owner):
		return Signed{}, errors.New("source repository owner identifier does not match the signer's owner")
	case c.RunnerEnvironment != RunnerHosted:
		return Signed{}, errors.New("not a GitHub-hosted runner")
	case c.SourceRepositoryRef != "refs/tags/"+version:
		return Signed{}, errors.New("source ref does not match the signer's tag")
	case c.BuildSignerURI != c.SubjectAlternativeName:
		return Signed{}, errors.New("build signer does not match the signer identity")
	case !commitRE.MatchString(c.SourceRepositoryDigest):
		return Signed{}, errors.New("malformed source digest")
	case run == nil || run[1] != owner:
		return Signed{}, errors.New("malformed run invocation")
	}
	return Signed{
		Owner:    owner,
		Version:  version,
		Commit:   c.SourceRepositoryDigest,
		Signer:   c.SubjectAlternativeName,
		BuildURL: c.RunInvocationURI,
	}, nil
}
