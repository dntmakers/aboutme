package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/accountapi"
	"danny.vn/aboutme/apps/server/internal/config"
	"danny.vn/aboutme/apps/server/internal/secondfactor"
	"danny.vn/aboutme/apps/server/internal/store"
)

const totpKeyStatusCommandName = "totp-key-status"

func runTOTPKeyStatus(args []string) error {
	if len(args) != 0 {
		return accountDeleteExitError{code: 2, message: "usage: server totp-key-status"}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return executeTOTPKeyStatus(ctx, os.Getenv, os.Stdout)
}

func executeTOTPKeyStatus(ctx context.Context, getenv func(string) string, output io.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, operatorReadTimeout)
	defer cancel()
	cfg, err := config.LoadTOTPReencryptJob(getenv)
	if err != nil {
		return errors.New("totp-key-status failed")
	}
	ring, err := secondfactor.NewTOTPKeyRing(cfg.TOTPActiveKey, cfg.TOTPPreviousKey, rand.Reader)
	if err != nil {
		return errors.New("totp-key-status failed")
	}
	pool, err := store.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return errors.New("totp-key-status failed")
	}
	defer closeOperatorReadPool(ctx, pool)
	return reportTOTPKeyStatus(ctx, output, func(readCtx context.Context) (secondfactor.TOTPKeyStatus, error) {
		var status secondfactor.TOTPKeyStatus
		snapshotErr := accountapi.ReadOperatorSnapshot(readCtx, pool, func(snapshotCtx context.Context, tx pgx.Tx) error {
			var readErr error
			status, readErr = secondfactor.ReadTOTPKeyStatus(snapshotCtx, tx, ring)
			return readErr
		})
		return status, snapshotErr
	})
}

func reportTOTPKeyStatus(ctx context.Context, output io.Writer, read func(context.Context) (secondfactor.TOTPKeyStatus, error)) error {
	status, err := read(ctx)
	if err != nil || status.CredentialsOffActive < 0 || status.EnrollmentsOffActive < 0 {
		return errors.New("totp-key-status failed")
	}
	result := struct {
		Success              bool    `json:"success"`
		ActiveKeyID          string  `json:"activeKeyId"`
		PreviousKeyID        *string `json:"previousKeyId"`
		CredentialsOffActive int64   `json:"credentialsOffActive"`
		EnrollmentsOffActive int64   `json:"enrollmentsOffActive"`
	}{true, status.ActiveKeyID, status.PreviousKeyID, status.CredentialsOffActive, status.EnrollmentsOffActive}
	if err := json.NewEncoder(output).Encode(result); err != nil {
		return errors.New("totp-key-status failed")
	}
	return nil
}
