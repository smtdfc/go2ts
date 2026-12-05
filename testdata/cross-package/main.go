package cross

import "net/url"

type UsesShared struct {
	Shared Shared
	Link   url.URL
}
