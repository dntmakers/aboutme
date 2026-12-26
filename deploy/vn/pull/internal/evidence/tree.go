package evidence

import (
	"context"
	"encoding/json/v2"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const (
	hostRoot        = "deploy/vn/"
	managedPath     = hostRoot + "ansible/managed.json"
	toolchainPath   = hostRoot + "ansible/requirements.lock"
	policyPath      = hostRoot + "pull/control/policy.json"
	signersPath     = hostRoot + "pull/control/allowed_signers"
	versionsPath    = hostRoot + "pull/control/versions.json"
	migrationsPath  = "apps/server/migrations/"
	schemaFloorPath = migrationsPath + "schema-floor"
	documentsPath   = "packages/schema/released-versions.json"
	ownerPath       = "scripts/lib/repository.sh"
	firstOwner      = "dannyota"
	maxVersion      = 999_999_999
)

var (
	migrationFile = regexp.MustCompile(`\Aapps/server/migrations/0*([1-9][0-9]{0,8})_[A-Za-z0-9_]+\.sql\z`)
	ownerFile     = regexp.MustCompile(`\A# shellcheck shell=bash disable=SC2034\nowner=(dannyota|dntmakers)\nname=aboutme\n\z`)
)

func (r repository) coordinator(ctx context.Context, commit protocol.SHA) (protocol.Coordinator, error) {
	out := protocol.Coordinator{Commit: commit}
	modules, err := r.list(ctx, commit, ".gitmodules")
	if err != nil {
		return out, err
	}
	if len(modules) != 0 {
		return out, refused("the coordinator commit has .gitmodules")
	}
	if out.BundleHash, err = r.bundleHash(ctx, commit); err != nil {
		return out, err
	}
	files := map[string][]byte{}
	for _, name := range []string{toolchainPath, policyPath, signersPath, versionsPath} {
		if files[name], err = r.file(ctx, commit, name); err != nil {
			return out, err
		}
	}
	out.ToolchainHash = protocol.HashBytes(files[toolchainPath])
	out.PolicyHash, err = protocol.HashOf(protocol.PolicyFiles{
		AllowedSigners: protocol.HashBytes(files[signersPath]), Policy: protocol.HashBytes(files[policyPath]),
	})
	if err != nil {
		return out, refused("policy: %s", err)
	}
	versions, err := protocol.Decode[protocol.ControlVersions](files[versionsPath])
	if err != nil {
		return out, refused("%s: %s", versionsPath, err)
	}
	if len(versions) > 0 {
		out.ControlVersion = uint64(versions[len(versions)-1].Version)
	}
	return out, nil
}

func (r repository) bundleHash(ctx context.Context, commit protocol.SHA) (protocol.Hash, error) {
	raw, err := r.file(ctx, commit, managedPath)
	if err != nil {
		return "", err
	}
	managed, err := protocol.Decode[protocol.Managed](raw)
	if err != nil {
		return "", refused("%s: %s", managedPath, err)
	}
	bundle := make(protocol.Bundle, 0, len(managed.Files))
	for _, f := range managed.Files {
		content, readErr := r.file(ctx, commit, path.Join(hostRoot, f.Source))
		if readErr != nil {
			return "", readErr
		}
		bundle = append(bundle, protocol.BundleEntry{
			Group: f.Group, Mode: f.Mode, Owner: f.Owner, Path: f.Path, SHA256: protocol.HashBytes(content),
		})
	}
	hash, err := protocol.HashOf(bundle)
	if err != nil {
		return "", refused("%s: %s", managedPath, err)
	}
	return hash, nil
}

type sourceFacts struct {
	owner       string
	schemaFloor *protocol.Tag
	manifest    protocol.Hash
	known       protocol.Versions
}

func (r repository) facts(ctx context.Context, commit protocol.SHA) (sourceFacts, error) {
	var out sourceFacts
	var err error
	if out.owner, err = r.owner(ctx, commit); err != nil {
		return out, err
	}
	if out.schemaFloor, err = r.schemaFloor(ctx, commit); err != nil {
		return out, err
	}
	entries, migrations, err := r.migrations(ctx, commit)
	if err != nil {
		return out, err
	}
	manifest := make(protocol.MigrationManifest, 0, len(entries))
	for _, e := range entries {
		content, blobErr := r.blob(ctx, e)
		if blobErr != nil {
			return out, blobErr
		}
		manifest = append(manifest, protocol.MigrationEntry{Path: e.path, SHA256: protocol.HashBytes(content)})
	}
	if out.manifest, err = protocol.HashOf(manifest); err != nil {
		return out, refused("migrations: %s", err)
	}
	out.known, err = r.versions(ctx, commit, migrations)
	return out, err
}

func (r repository) owner(ctx context.Context, commit protocol.SHA) (string, error) {
	raw, found, err := r.optional(ctx, commit, ownerPath)
	if err != nil {
		return "", err
	}
	if !found {
		return firstOwner, nil
	}
	m := ownerFile.FindSubmatch(raw)
	if m == nil {
		return "", refused("%s names no accepted owner", ownerPath)
	}
	return string(m[1]), nil
}

func (r repository) schemaFloor(ctx context.Context, commit protocol.SHA) (*protocol.Tag, error) {
	raw, found, err := r.optional(ctx, commit, schemaFloorPath)
	if err != nil || !found {
		return nil, err
	}
	line, ended := strings.CutSuffix(string(raw), "\n")
	tag := protocol.Tag(line)
	if !ended || tag.Validate() != nil {
		return nil, refused("%s does not hold one tag and a newline", schemaFloorPath)
	}
	return &tag, nil
}

func (r repository) migrations(ctx context.Context, commit protocol.SHA) ([]entry, []protocol.ID, error) {
	entries, err := r.list(ctx, commit, migrationsPath)
	if err != nil {
		return nil, nil, err
	}
	entries = slices.DeleteFunc(entries, func(e entry) bool { return !strings.HasSuffix(e.path, ".sql") })
	slices.SortFunc(entries, func(a, b entry) int { return strings.Compare(a.path, b.path) })
	var numbers []protocol.ID
	for _, e := range entries {
		number, ok := migrationNumber(e)
		if !ok || slices.Contains(numbers, number) {
			return nil, nil, refused("unexpected migration entry")
		}
		numbers = append(numbers, number)
	}
	if len(numbers) == 0 {
		return nil, nil, refused("the source has no migration")
	}
	slices.Sort(numbers)
	return entries, numbers, nil
}

func migrationNumber(e entry) (protocol.ID, bool) {
	m := migrationFile.FindStringSubmatch(e.path)
	if m == nil || e.kind != "blob" || e.mode != "100644" {
		return 0, false
	}
	number, err := strconv.ParseUint(m[1], 10, 64)
	return protocol.ID(number), err == nil
}

func (r repository) versions(ctx context.Context, commit protocol.SHA, migrations []protocol.ID) (protocol.Versions, error) {
	raw, err := r.file(ctx, commit, documentsPath)
	if err != nil {
		return protocol.Versions{}, err
	}
	var released struct {
		Accepted []protocol.ID `json:"acceptedVersions"`
	}
	if err := json.Unmarshal(raw, &released); err != nil {
		return protocol.Versions{}, refused("%s is malformed", documentsPath)
	}
	slices.Sort(released.Accepted)
	out := protocol.Versions{Migrations: migrations, Documents: released.Accepted}
	tooHigh := func(v protocol.ID) bool { return v > maxVersion }
	if len(released.Accepted) == 0 || slices.ContainsFunc(released.Accepted, tooHigh) || out.Validate() != nil {
		return protocol.Versions{}, refused("%s lists no usable versions", documentsPath)
	}
	return out, nil
}
