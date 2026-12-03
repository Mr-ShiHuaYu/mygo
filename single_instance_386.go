//go:build windows && 386

package mygo

import (
	"crypto/sha256"
	"encoding/binary"
	"path/filepath"
	"strconv"
)

// secondInstanceAddr returns where the second-instance channel listens.
// Windows XP has no AF_UNIX, so the channel is a loopback port derived
// from the app's key, which every instance of the app computes the same:
// only a local process can reach it, as only a local process could reach
// the socket file.
func secondInstanceAddr(path string) (network, addr string) {
	sum := sha256.Sum256([]byte(filepath.Base(path)))
	port := 41000 + int(binary.BigEndian.Uint16(sum[:2]))%20000
	return "tcp", "127.0.0.1:" + strconv.Itoa(port)
}
