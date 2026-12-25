package protocol_test

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"slices"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func eachObject(t *testing.T, check func(t *testing.T, name string, o object, decode decodeFunc)) {
	t.Helper()
	table := decoders()
	for name, raw := range examples(t) {
		if raw.Kind() != '{' {
			continue
		}
		t.Run(name, func(t *testing.T) { check(t, name, parseObject(t, raw), table[typeName(name)]) })
	}
}

func refused(t *testing.T, decode decodeFunc, raw []byte, what string) {
	t.Helper()
	if _, err := decode(raw); err == nil {
		t.Errorf("accepted %s: %s", what, raw)
	}
}

func TestDecode_RefusesChangedMemberSets(t *testing.T) {
	eachObject(t, func(t *testing.T, name string, o object, decode decodeFunc) {
		names := o.names()
		for _, member := range names {
			refused(t, decode, o.without(member).render(), "missing "+member)
			refused(t, decode, o.render(append([]string{member}, names...)...), "duplicate "+member)
		}
		refused(t, decode, o.with("zz_extra", "1").render(), "unknown member")
		refused(t, decode, o.with("zz_extra", "null").render(), "unknown null member")
		if len(names) > 1 {
			reversed := slices.Clone(names)
			slices.Reverse(reversed)
			refused(t, decode, o.render(reversed...), "reordered members")
		}
	})
}

func TestDecode_AllowsNullOnlyWhereListed(t *testing.T) {
	allowed := map[string][]string{
		"Compatibility":              {"rollback_evidence_hash"},
		"Request":                    {"publication"},
		"Installed":                  {"observer"},
		"Candidate":                  {"observer"},
		"ConfigChange":               {"recovery_binding"},
		"DeliveryState":              {"completion", "config_change", "owner"},
		"Journal":                    {"backup_label", "executor", "high_water", "migration", "pending_step", "proposed_installed", "recovery", "schema_before"},
		"ChallengeReply/pending":     {"binding", "challenge"},
		"Receipt/maintenance":        {"hsts", "nosniff"},
		"Receipt/headers":            {"maintenance_marker"},
		"Receipt/ban":                {"hsts", "maintenance_marker", "nosniff"},
		"AdminCommand/config_begin":  {"recovery_binding"},
		"AdminCommand/config_finish": {"bundle_commit", "recovery_binding"},
		"Status":                     {"cleanup", "config_change", "desired_tag", "operation", "outcome", "phase", "workflow_run_id"},
		"OperationView":              {"last_proposal", "migration", "migration_state", "pending_step", "schema_before"},
		"AdminStatus":                {"operation"},
		"ConfigResult":               {"config_change"},
		"Policy":                     {"approval_workflow_id", "ci_workflow_id", "environment_id", "floor", "release_workflow_id"},
	}
	expectAccepted(t, allowed, "null", func(jsontext.Value) bool { return true })
}

func TestDecode_AllowsZeroOnlyWhereListed(t *testing.T) {
	allowed := map[string][]string{
		"Coordinator":                 {"control_version"},
		"Installed":                   {"applied_config_revision", "config_revision"},
		"Expectation":                 {"generation", "revision"},
		"Executor":                    {"recovery_attempt"},
		"MigrationRun":                {"recovery_attempt"},
		"Receipt/maintenance":         {"http_status"},
		"Receipt/headers":             {"http_status"},
		"Receipt/ban":                 {"http_status"},
		"AdminCommand/pause":          {"revision"},
		"AdminCommand/resume_polling": {"revision"},
		"AdminCommand/config_begin":   {"revision"},
		"AdminCommand/config_finish":  {"revision"},
		"AdminCommand/recover":        {"revision"},
		"VersionResult":               {"control_version"},
		"BaselineFile":                {"gid", "uid"},
		"Quiescence":                  {"migrator_sessions"},
	}
	expectAccepted(t, allowed, "0", func(v jsontext.Value) bool { return v.Kind() == '0' })
}

func TestDecode_ChecksEveryStringExceptFreeText(t *testing.T) {
	allowed := map[string][]string{
		"Executor":       {"invocation_id"},
		"RecoveryRecord": {"migration_state", "reason"},
		"Journal":        {"backup_label", "schema_before"},
		"OperationView":  {"migration_state", "schema_before"},
		"ManagedFile":    {"group", "owner", "source"},
		"BundleEntry":    {"group", "owner"},
		"MigrationEntry": {"path"},
		"BaselineSecret": {"id", "name"},
		"Permit":         {"invocation_id"},
		"PermitUnit":     {"unit"},
		"QuiescenceUnit": {"active_state", "job", "unit"},
	}
	expectAccepted(t, allowed, `"x"`, func(v jsontext.Value) bool { return v.Kind() == '"' })
}

func expectAccepted(t *testing.T, allowed map[string][]string, replacement string, applies func(jsontext.Value) bool) {
	t.Helper()
	eachObject(t, func(t *testing.T, name string, o object, decode decodeFunc) {
		var accepted []string
		for _, member := range o.names() {
			if !applies(o[member]) {
				continue
			}
			if _, err := decode(o.with(member, replacement).render()); err == nil {
				accepted = append(accepted, member)
			}
		}
		if !slices.Equal(accepted, allowed[name]) {
			t.Errorf("%s accepted for %q, want %q", replacement, accepted, allowed[name])
		}
	})
}

func TestDecode_RefusesNumberForms(t *testing.T) {
	forms := []string{
		"1e3", "1E3", "1.0", "1.5", "-0", "-1", "01", "+1",
		"9007199254740992", "9007199254740993", "18446744073709551616", `"1"`, "true", "[1]",
	}
	eachObject(t, func(t *testing.T, name string, o object, decode decodeFunc) {
		for _, member := range o.names() {
			if o[member].Kind() != '0' {
				continue
			}
			for _, form := range forms {
				refused(t, decode, o.with(member, form).render(), member)
			}
		}
	})
}

func TestDecode_AcceptsTheLargestInteger(t *testing.T) {
	o := parseObject(t, examples(t)["Expectation"]).with("revision", "9007199254740991")
	got, err := protocol.Decode[protocol.Expectation](o.render())
	if err != nil || got.Revision != protocol.MaxInteger {
		t.Errorf("revision = %d, %v", got.Revision, err)
	}
}

func TestDecode_RefusesStringForms(t *testing.T) {
	forms := map[string]string{
		"lone high surrogate":    `"\ud800"`,
		"lone low surrogate":     `"\udc00"`,
		"reversed surrogates":    `"\udc00\ud800"`,
		"invalid UTF-8":          "\"\xff\"",
		"encoded surrogate":      "\"\xed\xa0\x80\"",
		"unneeded escape":        `"\u0061"`,
		"escaped slash":          `"\/"`,
		"raw control character":  "\"\x01\"",
		"over 256 bytes":         `"` + strings.Repeat("a", 257) + `"`,
		"over 256 bytes in UTF8": `"` + strings.Repeat("é", 129) + `"`,
	}
	eachObject(t, func(t *testing.T, name string, o object, decode decodeFunc) {
		for _, member := range o.names() {
			if o[member].Kind() != '"' {
				continue
			}
			for what, form := range forms {
				refused(t, decode, o.with(member, form).render(), member+": "+what)
			}
		}
	})
}

func TestDecode_AcceptsText(t *testing.T) {
	base := parseObject(t, examples(t)["RecoveryRecord"])
	for name, form := range map[string]string{
		"256 bytes":       `"` + strings.Repeat("a", 256) + `"`,
		"empty":           `""`,
		"Vietnamese":      `"Khôi phục"`,
		"above the BMP":   `"😀"`,
		"HTML characters": `"<&>"`,
		"escaped control": `"\u0001\n"`,
	} {
		if _, err := protocol.Decode[protocol.RecoveryRecord](base.with("reason", form).render()); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestDecode_ReportsTheRefusalClass(t *testing.T) {
	raw := examples(t)["Request"]
	o := parseObject(t, raw)
	for _, tc := range []struct {
		name string
		raw  []byte
		want error
	}{
		{"empty", nil, protocol.ErrSyntax},
		{"truncated", raw[:len(raw)-1], protocol.ErrSyntax},
		{"trailing value", append(bytes.Clone(raw), "{}"...), protocol.ErrSyntax},
		{"trailing newline", append(bytes.Clone(raw), '\n'), protocol.ErrCanonical},
		{"leading space", append([]byte(" "), raw...), protocol.ErrCanonical},
		{"inner space", bytes.Replace(raw, []byte(`":`), []byte(`": `), 1), protocol.ErrCanonical},
		{"byte order mark", append([]byte("\xef\xbb\xbf"), raw...), protocol.ErrSyntax},
		{"duplicate", o.render(append([]string{"schema"}, o.names()...)...), protocol.ErrSyntax},
		{"unknown", o.with("extra", "1").render(), protocol.ErrSyntax},
		{"other case", bytes.Replace(raw, []byte(`"nonce"`), []byte(`"Nonce"`), 1), protocol.ErrSyntax},
		{"range", o.with("repository_id", "9007199254740992").render(), protocol.ErrInvalid},
		{"next schema", o.with("schema", "2").render(), protocol.ErrInvalid},
		{"null document", []byte("null"), protocol.ErrInvalid},
		{"array document", []byte("[]"), protocol.ErrSyntax},
	} {
		if _, err := protocol.Decode[protocol.Request](tc.raw); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, err, tc.want)
		}
	}
}

func TestDecode_RefusesOversize(t *testing.T) {
	table := decoders()
	for name, limit := range map[string]int{
		"Request": 16 << 10, "AdminCommand": 16 << 10, "Reply": 16 << 10, "Status": 4 << 10,
		"Receipt": 4 << 10, "ChallengeReply": 4 << 10, "Journal": 64 << 10, "DeliveryState": 64 << 10,
	} {
		blank := bytes.Repeat([]byte(" "), limit+1)
		if _, err := table[name](blank); !errors.Is(err, protocol.ErrSize) {
			t.Errorf("%s over the limit: %v", name, err)
		}
		if _, err := table[name](blank[:limit]); !errors.Is(err, protocol.ErrSyntax) {
			t.Errorf("%s at the limit: %v", name, err)
		}
	}
	if _, err := protocol.DecodeEmbedded[protocol.DeliveryState](bytes.Repeat([]byte(" "), 64<<10+1)); !errors.Is(err, protocol.ErrSize) {
		t.Errorf("embedded value over the limit: %v", err)
	}
}

func TestEncode_RefusesWhatDecodeWouldRefuse(t *testing.T) {
	files := make([]protocol.BaselineFile, 1000)
	for i := range files {
		files[i] = protocol.BaselineFile{
			Path: "/etc/aboutme/" + strings.Repeat("a", i%100) + string(rune('a'+i/100)), Mode: "0600",
			Fingerprint: protocol.HashBytes(nil),
		}
	}
	slices.SortFunc(files, func(a, b protocol.BaselineFile) int { return strings.Compare(a.Path, b.Path) })
	var missing *protocol.Binding
	for _, tc := range []struct {
		name  string
		value any
		want  error
	}{
		{"nil", nil, protocol.ErrInvalid},
		{"nil pointer", missing, protocol.ErrInvalid},
		{"open type", map[string]int{}, protocol.ErrInvalid},
		{"zero value", protocol.Binding{}, protocol.ErrInvalid},
		{"oversize", protocol.Baseline{Schema: 1, Files: files}, protocol.ErrSize},
	} {
		if _, err := protocol.Encode(tc.value); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, err, tc.want)
		}
	}
}

func TestDecodeEmbedded_ReadsJQFormatting(t *testing.T) {
	indented := indentedExamples(t)["DeliveryState"]
	if _, err := protocol.Decode[protocol.DeliveryState](indented); !errors.Is(err, protocol.ErrCanonical) {
		t.Errorf("Decode of jq output: %v", err)
	}
	got, err := protocol.DecodeEmbedded[protocol.DeliveryState](indented)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := protocol.Encode(got)
	if err != nil || string(encoded) != string(examples(t)["DeliveryState"]) {
		t.Errorf("canonical value = %s, %v", encoded, err)
	}
}

func TestDecodeEmbedded_KeepsTheClosedRules(t *testing.T) {
	o := parseObject(t, examples(t)["Expectation"])
	names := o.names()
	for name, raw := range map[string][]byte{
		"missing":         o.without("paused").render(),
		"unknown":         o.with("extra", "1").render(),
		"duplicate":       o.render(append([]string{"paused"}, names...)...),
		"null":            o.with("paused", "null").render(),
		"rounded integer": o.with("revision", "9007199254740993").render(),
		"fraction":        o.with("revision", "1.5").render(),
		"lone surrogate":  o.with("epoch", `"\ud800"`).render(),
		"trailing value":  append(o.render(), "{}"...),
	} {
		if _, err := protocol.DecodeEmbedded[protocol.Expectation](raw); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}
