package ports

import (
	"errors"
	"os/exec"
	"strconv"
	"strings"
)

func listen() ([]Listener, error) {
	out, err := exec.Command("lsof", "-nP", "-iTCP", "-sTCP:LISTEN", "-Fpcn").Output()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return nil, err
	}
	var found []Listener
	var current Listener
	for _, line := range strings.Split(string(out), "\n") {
		if line == "" {
			continue
		}
		switch line[0] {
		case 'p':
			current.PID, _ = strconv.Atoi(line[1:])
		case 'c':
			current.Process = line[1:]
		case 'n':
			separator := strings.LastIndex(line, ":")
			if port, err := strconv.Atoi(line[separator+1:]); err == nil && separator > 0 {
				current.Port, current.Address = port, line[1:separator]
				found = append(found, current)
			}
		}
	}
	return found, nil
}
