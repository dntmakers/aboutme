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

func Check(ctx context.Context, root string, base []byte) (protocol.Hash, error) {
	before, err := protocol.Decode[protocol.ControlVersions](base)
	if err != nil {
		return "", fmt.Errorf("sourcehash: base versions.json: %w", err)
	}
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(versionsPath)))
	if err != nil {
		return "", fmt.Errorf("sourcehash: %w", err)
	}
	after, err := protocol.Decode[protocol.ControlVersions](raw)
	if err != nil {
		return "", fmt.Errorf("sourcehash: versions.json: %w", err)
	}
	if len(after) < len(before) || !slices.Equal(before, after[:len(before)]) {
		return "", errors.New("sourcehash: versions.json changes or removes an entry of the comparison base")
	}
	hash, err := Hash(ctx, root)
	if err != nil {
		return "", err
	}
	if len(after) == 0 {
		switch _, err := os.Stat(filepath.Join(root, filepath.FromSlash(installerPath))); {
		case errors.Is(err, fs.ErrNotExist):
			return hash, nil
		case err != nil:
			return "", fmt.Errorf("sourcehash: %w", err)
		}
		return "", fmt.Errorf("sourcehash: versions.json needs a first entry with source hash %s beside %s", hash, installerPath)
	}
	if last := after[len(after)-1]; last.SourceHash != hash {
		return "", fmt.Errorf("sourcehash: the source hash is %s; append a versions.json entry above version %d", hash, last.Version)
	}
	return hash, nil
}
