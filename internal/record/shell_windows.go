package record

import "errors"

func Shell() (int, error) {
	return 0, errors.New("`axo shell` is not supported on Windows")
}
