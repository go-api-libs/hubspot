package main

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"net/http"
	"os"
)

// originalURL is HubSpot's specification of the CRM contacts API, v3, from the collection its Postman workspace is
// built from.
const originalURL = "https://raw.githubusercontent.com/HubSpot/HubSpot-public-api-spec-collection/main/" +
	"PublicApiSpecs/CRM/Contacts/Rollouts/424/v3/contacts.json"

// offline is set in a Claude Code session or in CI: make verify must not fail a change for what changed upstream, so
// the copy in api/ is used as it is.
var offline = os.Getenv("CLAUDECODE") != "" || os.Getenv("CI") != ""

// fetchUpstream replaces the copy of HubSpot's specification in api/ with its newest version, indented, so that a diff
// of it shows what changed upstream.
func fetchUpstream(ctx context.Context) error {
	if offline {
		return nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, originalURL, nil)
	if err != nil {
		return err
	}

	rsp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer rsp.Body.Close()

	if rsp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", originalURL, rsp.Status)
	}

	b, err := io.ReadAll(rsp.Body)
	if err != nil {
		return err
	}

	v := jsontext.Value(b)
	if err := v.Indent(jsontext.WithIndent("  ")); err != nil {
		return fmt.Errorf("%s: %w", originalURL, err)
	}

	return os.WriteFile(originalPath, append(v, '\n'), 0o644)
}
