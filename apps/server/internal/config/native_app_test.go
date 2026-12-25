package config_test

import (
	"reflect"
	"strings"
	"testing"

	"danny.vn/aboutme/apps/server/internal/config"
)

const nativeIOSAppID = "ABCDE12345.vn.aboutme.app"

var nativeAndroidCert = strings.Repeat("0A:", 31) + "0A"

func nativeVars(overrides map[string]string) map[string]string {
	vars := validBaseVars()
	for name, value := range overrides {
		vars[name] = value
	}
	return vars
}

func TestLoad_NativeAppDefaultsToOff(t *testing.T) {
	t.Parallel()
	got, err := config.Load(env(validBaseVars()))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if want := (config.NativeAppConfig{MinimumBuildIOS: 1, MinimumBuildAndroid: 1}); !reflect.DeepEqual(got.NativeApp, want) {
		t.Fatalf("NativeApp = %+v, want %+v", got.NativeApp, want)
	}
}

func TestLoad_NativeAppValues(t *testing.T) {
	t.Parallel()
	second := strings.Repeat("ff:", 31) + "ff"
	got, err := config.Load(env(nativeVars(map[string]string{
		"NATIVE_APP_ENABLED": "true", "NATIVE_APP_IOS_APP_ID": nativeIOSAppID,
		"NATIVE_APP_ANDROID_CERT_SHA256": nativeAndroidCert + ", " + second,
		"NATIVE_APP_MIN_BUILD_IOS":       "12", "NATIVE_APP_MIN_BUILD_ANDROID": "34",
	})))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	want := config.NativeAppConfig{
		Enabled: true, IOSAppID: nativeIOSAppID, AndroidCertSHA256: []string{nativeAndroidCert, strings.ToUpper(second)},
		MinimumBuildIOS: 12, MinimumBuildAndroid: 34,
	}
	if !reflect.DeepEqual(got.NativeApp, want) {
		t.Fatalf("NativeApp = %+v, want %+v", got.NativeApp, want)
	}
}

func TestLoad_NativeAppNeedsOnlyOnePlatform(t *testing.T) {
	t.Parallel()
	for name, vars := range map[string]map[string]string{
		"ios":     {"NATIVE_APP_IOS_APP_ID": nativeIOSAppID},
		"android": {"NATIVE_APP_ANDROID_CERT_SHA256": nativeAndroidCert},
	} {
		vars["NATIVE_APP_ENABLED"] = "true"
		if got, err := config.Load(env(nativeVars(vars))); err != nil || !got.NativeApp.Enabled {
			t.Errorf("%s: enabled = %v, error = %v", name, got.NativeApp.Enabled, err)
		}
	}
}

func TestLoad_NativeAppRefusesInvalidValues(t *testing.T) {
	t.Parallel()
	for name, vars := range map[string]map[string]string{
		"on without a platform":      {"NATIVE_APP_ENABLED": "true"},
		"switch":                     {"NATIVE_APP_ENABLED": "yes"},
		"app ID without a team":      {"NATIVE_APP_IOS_APP_ID": "vn.aboutme.app"},
		"app ID with another bundle": {"NATIVE_APP_IOS_APP_ID": "ABCDE12345.vn.aboutme.other"},
		"certificate length":         {"NATIVE_APP_ANDROID_CERT_SHA256": nativeAndroidCert[:92]},
		"certificate alphabet":       {"NATIVE_APP_ANDROID_CERT_SHA256": "ZZ" + nativeAndroidCert[2:]},
		"empty certificate entry":    {"NATIVE_APP_ANDROID_CERT_SHA256": nativeAndroidCert + ","},
		"repeated certificate":       {"NATIVE_APP_ANDROID_CERT_SHA256": nativeAndroidCert + "," + strings.ToLower(nativeAndroidCert)},
		"zero build":                 {"NATIVE_APP_MIN_BUILD_IOS": "0"},
		"fractional build":           {"NATIVE_APP_MIN_BUILD_ANDROID": "1.5"},
		"oversized build":            {"NATIVE_APP_MIN_BUILD_ANDROID": "2147483648"},
		"development redirect in production": {
			"NATIVE_APP_ENABLED": "true", "NATIVE_APP_IOS_APP_ID": nativeIOSAppID, "NATIVE_APP_DEV_REDIRECT": "true",
		},
		"development redirect switch": {"PUBLIC_ORIGIN": "https://localhost:20443", "NATIVE_APP_DEV_REDIRECT": "1"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := config.Load(env(nativeVars(vars)))
			if err == nil || !strings.Contains(err.Error(), "NATIVE_APP_") {
				t.Fatalf("Load() error = %v, want a NATIVE_APP_ error", err)
			}
		})
	}
}

func TestLoad_NativeAppDevelopmentRedirectNeedsALoopbackOrigin(t *testing.T) {
	t.Parallel()
	for origin, allowed := range map[string]bool{
		"https://localhost:20443": true, "https://127.0.0.1:20443": true, "https://[::1]:20443": true,
		"https://aboutme.vn": false, "https://localhost.aboutme.vn": false, "https://192.0.2.1": false,
	} {
		t.Run(origin, func(t *testing.T) {
			t.Parallel()
			got, err := config.Load(env(nativeVars(map[string]string{
				"PUBLIC_ORIGIN": origin, "NATIVE_APP_ENABLED": "true", "NATIVE_APP_IOS_APP_ID": nativeIOSAppID, "NATIVE_APP_DEV_REDIRECT": "true",
			})))
			if allowed != (err == nil) || got.NativeApp.DevelopmentRedirect != allowed {
				t.Fatalf("development redirect = %v, error = %v, want allowed %v", got.NativeApp.DevelopmentRedirect, err, allowed)
			}
		})
	}
}
