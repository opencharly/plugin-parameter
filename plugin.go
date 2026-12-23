// Package parameter serves the capability type `parameter`: a value a node takes from whoever uses it.
//
// cmd/serve starts the server as a process of its own. A charly binary that carries the plugin calls NewServer in
// its own process (D-CORE-4, D-PROTO-3).
package parameter

import (
	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer {
	return sdk.NewTypeServer("github.com/opencharly/plugin-parameter", "parameter", nil)
}
