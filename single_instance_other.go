//go:build !(windows && 386)

package mygo

// secondInstanceAddr returns the Unix socket the second instance of the
// app connects to (single_instance_386.go for Windows XP).
func secondInstanceAddr(path string) (network, addr string) { return "unix", path }
