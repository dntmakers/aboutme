package auth

import (
	"encoding/json"
	"io"
	"net/http"

	"danny.vn/aboutme/apps/server/internal/api"
)

const nativeAssociationCacheControl = "public, max-age=3600"

const nativeCallbackText = "Hãy mở ứng dụng aboutme và đăng nhập lại.\nOpen the aboutme app and sign in again.\n"

type appleAssociation struct {
	WebCredentials appleWebCredentials `json:"webcredentials"`
}

type appleWebCredentials struct {
	Apps []string `json:"apps"`
}

type androidAssociation struct {
	Relation []string      `json:"relation"`
	Target   androidTarget `json:"target"`
}

type androidTarget struct {
	Namespace    string   `json:"namespace"`
	PackageName  string   `json:"package_name"`
	Fingerprints []string `json:"sha256_cert_fingerprints"`
}

func appleAssociationHandler(appID string) http.Handler {
	return associationHandler(appleAssociation{WebCredentials: appleWebCredentials{Apps: []string{appID}}})
}

func androidAssociationHandler(certs []string) http.Handler {
	return associationHandler([]androidAssociation{{
		Relation: []string{"delegate_permission/common.handle_all_urls"},
		Target:   androidTarget{Namespace: "android_app", PackageName: NativeClientID, Fingerprints: certs},
	}})
}

func associationHandler(document any) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			api.WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed on this route")
			return
		}
		body, err := json.Marshal(document)
		if err != nil {
			api.WriteError(w, http.StatusInternalServerError, "internal_error", "an internal error occurred")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", nativeAssociationCacheControl)
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			if _, writeErr := w.Write(body); writeErr != nil {
				return
			}
		}
	})
}

func handleNativeCallback(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", api.CacheControlNoStore)
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.WriteHeader(http.StatusBadRequest)
	if _, writeErr := io.WriteString(w, nativeCallbackText); writeErr != nil {
		return
	}
}
