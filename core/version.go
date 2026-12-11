package core

// Version is the semantic version of github.com/code-visionary/d.universe-go.
const Version = "0.1.0"

// DefaultUserAgent returns the honest machine-to-machine User-Agent header
// sent by d. Universe Go SDK requests.
func DefaultUserAgent() string {
	return "code-visionary-d-universe-go/" + Version
}
