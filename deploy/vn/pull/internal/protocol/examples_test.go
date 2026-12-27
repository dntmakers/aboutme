package protocol_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type decodeFunc func([]byte) (any, error)

func as[T any](raw []byte) (any, error) {
	value, err := protocol.Decode[T](raw)
	return value, err
}

func decoders() map[string]decodeFunc {
	return map[string]decodeFunc{
		"Release": as[protocol.Release], "Image": as[protocol.Image], "Images": as[protocol.Images],
		"ObserverState": as[protocol.ObserverState], "Observer": as[protocol.Observer],
		"Coordinator": as[protocol.Coordinator], "Compatibility": as[protocol.Compatibility],
		"Publication": as[protocol.Publication], "Authorization": as[protocol.Authorization],
		"Request": as[protocol.Request], "Installed": as[protocol.Installed],
		"Expectation": as[protocol.Expectation], "Binding": as[protocol.Binding],
		"Completion": as[protocol.Completion], "ConfigChange": as[protocol.ConfigChange],
		"DeliveryState": as[protocol.DeliveryState], "Executor": as[protocol.Executor],
		"Recovery": as[protocol.Recovery], "RecoveryRecord": as[protocol.RecoveryRecord],
		"MigrationRun": as[protocol.MigrationRun], "Journal": as[protocol.Journal],
		"Attendance": as[protocol.Attendance], "Challenge": as[protocol.Challenge],
		"ChallengeReply": as[protocol.ChallengeReply], "Receipt": as[protocol.Receipt],
		"AdminCommand": as[protocol.AdminCommand], "Status": as[protocol.Status],
		"OperationView": as[protocol.OperationView], "AdminStatus": as[protocol.AdminStatus],
		"Reply": as[protocol.Reply], "ConfigResult": as[protocol.ConfigResult],
		"ProofResult": as[protocol.ProofResult], "EnrollmentResult": as[protocol.EnrollmentResult],
		"VersionResult": as[protocol.VersionResult], "Candidate": as[protocol.Candidate],
		"Managed": as[protocol.Managed], "ManagedFile": as[protocol.ManagedFile],
		"Bundle": as[protocol.Bundle], "BundleEntry": as[protocol.BundleEntry],
		"MigrationManifest": as[protocol.MigrationManifest], "MigrationEntry": as[protocol.MigrationEntry],
		"PolicyFiles": as[protocol.PolicyFiles], "Policy": as[protocol.Policy], "Floor": as[protocol.Floor],
		"ControlVersions": as[protocol.ControlVersions], "ControlVersion": as[protocol.ControlVersion],
		"Baseline": as[protocol.Baseline], "BaselineFile": as[protocol.BaselineFile],
		"BaselineSecret": as[protocol.BaselineSecret], "Permit": as[protocol.Permit],
		"PermitUnit": as[protocol.PermitUnit], "Quiescence": as[protocol.Quiescence],
		"QuiescenceUnit": as[protocol.QuiescenceUnit], "Versions": as[protocol.Versions],
	}
}

func typeName(example string) string {
	name, _, _ := strings.Cut(example, "/")
	return name
}

func indentedExamples(tb testing.TB) map[string]jsontext.Value {
	tb.Helper()
	raw, err := os.ReadFile("testdata/examples.json")
	if err != nil {
		tb.Fatal(err)
	}
	var examples map[string]jsontext.Value
	if err := json.Unmarshal(raw, &examples); err != nil {
		tb.Fatal(err)
	}
	return examples
}

func examples(tb testing.TB) map[string]jsontext.Value {
	tb.Helper()
	out := indentedExamples(tb)
	for name, value := range out {
		if err := value.Canonicalize(); err != nil {
			tb.Fatal(err)
		}
		out[name] = value
	}
	return out
}

func example[T any](tb testing.TB, name string) T {
	tb.Helper()
	value, err := protocol.Decode[T](examples(tb)[name])
	if err != nil {
		tb.Fatalf("%s: %v", name, err)
	}
	return value
}

func TestDecode_RoundTripsEveryType(t *testing.T) {
	covered := map[string]bool{}
	table := decoders()
	for name, raw := range examples(t) {
		covered[typeName(name)] = true
		t.Run(name, func(t *testing.T) {
			decode, ok := table[typeName(name)]
			if !ok {
				t.Fatal("no decoder")
			}
			value, err := decode(raw)
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := protocol.Encode(value)
			if err != nil {
				t.Fatal(err)
			}
			if string(encoded) != string(raw) {
				t.Errorf("Encode = %s\nwant     %s", encoded, raw)
			}
			again, err := decode(encoded)
			if err != nil || !reflect.DeepEqual(again, value) {
				t.Errorf("second decode = %+v, %v", again, err)
			}
		})
	}
	for name := range table {
		if !covered[name] {
			t.Errorf("no example of %s", name)
		}
	}
}

func TestExamples_CoverEveryVerb(t *testing.T) {
	all := examples(t)
	for _, verb := range protocol.Verbs() {
		if _, ok := all["AdminCommand/"+string(verb)]; !ok {
			t.Errorf("no example of verb %s", verb)
		}
	}
}

func TestHashOf_MatchesIndependentValues(t *testing.T) {
	request := example[protocol.Request](t, "Request")
	expectation := example[protocol.Expectation](t, "Expectation")
	record := example[protocol.RecoveryRecord](t, "RecoveryRecord")
	for _, tc := range []struct {
		name  string
		value any
		want  protocol.Hash
	}{
		{"request", request, example[protocol.Binding](t, "Binding").RequestHash},
		{"expectation", expectation, request.ExpectedState},
		{"record", record, example[protocol.Recovery](t, "Recovery").EvidenceHash},
	} {
		got, err := protocol.HashOf(tc.value)
		if err != nil || got != tc.want {
			t.Errorf("HashOf(%s) = %s, %v, want %s", tc.name, got, err, tc.want)
		}
	}
	if _, err := protocol.HashOf(protocol.Binding{}); err == nil {
		t.Error("HashOf accepted an invalid value")
	}
}

type object map[string]jsontext.Value

func parseObject(tb testing.TB, raw jsontext.Value) object {
	tb.Helper()
	var out object
	if err := json.Unmarshal(raw, &out); err != nil {
		tb.Fatal(err)
	}
	return out
}

func (o object) names() []string { return slices.Sorted(maps.Keys(o)) }

func (o object) with(name, value string) object {
	out := maps.Clone(o)
	out[name] = jsontext.Value(value)
	return out
}

func (o object) without(name string) object {
	out := maps.Clone(o)
	delete(out, name)
	return out
}

func (o object) render(names ...string) []byte {
	if names == nil {
		names = o.names()
	}
	parts := make([]string, 0, len(names))
	for _, name := range names {
		parts = append(parts, `"`+name+`":`+string(o[name]))
	}
	return []byte("{" + strings.Join(parts, ",") + "}")
}
