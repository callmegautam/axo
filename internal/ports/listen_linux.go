package ports

import (
	"encoding/binary"
	"encoding/hex"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const listenState = "0A"

func listen() ([]Listener, error) {
	owners := socketOwners()
	var found []Listener
	for _, path := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, line := range strings.Split(string(data), "\n")[1:] {
			fields := strings.Fields(line)
			if len(fields) < 10 || fields[3] != listenState {
				continue
			}
			host, port, ok := parseAddress(fields[1])
			if !ok {
				continue
			}
			pid := owners[fields[9]]
			name := "?"
			if comm, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/comm"); err == nil {
				name = strings.TrimSpace(string(comm))
			}
			found = append(found, Listener{Port: port, PID: pid, Process: name, Address: host})
		}
	}
	return found, nil
}

// The kernel writes addresses as little endian 32 bit words in hex.
func parseAddress(value string) (string, int, bool) {
	hostHex, portHex, _ := strings.Cut(value, ":")
	raw, err := hex.DecodeString(hostHex)
	port, portError := strconv.ParseUint(portHex, 16, 16)
	if err != nil || portError != nil || len(raw)%4 != 0 {
		return "", 0, false
	}
	for i := 0; i < len(raw); i += 4 {
		binary.BigEndian.PutUint32(raw[i:], binary.LittleEndian.Uint32(raw[i:]))
	}
	return net.IP(raw).String(), int(port), true
}

func socketOwners() map[string]int {
	owners := map[string]int{}
	links, _ := filepath.Glob("/proc/[0-9]*/fd/*")
	for _, link := range links {
		target, err := os.Readlink(link)
		if err != nil || !strings.HasPrefix(target, "socket:[") {
			continue
		}
		if pid, err := strconv.Atoi(strings.Split(link, "/")[2]); err == nil {
			owners[strings.TrimSuffix(strings.TrimPrefix(target, "socket:["), "]")] = pid
		}
	}
	return owners
}
