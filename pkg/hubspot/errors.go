package hubspot

// Error is the message the API sent, after its category where it gave one.
func (e *Error) Error() string {
	if e.Category == "" {
		return e.Message
	}

	return e.Category + ": " + e.Message
}
