package hubspot

import "testing"

func TestError(t *testing.T) {
	for _, tc := range []struct {
		err  *Error
		want string
	}{
		{&Error{Category: "OBJECT_NOT_FOUND", Message: "Object not found."}, "OBJECT_NOT_FOUND: Object not found."},
		{&Error{Message: "Object not found."}, "Object not found."},
	} {
		if got := tc.err.Error(); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}
