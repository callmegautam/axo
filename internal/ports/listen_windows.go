package ports

import (
	"net"
	"os/exec"
	"strconv"
	"strings"
)

func listen() ([]Listener, error) {
	out, err := exec.Command("netstat", "-ano", "-p", "TCP").Output()
	if err != nil {
		return nil, err
	}
	var found []Listener
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 5 || fields[3] != "LISTENING" {
			continue
		}
		host, portText, err := net.SplitHostPort(fields[1])
		port, portError := strconv.Atoi(portText)
		pid, pidError := strconv.Atoi(fields[4])
		if err != nil || portError != nil || pidError != nil {
			continue
		}
		found = append(found, Listener{Port: port, PID: pid, Process: "?", Address: host})
	}
	return found, nil
}
