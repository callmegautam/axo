package ports

import (
	"cmp"
	"os"
	"slices"
)

type Listener struct {
	Port    int    `json:"port"`
	PID     int    `json:"pid"`
	Process string `json:"process"`
	Address string `json:"address"`
}

// List returns listening TCP ports, all of them when port is 0.
func List(port int) ([]Listener, error) {
	all, err := listen()
	if err != nil {
		return nil, err
	}
	found := []Listener{}
	for _, listener := range all {
		if port == 0 || listener.Port == port {
			found = append(found, listener)
		}
	}
	slices.SortFunc(found, func(a, b Listener) int {
		return cmp.Or(cmp.Compare(a.Port, b.Port), cmp.Compare(a.PID, b.PID), cmp.Compare(a.Address, b.Address))
	})
	return slices.Compact(found), nil
}

func Kill(pid int) error {
	process, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return terminate(process)
}
