package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/accountapi"
)

type reviewOperator interface {
	ReviewForOperator(context.Context, uuid.UUID) (accountapi.ReportedReview, error)
	DeleteAccountByReview(context.Context, uuid.UUID, uuid.UUID) (accountapi.Account, error)
}

func parseReviewDeleteArgs(args []string) (accountDeleteArgs, bool) {
	var parsed accountDeleteArgs
	switch {
	case args[0] == "show-review" && len(args) == 2:
	case args[0] == "confirm-review" && len(args) == 3:
		user, ok := canonicalID(args[2])
		if !ok {
			return accountDeleteArgs{}, false
		}
		parsed.confirm, parsed.userID = true, user
	default:
		return accountDeleteArgs{}, false
	}
	review, ok := canonicalID(args[1])
	if !ok {
		return accountDeleteArgs{}, false
	}
	parsed.review = review
	return parsed, true
}

func canonicalID(raw string) (uuid.UUID, bool) {
	id, err := uuid.Parse(raw)
	return id, err == nil && id != uuid.Nil && id.String() == raw
}

func executeReviewDelete(ctx context.Context, service reviewOperator, args accountDeleteArgs, output io.Writer, logger *slog.Logger) error {
	if args.confirm {
		account, err := service.DeleteAccountByReview(ctx, args.review, args.userID)
		return reportReviewDelete(output, logger, args, account, err)
	}
	reported, err := service.ReviewForOperator(ctx, args.review)
	if err != nil {
		return reportReviewFailure(output, logger, args, err)
	}
	lines := []string{
		fmt.Sprintf("account user=%s slugs=%s", reported.UserID, strings.Join(reported.Slugs, ",")),
		fmt.Sprintf("review id=%s saved=%s name=%s", reported.ReviewID, reported.SavedAt.UTC().Format(time.RFC3339), asciiJSON(reported.Name)),
	}
	for _, comment := range reported.Comments {
		lines = append(lines, "comment "+asciiJSON(comment))
	}
	logger.Info(accountDeleteCommandName, "action", args.action(), "outcome", "shown", "review", args.review.String(), "user", reported.UserID.String(), "slugs", reported.Slugs)
	return accountDeleteResult(output, 0, strings.Join(lines, "\n"))
}

func reportReviewDelete(output io.Writer, logger *slog.Logger, args accountDeleteArgs, account accountapi.Account, err error) error {
	if err != nil {
		return reportReviewFailure(output, logger, args, err)
	}
	logger.Info(accountDeleteCommandName, "action", args.action(), "outcome", "deleted", "review", args.review.String(), "user", account.UserID.String(), "slugs", account.Slugs)
	return accountDeleteResult(output, 0, fmt.Sprintf("deleted user=%s slugs=%s", account.UserID, strings.Join(account.Slugs, ",")))
}

func reportReviewFailure(output io.Writer, logger *slog.Logger, args accountDeleteArgs, err error) error {
	switch {
	case errors.Is(err, accountapi.ErrReviewNotFound):
		logger.Info(accountDeleteCommandName, "action", args.action(), "outcome", "not_found", "review", args.review.String())
		return accountDeleteResult(output, accountDeleteNotFoundExitCode, "not found: "+args.review.String())
	case errors.Is(err, accountapi.ErrReviewMismatch):
		logger.Info(accountDeleteCommandName, "action", args.action(), "outcome", "mismatch", "review", args.review.String(), "user", args.userID.String())
		return accountDeleteResult(output, accountDeleteMismatchExitCode,
			fmt.Sprintf("mismatch: %s was not written by %s; nothing deleted", args.review, args.userID))
	case errors.Is(err, accountapi.ErrOutcomeUnknown):
		logger.Error(accountDeleteCommandName, "action", args.action(), "outcome", "unknown", "review", args.review.String(), "user", args.userID.String())
		return accountDeleteUnknown(output, args.userID)
	default:
		return accountDeleteFailed(logger, args, err)
	}
}

func asciiJSON(text string) string {
	raw, err := json.Marshal(text)
	if err != nil {
		return `""`
	}
	var out strings.Builder
	for _, r := range string(raw) {
		if r >= ' ' && r <= '~' {
			out.WriteRune(r)
			continue
		}
		for _, unit := range utf16.Encode([]rune{r}) {
			fmt.Fprintf(&out, `\u%04x`, unit)
		}
	}
	return out.String()
}
