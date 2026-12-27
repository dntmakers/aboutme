package auth

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
)

type nativeAuthorization struct {
	ClientID            string
	RedirectURI         string
	ResponseType        string
	CodeChallenge       string
	CodeChallengeMethod string
	State               string
	Platform            string
	Purpose             string
}

func (n *nativeApp) validate(a nativeAuthorization) error {
	if a.ClientID != NativeClientID || !slices.Contains(n.redirects, a.RedirectURI) || a.ResponseType != "code" ||
		!isNativeSecretText(a.CodeChallenge) || a.CodeChallengeMethod != "S256" || !isNativeSecretText(a.State) ||
		(a.Platform != nativePlatformIOS && a.Platform != nativePlatformAndroid) ||
		(a.Purpose != nativePurposeSignIn && a.Purpose != nativePurposeReauth) {
		return errNativeRequestInvalid
	}
	if !n.platformEnabled(a.Platform) {
		return errNativePlatformOff
	}
	return nil
}

func (n *nativeApp) parseAuthorizationQuery(rawQuery string) (nativeAuthorization, error) {
	values, err := url.ParseQuery(rawQuery)
	if err != nil {
		return nativeAuthorization{}, errNativeRequestInvalid
	}
	var a nativeAuthorization
	fields := map[string]*string{
		"client_id":             &a.ClientID,
		"redirect_uri":          &a.RedirectURI,
		"response_type":         &a.ResponseType,
		"code_challenge":        &a.CodeChallenge,
		"code_challenge_method": &a.CodeChallengeMethod,
		"state":                 &a.State,
		"platform":              &a.Platform,
		"purpose":               &a.Purpose,
	}
	if len(values) != len(fields) {
		return nativeAuthorization{}, errNativeRequestInvalid
	}
	for name, value := range values {
		target, known := fields[name]
		if !known || len(value) != 1 {
			return nativeAuthorization{}, errNativeRequestInvalid
		}
		*target = value[0]
	}
	return a, n.validate(a)
}

func (n *nativeApp) readDecision(w http.ResponseWriter, r *http.Request) (nativeAuthorization, bool, error) {
	var a nativeAuthorization
	var decision string
	if err := readNativeFields(w, r, map[string]*string{
		"clientId":            &a.ClientID,
		"redirectUri":         &a.RedirectURI,
		"responseType":        &a.ResponseType,
		"codeChallenge":       &a.CodeChallenge,
		"codeChallengeMethod": &a.CodeChallengeMethod,
		"state":               &a.State,
		"platform":            &a.Platform,
		"purpose":             &a.Purpose,
		"decision":            &decision,
	}); err != nil {
		return nativeAuthorization{}, false, err
	}
	if decision != "approve" && decision != "deny" {
		return nativeAuthorization{}, false, errNativeRequestInvalid
	}
	return a, decision == "approve", n.validate(a)
}

func readNativeFields(w http.ResponseWriter, r *http.Request, fields map[string]*string) error {
	if r.URL.RawQuery != "" {
		return errNativeRequestInvalid
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, nativeMaxBodyBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return errPasswordBodyTooLarge
		}
		return errNativeRequestInvalid
	}
	if decodeStrictStringObject(body, fields) != nil {
		return errNativeRequestInvalid
	}
	for _, value := range fields {
		if *value == "" {
			return errNativeRequestInvalid
		}
	}
	return nil
}
