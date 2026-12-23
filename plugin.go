// Package parameter serves the capability type `parameter`: a value a node takes from whoever uses it.
//
// Core calls NewServer in its own process for the copy its binary carries, and cmd/serve starts the
// same server as a process of its own (D-CORE-4, D-PROTO-3).
package parameter

import (
	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

// NewServer is the plugin's method-table server. A parameter has its value before anything is realized, so a
// binding carries the name alone.
func NewServer() pb.CharlyServer {
	return sdk.NewTypeServer("github.com/opencharly/plugin-parameter", "parameter", nil)
}
