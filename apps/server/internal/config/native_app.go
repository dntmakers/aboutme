package config

import (
	"fmt"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const (
	nativeAppEnabledName         = "NATIVE_APP_ENABLED"
	nativeAppIOSAppIDName        = "NATIVE_APP_IOS_APP_ID"
	nativeAppAndroidCertsName    = "NATIVE_APP_ANDROID_CERT_SHA256"
	nativeAppMinBuildIOSName     = "NATIVE_APP_MIN_BUILD_IOS"
	nativeAppMinBuildAndroidName = "NATIVE_APP_MIN_BUILD_ANDROID"
	nativeAppDevRedirectName     = "NATIVE_APP_DEV_REDIRECT"
)

const maxNativeAppAndroidCerts = 8

var (
	nativeAppIOSAppID    = regexp.MustCompile(`^[A-Z0-9]{10}\.vn\.aboutme\.app$`)
	nativeAppAndroidCert = regexp.MustCompile(`^[0-9A-F]{2}(:[0-9A-F]{2}){31}$`)
)

type NativeAppConfig struct {
	Enabled             bool
	IOSAppID            string
	AndroidCertSHA256   []string
	MinimumBuildIOS     int32
	MinimumBuildAndroid int32
	DevelopmentRedirect bool
}

func loadNativeAppConfig(getenv func(string) string, publicOrigin string) (NativeAppConfig, error) {
	var cfg NativeAppConfig
	var err error
	if cfg.Enabled, err = loadNativeAppSwitch(getenv, nativeAppEnabledName); err != nil {
		return NativeAppConfig{}, err
	}
	if cfg.DevelopmentRedirect, err = loadNativeAppSwitch(getenv, nativeAppDevRedirectName); err != nil {
		return NativeAppConfig{}, err
	}
	cfg.IOSAppID = strings.TrimSpace(getenv(nativeAppIOSAppIDName))
	if cfg.IOSAppID != "" && !nativeAppIOSAppID.MatchString(cfg.IOSAppID) {
		return NativeAppConfig{}, fmt.Errorf("config: %s must be <10-character team ID>.vn.aboutme.app", nativeAppIOSAppIDName)
	}
	if cfg.AndroidCertSHA256, err = loadNativeAppAndroidCerts(getenv(nativeAppAndroidCertsName)); err != nil {
		return NativeAppConfig{}, err
	}
	if cfg.MinimumBuildIOS, err = loadNativeAppBuild(getenv, nativeAppMinBuildIOSName); err != nil {
		return NativeAppConfig{}, err
	}
	if cfg.MinimumBuildAndroid, err = loadNativeAppBuild(getenv, nativeAppMinBuildAndroidName); err != nil {
		return NativeAppConfig{}, err
	}
	if cfg.DevelopmentRedirect && !loopbackOrigin(publicOrigin) {
		return NativeAppConfig{}, fmt.Errorf("config: %s is allowed only when the PUBLIC_ORIGIN host is localhost or a loopback address", nativeAppDevRedirectName)
	}
	if cfg.Enabled && cfg.IOSAppID == "" && len(cfg.AndroidCertSHA256) == 0 {
		return NativeAppConfig{}, fmt.Errorf("config: %s needs %s or %s", nativeAppEnabledName, nativeAppIOSAppIDName, nativeAppAndroidCertsName)
	}
	return cfg, nil
}

func loadNativeAppSwitch(getenv func(string) string, name string) (bool, error) {
	switch strings.TrimSpace(getenv(name)) {
	case "", "false":
		return false, nil
	case "true":
		return true, nil
	default:
		return false, fmt.Errorf("config: %s must be true or false", name)
	}
}

func loadNativeAppBuild(getenv func(string) string, name string) (int32, error) {
	raw := strings.TrimSpace(getenv(name))
	if raw == "" {
		return 1, nil
	}
	build, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || build < 1 {
		return 0, fmt.Errorf("config: %s must be a whole number from 1 to 2147483647", name)
	}
	return int32(build), nil
}

func loadNativeAppAndroidCerts(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	fields := strings.Split(raw, ",")
	if len(fields) > maxNativeAppAndroidCerts {
		return nil, fmt.Errorf("config: %s: at most %d digests", nativeAppAndroidCertsName, maxNativeAppAndroidCerts)
	}
	certs := make([]string, 0, len(fields))
	seen := make(map[string]bool, len(fields))
	for i, field := range fields {
		cert := strings.ToUpper(strings.TrimSpace(field))
		if !nativeAppAndroidCert.MatchString(cert) {
			return nil, fmt.Errorf("config: %s: entry %d is not 32 colon-separated hexadecimal bytes", nativeAppAndroidCertsName, i+1)
		}
		if seen[cert] {
			return nil, fmt.Errorf("config: %s: entry %d is repeated", nativeAppAndroidCertsName, i+1)
		}
		seen[cert] = true
		certs = append(certs, cert)
	}
	return certs, nil
}

func loopbackOrigin(origin string) bool {
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}
	if parsed.Hostname() == "localhost" {
		return true
	}
	addr, err := netip.ParseAddr(parsed.Hostname())
	return err == nil && addr.Unmap().IsLoopback()
}
