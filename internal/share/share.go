package share

import (
	"archive/zip"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"rsc.io/qr"
)

const (
	requestsPerWindow = 30
	rateWindow        = 10 * time.Second
	quietZone         = 2
)

type Options struct {
	Port     int
	Timeout  time.Duration
	Keep     bool
	MaxBytes int64
}

// QR draws two modules per character with half blocks, light on dark terminals.
func QR(writer io.Writer, text string) error {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return err
	}
	for y := -quietZone; y < code.Size+quietZone; y += 2 {
		var line strings.Builder
		for x := -quietZone; x < code.Size+quietZone; x++ {
			switch top, bottom := code.Black(x, y), code.Black(x, y+1); {
			case top && bottom:
				line.WriteRune(' ')
			case top:
				line.WriteRune('▄')
			case bottom:
				line.WriteRune('▀')
			default:
				line.WriteRune('█')
			}
		}
		if _, err := fmt.Fprintln(writer, line.String()); err != nil {
			return err
		}
	}
	return nil
}

func Serve(ctx context.Context, path string, options Options, log io.Writer) error {
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	name := filepath.Base(path)
	if info.IsDir() {
		name += ".zip"
	}
	return run(ctx, options, log, func(done func()) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			if request.Method != http.MethodGet && request.Method != http.MethodHead {
				writer.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			writer.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
			counted := &counter{ResponseWriter: writer}
			var err error
			if info.IsDir() {
				writer.Header().Set("Content-Type", "application/zip")
				if request.Method == http.MethodGet {
					err = zipFolder(counted, path)
				}
			} else {
				http.ServeFile(counted, request, path)
			}
			isComplete := err == nil && request.Context().Err() == nil && request.Method == http.MethodGet &&
				(info.IsDir() || counted.written == info.Size())
			if isComplete {
				fmt.Fprintln(log, "downloaded by", request.RemoteAddr)
				if !options.Keep {
					done()
				}
			}
		})
	})
}

type counter struct {
	http.ResponseWriter
	written int64
}

func (c *counter) Write(data []byte) (int, error) {
	count, err := c.ResponseWriter.Write(data)
	c.written += int64(count)
	return count, err
}

// Symlinks are skipped so nothing outside the folder is shared.
func zipFolder(writer io.Writer, folder string) error {
	archive := zip.NewWriter(writer)
	root := os.DirFS(folder)
	err := fs.WalkDir(root, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		source, err := root.Open(name)
		if err != nil {
			return err
		}
		defer source.Close()
		info, err := entry.Info()
		if err != nil {
			return err
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name, header.Method = name, zip.Deflate
		target, err := archive.CreateHeader(header)
		if err != nil {
			return err
		}
		_, err = io.Copy(target, source)
		return err
	})
	return errors.Join(err, archive.Close())
}

func Receive(ctx context.Context, folder string, options Options, log io.Writer) error {
	info, err := os.Stat(folder)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a folder", folder)
	}
	return run(ctx, options, log, func(func()) http.Handler {
		return uploadHandler(folder, options.MaxBytes, log)
	})
}

const uploadPage = `<!doctype html><meta name="viewport" content="width=device-width,initial-scale=1">
<title>axo receive</title><body style="font:18px system-ui;max-width:28rem;margin:3rem auto;padding:0 1rem">
<p>%s</p><form method="post" enctype="multipart/form-data"><p><input type="file" name="file" multiple required></p>
<button style="font:inherit;padding:.5rem 1.5rem">Send</button></form>`

func uploadHandler(folder string, maxBytes int64, log io.Writer) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		message := "Send files to this computer."
		if request.Method == http.MethodPost {
			request.Body = http.MaxBytesReader(writer, request.Body, maxBytes)
			names, err := saveParts(request, folder)
			for _, name := range names {
				fmt.Fprintln(log, "received", name)
			}
			if err != nil {
				http.Error(writer, "upload failed", http.StatusBadRequest)
				fmt.Fprintln(log, "upload failed:", err)
				return
			}
			message = "Received " + strconv.Itoa(len(names)) + " file(s): " + html.EscapeString(strings.Join(names, ", "))
		}
		writer.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(writer, uploadPage, message)
	})
}

func saveParts(request *http.Request, folder string) ([]string, error) {
	reader, err := request.MultipartReader()
	if err != nil {
		return nil, err
	}
	var names []string
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return names, nil
		}
		if err != nil {
			return names, err
		}
		if part.FileName() == "" {
			continue
		}
		name, err := save(folder, part.FileName(), part)
		if err != nil {
			return names, err
		}
		names = append(names, name)
	}
}

// Keeps only the base name and never overwrites.
func save(folder, wanted string, content io.Reader) (string, error) {
	name := filepath.Base(strings.ReplaceAll(wanted, `\`, "/"))
	if name == "." || name == ".." || name == string(filepath.Separator) {
		return "", errors.New("bad file name")
	}
	extension := filepath.Ext(name)
	stem := strings.TrimSuffix(name, extension)
	for i := 2; ; i++ {
		target := filepath.Join(folder, name)
		file, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			name = stem + "-" + strconv.Itoa(i) + extension
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = io.Copy(file, content)
		if err = errors.Join(err, file.Close()); err != nil {
			os.Remove(target)
			return "", err
		}
		return name, nil
	}
}

// Everything sits behind a random path and a shared rate limit.
func guard(token string, next http.Handler) http.Handler {
	var lock sync.Mutex
	var windowStart time.Time
	count := 0
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		lock.Lock()
		if time.Since(windowStart) > rateWindow {
			windowStart, count = time.Now(), 0
		}
		count++
		isLimited := count > requestsPerWindow
		lock.Unlock()
		switch {
		case isLimited:
			writer.WriteHeader(http.StatusTooManyRequests)
		case request.URL.Path != "/"+token:
			http.NotFound(writer, request)
		default:
			next.ServeHTTP(writer, request)
		}
	})
}

func lanAddress() string {
	// No packet is sent, this only asks which interface would be used.
	connection, err := net.Dial("udp4", "192.0.2.1:9")
	if err != nil {
		return "localhost"
	}
	defer connection.Close()
	return connection.LocalAddr().(*net.UDPAddr).IP.String()
}

func run(ctx context.Context, options Options, log io.Writer, build func(done func()) http.Handler) error {
	listener, err := net.Listen("tcp", ":"+strconv.Itoa(options.Port))
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, options.Timeout)
	defer cancel()
	ctx, done := context.WithCancel(ctx)
	defer done()

	token := strings.ToLower(rand.Text()[:12])
	server := &http.Server{Handler: guard(token, build(done)), ReadHeaderTimeout: 10 * time.Second}
	url := fmt.Sprintf("http://%s:%d/%s", lanAddress(), listener.Addr().(*net.TCPAddr).Port, token)
	if err := QR(log, url); err != nil {
		return err
	}
	fmt.Fprintf(log, "%s\nopen on the same network, ctrl+c to stop (stops by itself in %s)\n", url, options.Timeout)

	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdown, release := context.WithTimeout(context.Background(), 5*time.Second)
	defer release()
	return server.Shutdown(shutdown)
}
