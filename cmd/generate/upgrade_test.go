package main

import (
	"strings"
	"testing"
)

// upgraded is the specification upgrade makes of in, written compactly.
func upgraded(t *testing.T, in string) string {
	t.Helper()

	doc, err := parse([]byte(in))
	if err != nil {
		t.Fatal(err)
	}

	if err := upgrade(doc); err != nil {
		t.Fatal(err)
	}

	b, err := doc.marshal()
	if err != nil {
		t.Fatal(err)
	}

	return strings.TrimSuffix(string(b), "\n")
}

const (
	schemes = `"components":{"securitySchemes":{"developer_hapikey":{"type":"apiKey","in":"query","name":"hapikey"},` +
		`"oauth2":{"type":"oauth2"}}}`
	upgradedHead = `{"openapi":"3.1.0",` +
		`"components":{"securitySchemes":{"BearerAuth":{"type":"http","scheme":"bearer","name":"HUBSPOT_ACCESS_TOKEN"}}},` +
		`"security":[{"BearerAuth":[]}]`
)

func TestUpgrade(t *testing.T) {
	withOperationNames(t, nil)

	for _, tc := range []struct{ name, in, want string }{
		{
			"bearer only",
			`{"openapi":"3.0.1",` + schemes + `,"paths":{"/a":{"parameters":[],"get":{"security":[]}}}}`,
			strings.Replace(upgradedHead, `,"security"`, `,"paths":{"/a":{"parameters":[],"get":{}}},"security"`, 1) + `}`,
		},
		{
			"any media type",
			`"a":{"content":{"*/*":{"schema":{}}}},"b":{"content":{"*/*":{},"application/json":{}}}`,
			`"a":{"content":{"application/json":{"schema":{}}}},"b":{"content":{"*/*":{},"application/json":{}}}`,
		},
		{"null example", `"a":{"type":"string","example":null},"b":{"example":"x"}`, `"a":{"type":"string"},"b":{"example":"x"}`},
		{
			"mismatched example",
			`"a":{"type":"object","example":"{k=[v]}"},"b":{"type":"integer","example":"1"},"c":{"type":"boolean","example":true},` +
				`"d":{"type":"array","example":[1]},"e":{"type":"number","example":1.5},"f":{"example":1}`,
			`"a":{"type":"object"},"b":{"type":"integer"},"c":{"type":"boolean","example":true},` +
				`"d":{"type":"array","example":[1]},"e":{"type":"number","example":1.5},"f":{"example":1}`,
		},
		{
			"scalar explode",
			`"a":{"in":"query","explode":true,"schema":{"type":"string"}},"b":{"explode":true,"schema":{"type":"array"}},` +
				`"c":{"explode":true,"schema":{"type":"object"}},"d":{"explode":true}`,
			`"a":{"in":"query","schema":{"type":"string"}},"b":{"explode":true,"schema":{"type":"array"}},` +
				`"c":{"explode":true,"schema":{"type":"object"}},"d":{"explode":true}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, want := tc.in, tc.want
			if !strings.HasPrefix(in, `{`) {
				in = `{"openapi":"3.0.1",` + schemes + `,"security":[],` + in + `}`
				want = upgradedHead + `,` + want + `}`
			}

			if got := upgraded(t, in); got != want {
				t.Errorf("got  %s\nwant %s", got, want)
			}
		})
	}
}

func TestUpgrade_NoOAuthScheme(t *testing.T) {
	doc, err := parse([]byte(`{"components":{"securitySchemes":{"developer_hapikey":{"type":"apiKey"}}}}`))
	if err != nil {
		t.Fatal(err)
	}

	if err := upgrade(doc); err == nil || !strings.Contains(err.Error(), oauthScheme) {
		t.Fatalf("got %v, want an error naming %s", err, oauthScheme)
	}
}

// withOperationNames sets operationNames for the length of the test.
func withOperationNames(t *testing.T, names map[string]string) {
	t.Helper()

	old := operationNames
	operationNames = names

	t.Cleanup(func() { operationNames = old })
}

func TestUpgrade_NameOperations(t *testing.T) {
	withOperationNames(t, map[string]string{"get-/a_getPage": "ListAs"})

	got := upgraded(t, `{`+schemes+`,"paths":{"/a":{"parameters":[],"get":{"operationId":"get-/a_getPage"}}}}`)
	if want := `"paths":{"/a":{"parameters":[],"get":{"operationId":"ListAs"}}}`; !strings.Contains(got, want) {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestUpgrade_NameOperations_Fails(t *testing.T) {
	for name, tc := range map[string]struct{ names, paths, want string }{
		"no name":     {"", `{"/a":{"get":{"operationId":"get-/a"}}}`, "add it to operationNames"},
		"stale entry": {"get-/b", `{"/a":{}}`, "no longer has: get-/b"},
	} {
		t.Run(name, func(t *testing.T) {
			names := map[string]string{}
			if tc.names != "" {
				names[tc.names] = "X"
			}

			withOperationNames(t, names)

			doc, err := parse([]byte(`{` + schemes + `,"paths":` + tc.paths + `}`))
			if err != nil {
				t.Fatal(err)
			}

			if err := upgrade(doc); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want an error with %q", err, tc.want)
			}
		})
	}
}
