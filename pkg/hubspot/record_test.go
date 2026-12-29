// This file is written by hand, not by the generator.

package hubspot

import (
	"context"
	"regexp"
	"slices"
	"testing"
	"time"

	"github.com/MarkRosemaker/cassette"
	"github.com/go-api-libs/api/apitest"
)

// sandbox is the domain of every contact TestRecord makes, works on and deletes: example.com, which no real contact has.
// It lists no contact but its own, as a search filtered to its addresses.
const sandbox = "@go-api-libs-record.example.com"

func TestRecord(t *testing.T) {
	// skips unless run by itself, as make record runs it; then wants the key
	recordings, cli := apitest.Recording(t, "HUBSPOT_ACCESS_TOKEN")

	// masks the file the run records into, before it takes api/interactions.json's place
	t.Cleanup(func() { maskPortal(t, recordings) })

	c, err := NewClient(WithRecording, WithDebugFile(recordings), WithHTTPClient(cli))
	if err != nil {
		t.Fatal(err)
	}

	ctx := t.Context()

	// archives what the run made, also where it fails; t.Context is done by then
	var made []string
	t.Cleanup(func() {
		var inputs SimplePublicObjectIds
		for _, id := range made {
			inputs = append(inputs, PublicObjectId{ID: id})
		}

		if len(inputs) > 0 {
			if err := c.ArchiveContacts(context.Background(), BatchInputSimplePublicObjectId{Inputs: inputs}); err != nil { //nolint:usetesting
				t.Errorf("cleanup: ArchiveContacts: %v", err)
			}
		}
	})

	contact, err := c.CreateContact(ctx, SimplePublicObjectInputForCreate{
		Properties: map[string]string{"email": "ada" + sandbox, "firstname": "Ada", "lastname": "Lovelace"},
	})
	if err != nil {
		t.Fatalf("CreateContact: %v", err)
	}

	made = append(made, contact.ID)

	if _, err := c.GetContact(ctx, contact.ID, &GetContactParams{
		Properties: []string{"email", "firstname", "lastname"}, PropertiesWithHistory: []string{"firstname"},
	}); err != nil {
		t.Errorf("GetContact: %v", err)
	}

	if _, err := c.GetContact(ctx, "ada"+sandbox, &GetContactParams{IDProperty: "email"}); err != nil {
		t.Errorf("GetContact by email: %v", err)
	}

	// an unknown contact, so that the 404 the API answers, a page of HTML, is recorded
	if _, err := c.GetContact(ctx, "1", nil); err == nil {
		t.Error("GetContact of an unknown contact: no error")
	}

	if _, err := c.UpdateContact(ctx, contact.ID, nil, SimplePublicObjectInput{
		Properties: map[string]string{"jobtitle": "Analyst"},
	}); err != nil {
		t.Errorf("UpdateContact: %v", err)
	}

	batch, err := c.CreateContacts(ctx, BatchInputSimplePublicObjectBatchInputForCreate{Inputs: SimplePublicObjectBatchInputForCreates{
		{Properties: map[string]string{"email": "charles" + sandbox, "firstname": "Charles"}},
		{Properties: map[string]string{"email": "mary" + sandbox, "firstname": "Mary"}},
	}})
	if err != nil {
		t.Fatalf("CreateContacts: %v", err)
	}

	var ids SimplePublicObjectIds
	for _, r := range batch.Results {
		made = append(made, r.ID)
		ids = append(ids, PublicObjectId{ID: r.ID})
	}

	if len(ids) != 2 {
		t.Fatalf("CreateContacts: got %d contacts, want 2", len(ids))
	}

	if _, err := c.ReadContacts(ctx, nil, BatchReadInputSimplePublicObjectId{
		Inputs: ids, Properties: []string{"email", "firstname"}, PropertiesWithHistory: []string{},
	}); err != nil {
		t.Errorf("ReadContacts: %v", err)
	}

	if _, err := c.UpdateContacts(ctx, BatchInputSimplePublicObjectBatchInput{Inputs: SimplePublicObjectBatchInputs{
		{ID: ids[0].ID, Properties: map[string]string{"lastname": "Babbage"}},
		{ID: ids[1].ID, Properties: map[string]string{"lastname": "Somerville"}},
	}}); err != nil {
		t.Errorf("UpdateContacts: %v", err)
	}

	// one contact there already, one made by it
	upserted, err := c.UpsertContacts(ctx, BatchInputSimplePublicObjectBatchInput{Inputs: SimplePublicObjectBatchInputs{
		{ID: "mary" + sandbox, IDProperty: "email", Properties: map[string]string{"jobtitle": "Astronomer"}},
		{ID: "grace" + sandbox, IDProperty: "email", Properties: map[string]string{"firstname": "Grace"}},
	}})
	if err != nil {
		t.Errorf("UpsertContacts: %v", err)
	} else {
		for _, r := range upserted.Results {
			made = append(made, r.ID)
		}
	}

	searchSandbox(t, c)

	if _, err := c.MergeContacts(ctx, PublicMergeInput{PrimaryObjectID: ids[0].ID, ObjectIDToMerge: ids[1].ID}); err != nil {
		t.Errorf("MergeContacts: %v", err)
	}

	if err := c.ArchiveContact(ctx, ids[0].ID); err != nil {
		t.Errorf("ArchiveContact: %v", err)
	}

	if _, err := c.GetContact(ctx, ids[0].ID, &GetContactParams{Archived: true}); err != nil {
		t.Errorf("GetContact of an archived contact: %v", err)
	}

	if err := c.ArchiveContacts(ctx, BatchInputSimplePublicObjectId{Inputs: SimplePublicObjectIds{{ID: contact.ID}}}); err != nil {
		t.Errorf("ArchiveContacts: %v", err)
	}

	// deletes the contact for good, as a person asks under the GDPR
	if err := c.PurgeContact(ctx, PublicGdprDeleteInput{ObjectID: "grace" + sandbox, IDProperty: "email"}); err != nil {
		t.Errorf("PurgeContact: %v", err)
	}
}

// searchSandbox searches the sandbox's contacts until the search finds them: it finds a contact only some seconds
// after it was made.
func searchSandbox(t *testing.T, c *Client) {
	t.Helper()

	req := PublicObjectSearchRequest{
		FilterGroups: FilterGroups{{Filters: Filters{{PropertyName: "email", Operator: FilterOperatorContainsToken, Value: "*" + sandbox}}}},
		Properties:   []string{"email", "firstname", "lastname"},
		Sorts:        []string{"email"},
		Limit:        10,
	}

	for deadline := time.Now().Add(time.Minute); ; {
		res, err := c.SearchContacts(t.Context(), req)
		if err != nil {
			t.Errorf("SearchContacts: %v", err)
			return
		}

		if res.Total >= 4 || time.Now().After(deadline) {
			return
		}

		time.Sleep(5 * time.Second)
	}
}

// portalLink finds the account's ID, its portal ID, in the link to a record in HubSpot's app each answer gives.
var portalLink = regexp.MustCompile(`app\.hubspot\.com/contacts/([0-9]+)/`)

// maskPortal masks the account's portal ID wherever the recordings in path hold it, and what names the key that made
// the contacts.
func maskPortal(t *testing.T, path string) {
	t.Helper()

	ias, err := cassette.InteractionsReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var ids []string

	for _, ia := range ias {
		for _, m := range portalLink.FindAllSubmatch(ia.Response.Body, -1) {
			if id := string(m[1]); !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}

	opts := []cassette.MaskOption{
		cassette.MaskValues(ids...),
		// the ID and the name of the service key or private app that made the contact
		cassette.MaskKeys("hs_object_source_id", "hs_object_source_detail_1"),
	}

	for _, ia := range ias {
		ia.Mask(opts...)
	}

	if err := ias.WriteFile(path); err != nil {
		t.Fatal(err)
	}
}
