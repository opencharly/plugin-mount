// Command serve runs the plugin as a file of its own, on the descriptors core hands it.
package main

import (
	mount "github.com/opencharly/plugin-mount"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Serve(mount.NewServer()) }
