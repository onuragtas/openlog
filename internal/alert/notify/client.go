package notify

import "net/http"

// HTTPClient is the client that channels are reached with, for other fixed destinations outside: no redirects, TLS 1.2 or later, and with
// BlockPrivate no connection to an internal address.
func HTTPClient(o Options) *http.Client { return NewSender(o).client }
