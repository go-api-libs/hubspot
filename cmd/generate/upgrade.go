package main

import (
	"errors"
	"strings"
)

func upgrade(doc *node) error {
	doc.set("openapi", quoted("3.1.0"))

	if err := bearerOnly(doc); err != nil {
		return err
	}

	if err := nameOperations(doc); err != nil {
		return err
	}

	return doc.walk(func(obj *node) error {
		anyMediaType(obj)
		nullExample(obj)
		mismatchedExample(obj)
		scalarExplode(obj)

		return nil
	})
}

func nullExample(obj *node) {
	if ex := obj.get("example"); ex != nil && string(ex.raw) == "null" {
		obj.del("example")
	}
}

func anyMediaType(obj *node) {
	content := obj.get("content")
	if content == nil {
		return
	}

	for i, m := range content.members {
		if m.key == "*/*" && content.get("application/json") == nil {
			content.members[i].key = "application/json"
		}
	}
}

var exampleKinds = map[string]string{
	"string": `"`, "object": "{", "array": "[", "boolean": "tf", "integer": "-0123456789", "number": "-0123456789",
}

func mismatchedExample(obj *node) {
	ex := obj.get("example")
	if ex == nil {
		return
	}

	t, _ := obj.get("type").str()

	kinds, ok := exampleKinds[t]
	if !ok {
		return
	}

	if !strings.ContainsRune(kinds, rune(ex.kind)) {
		obj.del("example")
	}
}

func scalarExplode(obj *node) {
	if obj.get("schema") == nil || obj.get("explode") == nil {
		return
	}

	if t, _ := obj.get("schema").get("type").str(); t != "array" && t != "object" {
		obj.del("explode")
	}
}

const oauthScheme = "oauth2"

const bearerScheme = "BearerAuth"

func bearerOnly(doc *node) error {
	schemes := doc.get("components").get("securitySchemes")
	if schemes.get(oauthScheme) == nil {
		return errors.New("components.securitySchemes: no " + oauthScheme + ": update oauthScheme")
	}

	schemes.members = []member{{bearerScheme, &node{kind: '{', members: []member{
		{"type", quoted("http")},
		{"scheme", quoted("bearer")},
		{"name", quoted("HUBSPOT_ACCESS_TOKEN")},
	}}}}

	doc.set("security", &node{kind: '[', items: []*node{{
		kind: '{', members: []member{{bearerScheme, &node{kind: '['}}},
	}}})

	paths := doc.get("paths")
	if paths == nil {
		return nil
	}

	for _, path := range paths.members {
		for _, op := range path.val.members {
			if op.val.kind == '{' {
				op.val.del("security")
			}
		}
	}

	return nil
}
