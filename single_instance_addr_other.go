//go:build !(windows && 386)

package mygo

// secondInstanceAddr returns where the second-instance channel listens: the
// Unix socket at path. Windows XP has no AF_UNIX and takes a loopback port
// instead (single_instance_386.go).
func secondInstanceAddr(path string) (network, addr string) { return "unix", path }
