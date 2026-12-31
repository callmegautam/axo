package extract

import (
	"archive/tar"
	"archive/zip"
	"compress/bzip2"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

var suffixes = []string{".tar.gz", ".tar.bz2", ".tar.xz", ".tar.zst", ".tgz", ".tbz2", ".txz", ".tar", ".zip", ".jar", ".gz", ".bz2", ".xz", ".zst", ".7z", ".rar"}

func suffixOf(archive string) string {
	lower := strings.ToLower(archive)
	for _, suffix := range suffixes {
		if strings.HasSuffix(lower, suffix) {
			return suffix
		}
	}
	return ""
}

func Destination(archive, wanted string) string {
	if wanted != "" {
		return wanted
	}
	name := filepath.Base(archive)
	return name[:len(name)-len(suffixOf(name))]
}

// Extract creates a new folder (or file for a lone compressed file) and never overwrites.
func Extract(archive, wanted string) (string, error) {
	suffix := suffixOf(archive)
	if suffix == "" {
		return "", errors.New("unknown archive type")
	}
	source, err := os.Open(archive)
	if err != nil {
		return "", err
	}
	defer source.Close()

	destination := Destination(archive, wanted)
	if destination == "" {
		return "", errors.New("pick a name with --output")
	}
	if _, err := os.Lstat(destination); !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("%s already exists, pick another name with --output", destination)
	}

	switch suffix {
	case ".gz", ".bz2", ".xz", ".zst":
		return destination, decompressFile(source, suffix, destination)
	}
	if err := os.Mkdir(destination, 0o755); err != nil {
		return "", err
	}
	if suffix == ".7z" || suffix == ".rar" {
		command := exec.Command("7z", "x", "-o"+destination, "--", archive)
		command.Stdout, command.Stderr = os.Stderr, os.Stderr
		err = command.Run()
	} else {
		var root *os.Root
		if root, err = os.OpenRoot(destination); err == nil {
			defer root.Close()
			if suffix == ".zip" || suffix == ".jar" {
				err = unzip(source, root)
			} else {
				err = untar(source, suffix, root)
			}
		}
	}
	if err != nil {
		os.RemoveAll(destination)
		return "", err
	}
	return destination, nil
}

func decompress(source io.Reader, suffix string) (io.ReadCloser, error) {
	switch suffix {
	case ".tar":
		return io.NopCloser(source), nil
	case ".gz", ".tar.gz", ".tgz":
		return gzip.NewReader(source)
	case ".bz2", ".tar.bz2", ".tbz2":
		return io.NopCloser(bzip2.NewReader(source)), nil
	}
	tool := "xz"
	if strings.HasSuffix(suffix, "zst") {
		tool = "zstd"
	}
	command := exec.Command(tool, "-dc")
	command.Stdin, command.Stderr = source, os.Stderr
	out, err := command.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := command.Start(); err != nil {
		return nil, fmt.Errorf("%s is needed for this file: %w", tool, err)
	}
	return &process{out, command}, nil
}

type process struct {
	io.ReadCloser
	command *exec.Cmd
}

func (p *process) Close() error {
	_, _ = io.Copy(io.Discard, p.ReadCloser)
	return p.command.Wait()
}

func decompressFile(source io.Reader, suffix, destination string) (err error) {
	reader, err := decompress(source, suffix)
	if err != nil {
		return err
	}
	target, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return errors.Join(err, reader.Close())
	}
	_, err = io.Copy(target, reader)
	err = errors.Join(err, reader.Close(), target.Close())
	if err != nil {
		os.Remove(destination)
	}
	return err
}

func untar(source io.Reader, suffix string, root *os.Root) (err error) {
	reader, err := decompress(source, suffix)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, reader.Close()) }()
	archive := tar.NewReader(reader)
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		name, err := safeName(header.Name)
		if err != nil {
			return err
		}
		switch header.Typeflag {
		case tar.TypeDir:
			err = root.MkdirAll(name, 0o755)
		case tar.TypeReg:
			err = writeFile(root, name, fs.FileMode(header.Mode), archive)
		case tar.TypeSymlink:
			err = link(root, header.Linkname, name)
		}
		if err != nil {
			return err
		}
	}
}

func unzip(source *os.File, root *os.Root) error {
	info, err := source.Stat()
	if err != nil {
		return err
	}
	archive, err := zip.NewReader(source, info.Size())
	if err != nil {
		return err
	}
	for _, file := range archive.File {
		name, err := safeName(file.Name)
		if err != nil {
			return err
		}
		if file.FileInfo().IsDir() {
			if err := root.MkdirAll(name, 0o755); err != nil {
				return err
			}
			continue
		}
		content, err := file.Open()
		if err != nil {
			return err
		}
		if file.Mode()&fs.ModeSymlink != 0 {
			var target []byte
			if target, err = io.ReadAll(content); err == nil {
				err = link(root, string(target), name)
			}
		} else {
			err = writeFile(root, name, file.Mode(), content)
		}
		if err = errors.Join(err, content.Close()); err != nil {
			return err
		}
	}
	return nil
}

func safeName(name string) (string, error) {
	clean := path.Clean(strings.ReplaceAll(name, `\`, "/"))
	if !filepath.IsLocal(clean) {
		return "", fmt.Errorf("refusing path that leaves the folder: %s", name)
	}
	return filepath.FromSlash(clean), nil
}

func link(root *os.Root, target, name string) error {
	if filepath.IsAbs(target) || !filepath.IsLocal(filepath.Join(filepath.Dir(name), target)) {
		return fmt.Errorf("refusing link that leaves the folder: %s", name)
	}
	if err := root.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	return root.Symlink(target, name)
}

func writeFile(root *os.Root, name string, mode fs.FileMode, content io.Reader) error {
	if err := root.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode.Perm()|0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(file, content)
	return errors.Join(err, file.Close())
}
