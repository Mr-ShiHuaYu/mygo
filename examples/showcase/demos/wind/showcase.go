package wind

import (
	"math/rand/v2"
)

// Show returns the example's view.
func Show() func() {
	return newApp(rand.Uint32()).view
}
