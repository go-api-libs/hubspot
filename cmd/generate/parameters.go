package main

import (
	"fmt"
	"maps"
	"slices"

	"github.com/MarkRosemaker/openapi"
)

// pathParameterDescriptions says what a path parameter upstream leaves undescribed is, by its name: a path
// parameter of a name means the same on every path, the ID of what the path names. The generated specification must
// pass ValidateStrict, which wants every parameter described. Each is worded as upstream words the parameter of that
// name elsewhere, or as the path says, as a sandbox's ports.
var pathParameterDescriptions = map[string]string{
	"contactId": "The ID of the contact, or the value of its property idProperty names.",
}

// operationParameterDescriptions says what another parameter upstream leaves undescribed is, by method, path and
// name, where its name says too little: what a resourceId or a state is depends on the operation.
var operationParameterDescriptions = map[string]string{}

// describeParameters gives each parameter upstream leaves undescribed its description from
// operationParameterDescriptions or, for a path parameter, pathParameterDescriptions, and fails where one has none
// there, or where an entry describes no parameter at all.
func describeParameters(doc *openapi.Document) error {
	used := map[string]bool{}

	describe := func(method, path string, params openapi.ParameterList) error {
		for _, ref := range params {
			p := ref.Value
			if ref.Ref != nil || p.Description != "" {
				continue
			}

			key := method + " " + path + " " + p.Name
			if d, ok := operationParameterDescriptions[key]; ok {
				p.Description, used[key] = d, true
				continue
			}

			if d, ok := pathParameterDescriptions[p.Name]; ok && p.In == openapi.ParameterLocationPath {
				p.Description, used[p.Name] = d, true
				continue
			}

			return fmt.Errorf("%s: parameter %q has no description: add it to pathParameterDescriptions, "+
				"or operationParameterDescriptions as %q", path, p.Name, key)
		}

		return nil
	}

	for path, pi := range doc.Paths.ByIndex() {
		for method, op := range pi.Operations {
			// a parameter of the path applies to each of its operations
			if err := describe(method, string(path), pi.Parameters); err != nil {
				return err
			}

			if err := describe(method, string(path), op.Parameters); err != nil {
				return err
			}
		}
	}

	for _, table := range []map[string]string{pathParameterDescriptions, operationParameterDescriptions} {
		for _, key := range slices.Sorted(maps.Keys(table)) {
			if !used[key] {
				return fmt.Errorf("%q describes no parameter upstream leaves undescribed: remove it", key)
			}
		}
	}

	return nil
}
