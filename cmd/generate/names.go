package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// typeNames renames schemas whose names, as upstream or flatten gives them, say too little or collide in Go.
// renameTypes renames the schemas typeNames names, and fails where one no longer exists.
// operationNames names each operation, by upstream's operation ID, which holds the method and the path: codegen names
// a method after its operation ID.
var operationNames = map[string]string{
	"get-/crm/v3/objects/contacts_getPage":                "ListContacts",
	"post-/crm/v3/objects/contacts_create":                "CreateContact",
	"post-/crm/v3/objects/contacts/batch/archive_archive": "ArchiveContacts",
	"post-/crm/v3/objects/contacts/batch/create_create":   "CreateContacts",
	"post-/crm/v3/objects/contacts/batch/read_read":       "ReadContacts",
	"post-/crm/v3/objects/contacts/batch/update_update":   "UpdateContacts",
	"post-/crm/v3/objects/contacts/batch/upsert_upsert":   "UpsertContacts",
	"post-/crm/v3/objects/contacts/gdpr-delete_purge":     "PurgeContact",
	"post-/crm/v3/objects/contacts/merge_merge":           "MergeContacts",
	"post-/crm/v3/objects/contacts/search_doSearch":       "SearchContacts",
	"get-/crm/v3/objects/contacts/{contactId}_getById":    "GetContact",
	"delete-/crm/v3/objects/contacts/{contactId}_archive": "ArchiveContact",
	"patch-/crm/v3/objects/contacts/{contactId}_update":   "UpdateContact",
}

// nameOperations gives each operation its name from operationNames, and fails on an operation the table does not name
// or an entry no operation has.
func nameOperations(doc *node) error {
	unused := maps.Clone(operationNames)

	paths := doc.get("paths")
	if paths == nil {
		paths = &node{kind: '{'}
	}

	for _, path := range paths.members {
		for _, op := range path.val.members {
			id, ok := op.val.get("operationId").str()
			if !ok {
				continue
			}

			name, ok := operationNames[id]
			if !ok {
				return fmt.Errorf("paths[%q].%s: operation %q has no name: add it to operationNames", path.key, op.key, id)
			}

			delete(unused, id)
			op.val.set("operationId", quoted(name))
		}
	}

	if len(unused) > 0 {
		return fmt.Errorf("operationNames names operations upstream no longer has: %s",
			strings.Join(slices.Sorted(maps.Keys(unused)), ", "))
	}

	return nil
}
