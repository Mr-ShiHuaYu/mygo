// Command appr prints whether a GPU renderer is possible here, and whether
// one can be made: the two answers a window's style depends on.
package main

import (
	"fmt"

	"github.com/egoist/mygo/internal/gpu/d3d9"
	"github.com/egoist/mygo/ui"
)

func main() {
	fmt.Printf("ui.GPURendererAvailable() = %v\n", ui.GPURendererAvailable())
	fmt.Printf("d3d9.Available()          = %v\n", d3d9.Available())
}
