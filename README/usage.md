To install the library, use the following command:

```shell
go get github.com/go-api-libs/hubspot/pkg/hubspot
```

The client reads a service key, or a private app's access token, from `HUBSPOT_ACCESS_TOKEN`, or takes it with
`hubspot.WithBearer`. Give it the scopes `crm.objects.contacts.read` and `crm.objects.contacts.write`.

### Example 1: Create a Contact and Read It Back

```go
package main

import (
	"context"
	"fmt"

	"github.com/go-api-libs/hubspot/pkg/hubspot"
)

func main() {
	c, err := hubspot.NewClient()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	contact, err := c.CreateContact(ctx, hubspot.SimplePublicObjectInputForCreate{
		Properties: map[string]string{"email": "ada@example.com", "firstname": "Ada", "lastname": "Lovelace"},
	})
	if err != nil {
		panic(err)
	}

	// by its email, or by contact.ID without IDProperty
	got, err := c.GetContact(ctx, "ada@example.com", &hubspot.GetContactParams{
		IDProperty: "email",
		Properties: []string{"firstname", "lastname"},
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(contact.ID, got.Properties["firstname"], got.Properties["lastname"])
}
```

### Example 2: Search Contacts

```go
package main

import (
	"context"
	"fmt"

	"github.com/go-api-libs/hubspot/pkg/hubspot"
)

func main() {
	c, err := hubspot.NewClient()
	if err != nil {
		panic(err)
	}

	res, err := c.SearchContacts(context.Background(), hubspot.PublicObjectSearchRequest{
		FilterGroups: hubspot.FilterGroups{{Filters: hubspot.Filters{{
			PropertyName: "email",
			Operator:     hubspot.FilterOperatorContainsToken,
			Value:        "*@example.com",
		}}}},
		Properties: []string{"email", "firstname"},
		Limit:      10,
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(res.Total, "contacts")

	for _, r := range res.Results {
		fmt.Println(r.ID, r.Properties["email"])
	}
}
```

### Example 3: Update Contacts in a Batch

```go
package main

import (
	"context"

	"github.com/go-api-libs/hubspot/pkg/hubspot"
)

func main() {
	c, err := hubspot.NewClient()
	if err != nil {
		panic(err)
	}

	// makes the contacts it finds no email for
	if _, err := c.UpsertContacts(context.Background(), hubspot.BatchInputSimplePublicObjectBatchInput{
		Inputs: hubspot.SimplePublicObjectBatchInputs{
			{ID: "ada@example.com", IDProperty: "email", Properties: map[string]string{"jobtitle": "Analyst"}},
			{ID: "grace@example.com", IDProperty: "email", Properties: map[string]string{"firstname": "Grace"}},
		},
	}); err != nil {
		panic(err)
	}
}
```

### Example 4: Errors

An error the API answers in JSON is a `*hubspot.Error`, with HubSpot's category and message. HubSpot answers a
contact it does not know with a page of HTML instead.

```go
package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-api-libs/hubspot/pkg/hubspot"
)

func main() {
	c, err := hubspot.NewClient()
	if err != nil {
		panic(err)
	}

	_, err = c.CreateContact(context.Background(), hubspot.SimplePublicObjectInputForCreate{
		Properties: map[string]string{"no_such_property": "x"},
	})

	var apiErr *hubspot.Error
	if errors.As(err, &apiErr) {
		fmt.Println(apiErr.Category, apiErr.Message)
	}
}
```
