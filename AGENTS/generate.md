# When upstream outgrows cmd/generate

`cmd/generate` builds the library from HubSpot's specification of the CRM
contacts API, v3, `api/contacts-v3_original.json`, from
[HubSpot-public-api-spec-collection](https://github.com/HubSpot/HubSpot-public-api-spec-collection)
(`PublicApiSpecs/CRM/Contacts/Rollouts/424/v3`). `go generate` fetches it
afresh outside a Claude Code session or CI.

Upstream writes OpenAPI 3.0 for its Postman collection; the openapi library
reads 3.1. `upgrade.go` turns the one into the other by rules, before the
library reads it:

- `bearerOnly` replaces upstream's schemes with one bearer scheme, which
  reads a service key or a private app's access token from
  `HUBSPOT_ACCESS_TOKEN`, and drops each operation's `"security": []`, which
  says the operation needs no key. It fails if upstream no longer declares
  `oauth2`, whose bearer token the keys stand in for.
- `nameOperations` names each operation from `operationNames` in `names.go`:
  upstream's operation IDs hold the method and the path, as
  `get-/crm/v3/objects/contacts_getPage`, and codegen names a method after
  its operation ID.
- `anyMediaType` names JSON where upstream gives any media type, `*/*`, as for
  each error, so that the client decodes the `Error` HubSpot sends.
- `nullExample` and `mismatchedExample` drop an example of null, and one of
  another type than its schema's, as an object written in a string.
- `scalarExplode` drops `explode` from a parameter or header that is neither
  an array nor an object, on which it has no effect.

After the openapi-enrich, openapi-flatten and openapi-compress passes, run as
libraries with the recordings in `api/interactions.json`, openapi-codegen
writes `pkg/hubspot`. `TestRun` runs all of it offline and finds the result as
committed.

Two tables hold what no rule can know. When upstream changes in a way one no
longer fits, `go generate` fails and names it; an entry nothing needs fails
the run too:

- `operationNames` in `names.go`: each operation's Go name.
- `pathParameterDescriptions` and `operationParameterDescriptions` in
  `parameters.go`: what an undescribed parameter is. The generated
  specification must pass `ValidateStrict`, which wants every parameter
  described.

`pkg/hubspot/errors.go` is hand-written: it gives the error body the API
sends an `Error` method.

## More of HubSpot

The collection holds a specification for each API HubSpot has, companies,
deals and tickets among them, each in the same form as the contacts one. One
of them can be added as the contacts one is: fetched beside it, upgraded by
the same rules, merged, with its operations named in `operationNames`.
