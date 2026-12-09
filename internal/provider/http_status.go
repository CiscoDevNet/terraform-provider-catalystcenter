package provider

import (
	"errors"
	"slices"

	cc "github.com/netascode/go-catalystcenter"
)

// httpStatusIs reports whether Catalyst Center answered the request with one of the given status codes.
func httpStatusIs(err error, statusCodes ...int) bool {
	var httpErr *cc.HTTPError
	return errors.As(err, &httpErr) && slices.Contains(statusCodes, httpErr.StatusCode)
}
