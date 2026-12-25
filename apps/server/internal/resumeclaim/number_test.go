package resumeclaim

import (
	"cmp"
	"slices"
	"strings"
	"testing"
)

func TestNumbersIn(t *testing.T) {
	t.Parallel()
	cases := map[string][]string{
		"10,000 users":                 {"10000"},
		"10.000 người dùng":            {"10000"},
		"10k users":                    {"10000"},
		"10 nghìn":                     {"10000"},
		"10 ngàn":                      {"10000"},
		"10 thousand":                  {"10000"},
		"1.5m requests":                {"1500000"},
		"1,5 triệu":                    {"1500000"},
		"2 tr":                         {"2000000"},
		"3 million":                    {"3000000"},
		"2 tỷ":                         {"2000000000"},
		"2 tỉ":                         {"2000000000"},
		"4bn and 5b":                   {"4000000000", "5000000000"},
		"1 billion":                    {"1000000000"},
		"5 m":                          {"5"},
		"40%":                          {"40%"},
		"40 %":                         {"40%"},
		"40 percent":                   {"40%"},
		"40 phần trăm":                 {"40%"},
		"40 percentage points":         {"40"},
		"0,123 and 0.5":                {"0.123", "0.5"},
		"1.234.567,8":                  {"1234567.8"},
		"1,234.5":                      {"1234.5"},
		"12.50":                        {"12.5"},
		"1.234":                        {"1234"},
		"007":                          {"7"},
		"300ms, 3x, 10GB":              {"300", "3", "10"},
		"K8s, S3, HTML5, v2":           {"k8s", "s3", "html5", "v2"},
		"USD1M and USD2M":              {"usd1m", "usd2m"},
		"VND5 triệu, VND5 tỷ":          {"vnd5triệu", "vnd5tỷ"},
		"USD1,000, x5%":                {"usd1,000", "x5%"},
		"USD 2M, 5tr, 3k VND":          {"2000000", "5000000", "3000"},
		"1.000.000 đ":                  {"1000000"},
		"12,5%":                        {"12.5%"},
		"٥٠٪":                          {"50%"},
		"١٠٬٠٠٠ and ۱۲٫۵":              {"10000", "12.5"},
		"5\u034f0%":                    {"50%"},
		"4\u200b0\u2060% and 1\u00ad0": {"40%", "10"},
		"Q\u200b3":                     {"q3"},
		"１０，０００ users":                 {"10000"},
		"2019 – 2021":                  {"2019", "2021"},
		"ten users":                    nil,
		"Cắt độ trễ 40% cho 2tr người": {"40%", "2000000"},
		"абв5 and 5абв":                {"абв5", "5"},
		"1..2,,3":                      {"1", "2", "3"},
		"9999999999999999999999 tỷ":    {"9999999999999999999999000000000"},
	}
	for line, want := range cases {
		var got []string
		for _, held := range numbersIn(collapse(line)) {
			got = append(got, cmp.Or(held.token, held.value))
		}
		if !slices.Equal(got, want) {
			t.Errorf("numbersIn(%q) = %v, want %v", line, got, want)
		}
	}
	if got := numbersIn("cut 40% and 10k"); got[0].written != "40%" || got[1].written != "10k" {
		t.Errorf("written = %+v", got)
	}
}

func TestNumbersInLongHostileRuns(t *testing.T) {
	t.Parallel()
	for _, line := range []string{strings.Repeat("9", 100_000), strings.Repeat("1,", 50_000) + "1", strings.Repeat("1a", 100_000), "1 %%%%", "\xff1\xff%"} {
		numbersIn(line)
	}
}
