package main

import (
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/corazawaf/coraza/v3"
	"github.com/corazawaf/coraza/v3/debuglog"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestWAFMetadataEncoder(t *testing.T) {
	t.Parallel()

	const secret = "cookiemarker7c2e"
	entry := zapcore.Entry{
		Time:       time.Unix(1_700_000_000, 0),
		Level:      zapcore.WarnLevel,
		LoggerName: "http.handlers.waf",
		Message: "[client \"203.0.113.8\"] Coraza: Warning. XSS found within " + secret +
			" [file \"@owasp_crs/REQUEST-941-APPLICATION-ATTACK-XSS.conf\"] [line \"130\"]" +
			" [id \"941100\"] [rev \"\"] [msg \"XSS Attack Detected\"] [data \"Matched Data: " + secret + "\"]",
	}

	encoder := newWAFMetadataEncoder()
	encoder.AddString("kind", secret)
	encoded, err := encoder.Clone().EncodeEntry(entry, []zapcore.Field{
		zap.String("request", secret),
		zap.String("client_ip", "203.0.113.8"),
		zap.String("kind", secret),
	})
	if err != nil {
		t.Fatal(err)
	}
	line := encoded.String()
	if strings.Contains(line, secret) || strings.Contains(line, "203.0.113.8") || strings.Contains(line, "REQUEST-941") {
		t.Fatalf("encoded WAF diagnostic leaked source data: %s", line)
	}
	var got map[string]any
	if err := json.Unmarshal(encoded.Bytes(), &got); err != nil {
		t.Fatalf("decode WAF diagnostic: %v", err)
	}
	if len(got) != 5 || got["msg"] != "waf_rule_match" || got["rule_id"] != float64(941100) {
		t.Fatalf("encoded WAF diagnostic = %#v", got)
	}
	if got["level"] != "warn" || got["logger"] != "http.handlers.waf" || got["ts"] != float64(1_700_000_000) {
		t.Fatalf("encoded WAF diagnostic metadata = %#v", got)
	}
}

func TestWAFMetadataEncoderFailsClosed(t *testing.T) {
	t.Parallel()

	for _, message := range []string{
		"unknown shape with tokenmarker3f8a and id 941100",
		`[id "941100"] tokenmarker3f8a`,
		`[file "x"] [line "1"] [id "941100"] [rev ""] [file "x"] [line "2"] [id "941110"] [rev ""] tokenmarker3f8a`,
	} {
		encoded, err := newWAFMetadataEncoder().EncodeEntry(zapcore.Entry{Message: message}, nil)
		if err != nil {
			t.Fatal(err)
		}
		line := encoded.String()
		if strings.Contains(line, "tokenmarker3f8a") || strings.Contains(line, "941100") || strings.Contains(line, "941110") {
			t.Fatalf("unknown WAF message leaked source data: %s", line)
		}
		var got map[string]any
		if err := json.Unmarshal(encoded.Bytes(), &got); err != nil {
			t.Fatalf("decode WAF diagnostic: %v", err)
		}
		if got["msg"] != "waf_rule_match_unparsed" {
			t.Fatalf("unknown WAF diagnostic = %#v", got)
		}
		if _, exists := got["rule_id"]; exists {
			t.Fatalf("unknown WAF diagnostic has rule_id: %#v", got)
		}
		if _, exists := got["kind"]; exists {
			t.Fatalf("unknown WAF diagnostic has kind: %#v", got)
		}
	}
}

func TestWAFMetadataEncoderRecognizesCorazaSetvarDiagnostic(t *testing.T) {
	t.Parallel()

	const secret = "tokenmarker3f8a"
	var upstreamMessages []string
	logger := debuglog.DefaultWithPrinterFactory(func(io.Writer) debuglog.Printer {
		return func(_ debuglog.Level, message, _ string) {
			upstreamMessages = append(upstreamMessages, message)
		}
	}).WithLevel(debuglog.LevelInfo)
	waf, err := coraza.NewWAF(coraza.NewWAFConfig().WithDebugLogger(logger).WithDirectives(`
SecRuleEngine DetectionOnly
SecAction "id:1001,phase:1,pass,nolog,setvar:tx.value=tokenmarker3f8a,setvar:tx.value=+1"
`))
	if err != nil {
		t.Fatal(err)
	}
	tx := waf.NewTransaction()
	t.Cleanup(func() {
		if err := tx.Close(); err != nil {
			t.Errorf("close Coraza transaction: %v", err)
		}
	})
	tx.ProcessRequestHeaders()
	if len(upstreamMessages) != 1 {
		t.Fatalf("Coraza setvar messages = %q, want one", upstreamMessages)
	}
	if strings.Contains(upstreamMessages[0], secret) {
		t.Fatalf("Coraza setvar message carries the value: %q", upstreamMessages[0])
	}
	assertWAFMetadata(t, upstreamMessages[0], "waf_engine_diagnostic", "setvar_value_not_integer")
}

func TestWAFRejectsDisabledSchemaOperator(t *testing.T) {
	t.Parallel()

	_, err := coraza.NewWAF(coraza.NewWAFConfig().WithDirectives(
		`SecRule REQUEST_BODY "@validateSchema schema.json" "id:1002,phase:2,deny"`))
	if err == nil || !strings.Contains(err.Error(), "operator validateSchema not found") {
		t.Fatalf("compile @validateSchema rule: error = %v, want an unknown operator", err)
	}
}
