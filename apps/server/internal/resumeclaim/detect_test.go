package resumeclaim

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/proposal"
)

const (
	jobID     = "018f5b6a-9a3e-7c21-8b1e-0000000000a1"
	otherID   = "018f5b6a-9a3e-7c21-8b1e-0000000000a2"
	addedID   = "018f5b6a-9a3e-7c21-8b1e-0000000000c1"
	skillID   = "018f5b6a-9a3e-7c21-8b1e-0000000000d1"
	knownLine = "Built the payment API in Go for 10,000 users."
)

func knownDocument(t *testing.T) schema.Resume {
	t.Helper()
	var doc schema.Resume
	raw := `{"schemaVersion":6,"personalDetails":{"fullName":"An Nguyen","headline":"Engineer"},"content":{
		"work":{"sectionType":"work","entries":[{"id":"` + jobID + `","jobTitle":"Backend Engineer","employer":"Acme",
			"description":"<ul><li>` + knownLine + `</li></ul>"},
			{"id":"` + otherID + `","jobTitle":"Analyst","employer":"Beta"}]},
		"skill":{"sectionType":"skill","entries":[]}},"customization":{}}`
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func part(t *testing.T, key string, value any) proposal.Part {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return proposal.Part{Key: key, Result: raw}
}

func detect(t *testing.T, parts ...proposal.Part) []Claim {
	t.Helper()
	texts, err := readResume(knownDocument(t))
	if err != nil {
		t.Fatal(err)
	}
	var out []Claim
	for _, held := range parts {
		out = append(out, texts.detect(held)...)
	}
	return out
}

func list(lines ...string) string {
	return "<ul><li>" + strings.Join(lines, "</li><li>") + "</li></ul>"
}

func TestDetectDescriptionLines(t *testing.T) {
	t.Parallel()
	key := "entry:work:" + jobID + ":description"
	cases := []struct {
		line    string
		reasons []string
		numbers []string
	}{
		{knownLine, nil, nil},
		{"Built a payment API in Go for 10.000 users", nil, nil},
		{"Built a payment API in Go for 10k users", nil, nil},
		{"Built a payment API in Go for 10.000 users, cutting latency by 40%", []string{ReasonNumber}, []string{"40%"}},
		{"Led a team that moved billing to Kubernetes", []string{ReasonAchievement}, []string{}},
		{"Mentored 3 interns across two offices", []string{ReasonAchievement, ReasonNumber}, []string{"3"}},
		{"Xây API thanh toán bằng Go cho 10.000 người dùng", []string{ReasonAchievement}, []string{}},
		{"2025 !!!", []string{ReasonNumber}, []string{"2025"}},
		{"Built the payment ΑΡΙ 支付 платеж нового уровня", []string{ReasonAchievement}, []string{}},
	}
	for _, c := range cases {
		got := detect(t, part(t, key, list(c.line)))
		if len(c.reasons) == 0 {
			if len(got) != 0 {
				t.Errorf("%q = %+v, want no claim", c.line, got)
			}
			continue
		}
		if len(got) != 1 || !slices.Equal(got[0].Reasons, c.reasons) || !slices.Equal(got[0].Numbers, c.numbers) ||
			got[0].Field != "description" || got[0].Part != key || len(got[0].Key) != 32 || got[0].Source != nil {
			t.Errorf("%q = %+v", c.line, got)
		}
	}
}

func TestDetectFactsAndEntries(t *testing.T) {
	t.Parallel()
	got := detect(t, part(t, "entry:work:"+jobID+":jobTitle", "Senior Backend Engineer"))
	if len(got) != 1 || got[0].Line != "Senior Backend Engineer" || !slices.Equal(got[0].Reasons, []string{ReasonFact}) {
		t.Fatalf("job title = %+v", got)
	}
	if got = detect(t,
		part(t, "entry:work:"+jobID+":jobTitle", "  backend  engineer "), part(t, "entry:work:"+jobID+":city", "Hue"),
		part(t, "entry:work:"+jobID+":employer", ""), part(t, "title", "Led 40 teams"), part(t, "sectionName:work", "Led 40 teams"),
		proposal.Part{Key: "entry:work:" + jobID, Base: json.RawMessage(`{}`)},
	); len(got) != 0 {
		t.Fatalf("claims without one = %+v", got)
	}
	got = detect(t, part(t, "entry:skill:"+skillID, map[string]any{"id": skillID, "name": "Terraform"}))
	if len(got) != 1 || got[0].Field != entryField || got[0].Line != "Terraform" {
		t.Fatalf("new skill = %+v", got)
	}
	got = detect(t, part(t, "entry:work:"+addedID, map[string]any{
		"id": addedID, "jobTitle": "Lead", "employer": "Gamma", "city": "Hue",
		"dates":       map[string]any{"start": map[string]any{"y": 2024, "m": 3}, "present": true},
		"description": list("Led the Gamma platform", "Built the payment API for 10,000 users"),
	}))
	if len(got) != 3 || got[0].Line != "Lead · Gamma · 2024-03 –" || got[1].Field != "description" || got[1].Line != "Led the Gamma platform" {
		t.Fatalf("new entry = %+v", got)
	}
	got = detect(t, part(t, "personal:headline", "Payment API in Go at Acme for 10,000 users"))
	if len(got) != 0 {
		t.Fatalf("headline of known words = %+v", got)
	}
}

func TestDetectCutsTheShownLineAndKeepsItsIdentity(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("tạo ", 80)
	got := detect(t, part(t, "entry:work:"+jobID+":description", list(long+"một", long+"hai")))
	if len(got) != 2 || len([]rune(got[0].Line)) != maxLineRunes || !strings.HasSuffix(got[0].Line, "…") || got[0].Key == got[1].Key {
		t.Fatalf("claims = %+v", got)
	}
}

func TestDetectAgainstItsOwnResultAndInAnyOrder(t *testing.T) {
	t.Parallel()
	doc := knownDocument(t)
	stored, err := readResume(doc)
	if err != nil {
		t.Fatal(err)
	}
	for id, entry := range stored.entries {
		for field, value := range entry {
			if got := stored.detect(part(t, "entry:work:"+id+":"+field, value)); len(got) != 0 {
				t.Errorf("%s against itself = %+v", field, got)
			}
		}
	}
	lines := []string{knownLine, "Ran the billing team", "Cut cost 12%"}
	line := "Ran billing and cut cost 12% for 10k"
	forward := lineClaims("p", "description", []string{line}, newKnown(lines))
	slices.Reverse(lines)
	if backward := lineClaims("p", "description", []string{line}, newKnown(lines)); !reflect.DeepEqual(forward, backward) {
		t.Fatalf("order changes the claims: %+v and %+v", forward, backward)
	}
}

func TestKnownTextStopsAtItsLineLimit(t *testing.T) {
	t.Parallel()
	lines := make([]string, maxKnownLines+1)
	for i := range lines {
		lines[i] = "filler"
	}
	lines[maxKnownLines] = "payment 77"
	texts := newKnown(lines)
	if texts.holdsHalf([]string{"payment"}) || len(texts.newNumbers("77")) != 1 {
		t.Fatal("a line past the limit counts as known")
	}
}

func TestDetectProject(t *testing.T) {
	t.Parallel()
	stored := project.Document{
		DefaultLanguage: "en", Technologies: []string{"Go"},
		Text: map[string]project.Text{
			"en": {Name: "Atlas", Role: "Owner", Summary: "A payment API for 10,000 users."},
			"vi": {Name: "Atlas", Description: list("Xử lý 5 triệu giao dịch")},
		},
	}
	if got := detectProject(stored, stored); len(got) != 0 {
		t.Fatalf("own text = %+v", got)
	}
	next := stored
	next.Technologies = []string{"Go", "Rust", "Kafka"}
	next.Text = map[string]project.Text{
		"en": {Name: "Atlas Pay", Role: "Owner", Summary: "A payment API for 10k users.", Outcome: "Handles 5m transactions", Description: list("Saved 30%")},
		"vi": stored.Text["vi"],
	}
	got := detectProject(stored, next)
	fields := map[string]Claim{}
	for _, claim := range got {
		fields[claim.Field] = claim
	}
	if len(got) != 4 || fields["text.en.name"].Line != "Atlas Pay" || fields["technologies"].Line != "Rust · Kafka" ||
		!slices.Equal(fields["text.en.description"].Numbers, []string{"30%"}) || fields["text.en.outcome"].Field == "" {
		t.Fatalf("claims = %+v", got)
	}
}

func TestDetectNumbersThatHide(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		known, line string
		numbers     []string
	}{
		{"Grew revenue by 5%", "Grew revenue by \u034f50%", []string{"50%"}},
		{"Grew revenue by 5%", "Grew revenue by \u200b50%", []string{"50%"}},
		{"Grew revenue by 5%", "Grew revenue by ٥٠٪", []string{"50%"}},
		{"Cut costs by USD1M", "Cut costs by USD2M", []string{"USD2M"}},
		{"Cut costs by USD1M", "Cut costs by USD1M", nil},
		{"Saved VND5 triệu", "Saved VND5 tỷ", []string{"VND5 tỷ"}},
		{"Saved 5 triệu đồng", "Saved 5tr đồng", nil},
		{"Saved 5 triệu đồng", "Saved 9 triệu đồng", []string{"9 triệu"}},
		{"Paid 1.000.000 đ each month", "Paid 2.000.000 đ each month", []string{"2.000.000"}},
		{"Grew sales 12,5% a year", "Grew sales 12,5% a year", nil},
		{"Grew sales 12,5% a year", "Grew sales 21,5% a year", []string{"21,5%"}},
		{"Ran K8s, S3, HTML5 and v2", "Ran K8s, S3, HTML5 and v2", nil},
		{"Ran the cluster and the site", "Ran the K8s cluster and the S3 site", []string{"K8s", "S3"}},
		{"Led 8 people on the site", "Led 8 people on the K8s site", []string{"K8s"}},
		{"Ran the K8s platform for us", "Ran the 8 platform for us", []string{"8"}},
	} {
		got := lineClaims("p", "description", []string{c.line}, newKnown([]string{c.known}))
		var numbers []string
		for _, claim := range got {
			numbers = append(numbers, claim.Numbers...)
		}
		if !slices.Equal(numbers, c.numbers) {
			t.Errorf("%q against %q = %v, want %v", c.line, c.known, numbers, c.numbers)
		}
	}
}

func TestKnownTextWalkIsBounded(t *testing.T) {
	t.Parallel()
	words := make([]string, 50)
	for i := range words {
		words[i] = "w" + string(rune('a'+i/26)) + string(rune('a'+i%26))
	}
	line := strings.Join(words, " ")
	lines := make([]string, maxKnownLines)
	for i := range lines {
		lines[i] = line
	}
	full, short := newKnown(lines), newKnown(lines[:maxPostingsPerWord])
	if !short.holdsHalf(wordsOf(line)) || full.holdsHalf(wordsOf(line)) {
		t.Fatal("a line past the walk limit counts as known, or one at it as unknown")
	}
	proposed := make([]string, (1<<20)/len(line))
	for i := range proposed {
		proposed[i] = line
	}
	start := time.Now()
	if got := lineClaims("p", "description", proposed, full); len(got) != len(proposed) {
		t.Fatalf("claims = %d, want %d", len(got), len(proposed))
	}
	if held := time.Since(start); held > 20*time.Second {
		t.Fatalf("one mebibyte of repeated words took %s", held)
	}
}
