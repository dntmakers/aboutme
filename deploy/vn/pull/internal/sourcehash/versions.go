package sourcehash

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func Check(ctx context.Context, root, base string) (protocol.Hash, error) {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(versionsPath)))
	if err != nil {
		return "", fmt.Errorf("sourcehash: restore versions.json from Git: %w", err)
	}
	head, err := protocol.Decode[protocol.ControlVersions](raw)
	if err != nil {
		return "", fmt.Errorf("sourcehash: versions.json is not a canonical list; restore it from Git and append an entry: %w", err)
	}
	accepted, err := history(ctx, root, base, raw)
	if err != nil {
		return "", fmt.Errorf("sourcehash: %w", err)
	}
	if !extends(head, accepted) {
		return "", rewritten(head, accepted)
	}
	return matches(ctx, root, head)
}

func rewritten(head, accepted protocol.ControlVersions) error {
	i := 0
	for i < len(head) && head[i] == accepted[i] {
		i++
	}
	return fmt.Errorf("sourcehash: versions.json changes or removes an entry that a release or an earlier commit holds; "+
		"restore version %d with source hash %s and append a new version above version %d",
		accepted[i].Version, accepted[i].SourceHash, accepted[len(accepted)-1].Version)
}

func extends(list, prefix protocol.ControlVersions) bool {
	return len(list) >= len(prefix) && slices.Equal(list[:len(prefix)], prefix)
}

func matches(ctx context.Context, root string, list protocol.ControlVersions) (protocol.Hash, error) {
	hash, err := Hash(ctx, root)
	if err != nil {
		return "", err
	}
	if len(list) == 0 {
		switch _, err := os.Stat(filepath.Join(root, filepath.FromSlash(installerPath))); {
		case errors.Is(err, fs.ErrNotExist):
			return hash, nil
		case err != nil:
			return "", fmt.Errorf("sourcehash: %w", err)
		}
		return "", fmt.Errorf("sourcehash: versions.json needs a first entry with source hash %s beside %s", hash, installerPath)
	}
	if last := list[len(list)-1]; last.SourceHash != hash {
		return "", fmt.Errorf("sourcehash: the source hash is %s; append a versions.json entry above version %d", hash, last.Version)
	}
	return hash, nil
}
