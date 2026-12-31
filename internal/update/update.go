package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	latestURL   = "https://api.github.com/repos/callmegautam/axo/releases/latest"
	downloadURL = "https://github.com/callmegautam/axo/releases/download/"
	maxDownload = 100 << 20
)

func fetch(url string) ([]byte, error) {
	client := http.Client{Timeout: 2 * time.Minute}
	response, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, response.Status)
	}
	return io.ReadAll(io.LimitReader(response.Body, maxDownload))
}

func managedBy(path string) string {
	switch {
	case strings.Contains(path, "/Cellar/") || strings.Contains(path, "/linuxbrew/"):
		return "brew upgrade axo"
	case strings.Contains(path, `\scoop\`):
		return "scoop update axo"
	case path == "/usr/bin/axo":
		return "sudo dnf upgrade axo"
	}
	return ""
}

func Run(current string, isCheckOnly bool) (string, error) {
	data, err := fetch(latestURL)
	if err != nil {
		return "", err
	}
	var release struct {
		Tag string `json:"tag_name"`
	}
	if err := json.Unmarshal(data, &release); err != nil || release.Tag == "" {
		return "", errors.New("could not read the latest release")
	}
	if release.Tag == current {
		return "already on " + current, nil
	}
	if isCheckOnly {
		return release.Tag + " is available, you have " + current, nil
	}
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	if executable, err = filepath.EvalSymlinks(executable); err != nil {
		return "", err
	}
	if command := managedBy(executable); command != "" {
		return "installed by a package manager, run: " + command, nil
	}

	name := "axo_" + runtime.GOOS + "_" + runtime.GOARCH + ".tar.gz"
	if runtime.GOOS == "windows" {
		name = strings.TrimSuffix(name, ".tar.gz") + ".zip"
	}
	archive, err := fetch(downloadURL + release.Tag + "/" + name)
	if err != nil {
		return "", err
	}
	sums, err := fetch(downloadURL + release.Tag + "/checksums.txt")
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(archive)
	if !strings.Contains(string(sums), hex.EncodeToString(digest[:])+"  "+name+"\n") {
		return "", errors.New("checksum mismatch, nothing changed")
	}
	binary, err := unpack(archive)
	if err != nil {
		return "", err
	}
	return "updated to " + release.Tag, replace(executable, binary)
}

func unpack(archive []byte) ([]byte, error) {
	if runtime.GOOS == "windows" {
		reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			return nil, err
		}
		file, err := reader.Open("axo.exe")
		if err != nil {
			return nil, err
		}
		defer file.Close()
		return io.ReadAll(file)
	}
	compressed, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	reader := tar.NewReader(compressed)
	for {
		header, err := reader.Next()
		if err != nil {
			return nil, errors.New("release archive has no axo binary")
		}
		if header.Name == "axo" {
			return io.ReadAll(reader)
		}
	}
}

// The old file is moved aside first because Windows cannot overwrite a running program.
func replace(executable string, binary []byte) error {
	next, old := executable+".new", executable+".old"
	if err := os.WriteFile(next, binary, 0o755); err != nil {
		return err
	}
	_ = os.Remove(old)
	if err := os.Rename(executable, old); err != nil {
		return err
	}
	if err := os.Rename(next, executable); err != nil {
		return errors.Join(err, os.Rename(old, executable))
	}
	_ = os.Remove(old)
	return nil
}
