package protocol_test

import (
	"encoding/json/jsontext"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func TestEncode_FollowsRFC8785(t *testing.T) {
	for _, tc := range []struct{ name, in, want string }{
		{
			"section 3.2.2",
			`{"numbers":[333333333.33333329,1E30,4.50,2e-3,0.000000000000000000000000001],` +
				`"string":"\u20ac$\u000F\u000aA'\u0042\u0022\u005c\\\"\/","literals":[null,true,false]}`,
			`{"literals":[null,true,false],"numbers":[333333333.3333333,1e+30,4.5,0.002,1e-27],` +
				`"string":"€$\u000f\nA'B\"\\\\\"/"}`,
		},
		{
			"section 3.2.3",
			`{"\u20ac":"Euro Sign","\r":"Carriage Return","\ufb33":"Hebrew Letter Dalet With Dagesh",` +
				`"1":"One","\ud83d\ude00":"Emoji: Grinning Face","\u0080":"Control",` +
				`"\u00f6":"Latin Small Letter O With Diaeresis"}`,
			"{\"\\r\":\"Carriage Return\",\"1\":\"One\",\"\u0080\":\"Control\"," +
				"\"\u00f6\":\"Latin Small Letter O With Diaeresis\",\"\u20ac\":\"Euro Sign\"," +
				"\"\U0001f600\":\"Emoji: Grinning Face\",\"\ufb33\":\"Hebrew Letter Dalet With Dagesh\"}",
		},
		{
			"appendix B",
			`{"n":[0,-0,5e-324,-5e-324,1.7976931348623157e308,9007199254740992,-9007199254740992,` +
				`295147905179352830000,9.999999999999997e22,1e23,1.0000000000000001e23,` +
				`999999999999999700000,999999999999999900000,1e21,9.999999999999997e-7,0.000001,` +
				`333333333.3333332,333333333.33333325,333333333.3333333,333333333.3333334,333333333.33333343,` +
				`-0.0000033333333333333333,1424953923781206.2]}`,
			`{"n":[0,0,5e-324,-5e-324,1.7976931348623157e+308,9007199254740992,-9007199254740992,` +
				`295147905179352830000,9.999999999999997e+22,1e+23,1.0000000000000001e+23,` +
				`999999999999999700000,999999999999999900000,1e+21,9.999999999999997e-7,0.000001,` +
				`333333333.3333332,333333333.33333325,333333333.3333333,333333333.3333334,333333333.33333343,` +
				`-0.0000033333333333333333,1424953923781206.2]}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := protocol.Encode(protocol.Reply{Schema: 1, OK: true, Result: jsontext.Value(tc.in)})
			if err != nil {
				t.Fatal(err)
			}
			if want := `{"ok":true,"result":` + tc.want + `,"schema":1}`; string(got) != want {
				t.Errorf("got  %s\nwant %s", got, want)
			}
			if _, err := protocol.Decode[protocol.Reply](got); err != nil {
				t.Errorf("canonical bytes refused: %v", err)
			}
		})
	}
}
