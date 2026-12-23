package httputil

import (
	"net/http"
	"time"
)

// http.Get, http.Post and http.DefaultClient have no timeout: a server that accepts the connection
// and never answers blocks the caller forever. These clients share the default transport and bound
// the whole exchange, body included, so do not use them for media streams or large downloads.
var (
	// APIClient is for small requests to remote services.
	APIClient = &http.Client{Timeout: 30 * time.Second}
	// FileClient is for files held in memory, such as images and .torrent files.
	FileClient = &http.Client{Timeout: 2 * time.Minute}
	// LocalClient is for programs on this machine or the local network, such as media players.
	LocalClient = &http.Client{Timeout: 10 * time.Second}
)
