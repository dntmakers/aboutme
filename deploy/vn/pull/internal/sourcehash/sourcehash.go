package sourcehash

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const (
	vnDir         = "deploy/vn"
	pullDir       = vnDir + "/pull"
	hostCommand   = pullDir + "/cmd/aboutme-deploy"
	laptopCommand = pullDir + "/cmd/aboutme-deploy-check"
	versionsPath  = pullDir + "/control/versions.json"
	installerPath = pullDir + "/install-control.sh"
	unitsDir      = pullDir + "/units"
	ansibleConfig = "ansible.cfg"
	profileName   = "default.pgo"
)

type listedModule struct {
	Path, Version, Sum string
	Main               bool
	GoVersion          string
	Replace            *listedModule
}

type listedPackage struct {
	ImportPath, Dir, DefaultGODEBUG                string
	Standard                                       bool
	Module                                         *listedModule
	GoFiles, SFiles, HFiles, SysoFiles, EmbedFiles []string
}

type inputs struct {
	root  string
	lines map[string]bool
}

func Hash(ctx context.Context, root string) (protocol.Hash, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("sourcehash: resolve root: %w", err)
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("sourcehash: resolve root: %w", err)
	}
	in := inputs{root: root, lines: map[string]bool{}}
	if err := in.addBuilt(ctx); err != nil {
		return "", fmt.Errorf("sourcehash: %w", err)
	}
	if err := in.addShipped(); err != nil {
		return "", fmt.Errorf("sourcehash: %w", err)
	}
	lines := make([]string, 0, len(in.lines))
	for line := range in.lines {
		lines = append(lines, line)
	}
	slices.Sort(lines)
	return protocol.HashBytes([]byte(strings.Join(lines, ""))), nil
}

func (in inputs) addBuilt(ctx context.Context) error {
	args := []string{"list", "-deps", "-json=ImportPath,Dir,DefaultGODEBUG,Standard,Module,GoFiles,SFiles,HFiles,SysoFiles,EmbedFiles", "./" + hostCommand}
	switch _, err := os.Stat(filepath.Join(in.root, filepath.FromSlash(laptopCommand))); {
	case err == nil:
		args = append(args, "./"+laptopCommand)
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	cmd := exec.CommandContext(ctx, "go", args...) //nolint:gosec // every argument is a constant of this file
	cmd.Dir = in.root
	cmd.Env = append(os.Environ(),
		"GOOS=linux", "GOARCH=amd64", "GOAMD64=v1", "CGO_ENABLED=0", "GOFIPS140=off",
		"GOFLAGS=-mod=readonly", "GOWORK=off")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("go list: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	decoder := json.NewDecoder(bytes.NewReader(out))
	for {
		var pkg listedPackage
		if err := decoder.Decode(&pkg); errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return fmt.Errorf("decode go list output: %w", err)
		}
		if err := in.addPackage(pkg); err != nil {
			return err
		}
	}
}

func (in inputs) addPackage(pkg listedPackage) error {
	if pkg.Standard {
		return nil
	}
	if pkg.Module == nil {
		return fmt.Errorf("package %s has no module", pkg.ImportPath)
	}
	if !pkg.Module.Main {
		module := pkg.Module
		if module.Replace != nil {
			module = module.Replace
		}
		if module.Version == "" || module.Sum == "" {
			return fmt.Errorf("module %s has no version and checksum", pkg.Module.Path)
		}
		in.lines["module "+pkg.Module.Path+" "+module.Path+" "+module.Version+" "+module.Sum+"\n"] = true
		return nil
	}
	in.lines["language "+pkg.Module.GoVersion+"\n"] = true
	if pkg.DefaultGODEBUG != "" {
		in.lines["godebug "+pkg.ImportPath+" "+pkg.DefaultGODEBUG+"\n"] = true
	}
	for _, name := range slices.Concat(pkg.GoFiles, pkg.SFiles, pkg.HFiles, pkg.SysoFiles, pkg.EmbedFiles) {
		relative, err := filepath.Rel(in.root, filepath.Join(pkg.Dir, filepath.FromSlash(name)))
		if err != nil {
			return err
		}
		if relative = filepath.ToSlash(relative); relative == versionsPath {
			continue
		}
		if err := in.addFile(relative); err != nil {
			return err
		}
	}
	return nil
}

func (in inputs) addShipped() error {
	return fs.WalkDir(os.DirFS(in.root), vnDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		unit := strings.HasPrefix(path, unitsDir+"/") && !strings.HasPrefix(entry.Name(), ".")
		profile := path == hostCommand+"/"+profileName || path == laptopCommand+"/"+profileName
		if !unit && !profile && path != installerPath && entry.Name() != ansibleConfig {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("%s is not a regular file", path)
		}
		return in.addFile(path)
	})
}

func (in inputs) addFile(relative string) error {
	if !filepath.IsLocal(filepath.FromSlash(relative)) || strings.ContainsAny(relative, "\r\n") {
		return fmt.Errorf("file %q is outside the tree or has a line break in its name", relative)
	}
	data, err := os.ReadFile(filepath.Join(in.root, filepath.FromSlash(relative)))
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	in.lines["file "+relative+" "+hex.EncodeToString(sum[:])+"\n"] = true
	return nil
}
