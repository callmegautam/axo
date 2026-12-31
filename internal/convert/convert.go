package convert

import (
	"bytes"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"math/big"
	"net/url"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

const (
	alphanumeric = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	// Timestamps above this are taken as milliseconds.
	millisecondThreshold = 1e11
	maxSecretLength      = 4096
)

func JSON(text string) (string, error) {
	var out bytes.Buffer
	if err := json.Indent(&out, []byte(strings.TrimSpace(text)), "", "  "); err != nil {
		var syntax *json.SyntaxError
		if errors.As(err, &syntax) {
			line := 1 + strings.Count(strings.TrimSpace(text)[:syntax.Offset], "\n")
			return "", fmt.Errorf("invalid JSON on line %d: %w", line, err)
		}
		return "", fmt.Errorf("invalid JSON: %w", err)
	}
	return out.String(), nil
}

func JWT(token string, now time.Time) (string, error) {
	parts := strings.Split(strings.TrimPrefix(strings.TrimSpace(token), "Bearer "), ".")
	if len(parts) != 3 {
		return "", errors.New("a JWT has three parts separated by dots")
	}
	var out strings.Builder
	var claims map[string]any
	for i, title := range []string{"header", "payload"} {
		data, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[i], "="))
		if err != nil {
			return "", fmt.Errorf("bad %s: %w", title, err)
		}
		pretty, err := JSON(string(data))
		if err != nil {
			return "", fmt.Errorf("bad %s: %w", title, err)
		}
		fmt.Fprintf(&out, "%s: %s\n", title, pretty)
		if title == "payload" {
			if err := json.Unmarshal(data, &claims); err != nil {
				return "", err
			}
		}
	}
	for _, claim := range []struct{ key, label string }{{"iat", "issued"}, {"nbf", "valid from"}, {"exp", "expires"}} {
		if seconds, ok := claims[claim.key].(float64); ok {
			moment := time.Unix(int64(seconds), 0)
			note := ""
			if claim.key == "exp" && now.After(moment) {
				note = " (expired)"
			}
			fmt.Fprintf(&out, "%s: %s%s\n", claim.label, moment.Format(time.RFC1123), note)
		}
	}
	out.WriteString("signature not verified")
	return out.String(), nil
}

func parseTime(value string, now time.Time) (time.Time, error) {
	if value == "" || value == "now" {
		return now, nil
	}
	if number, err := strconv.ParseInt(value, 10, 64); err == nil {
		if number > millisecondThreshold {
			return time.UnixMilli(number), nil
		}
		return time.Unix(number, 0), nil
	}
	for _, layout := range []string{time.RFC3339, time.RFC1123, time.DateTime, "2006-01-02 15:04", time.DateOnly} {
		if parsed, err := time.ParseInLocation(layout, value, now.Location()); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, errors.New("use a unix timestamp or a date like 2026-12-31 15:04")
}

func Time(value string, zones []string, now time.Time) (string, error) {
	moment, err := parseTime(strings.TrimSpace(value), now)
	if err != nil {
		return "", err
	}
	const layout = "Mon 2006-01-02 15:04:05 MST"
	lines := []string{
		"unix   " + strconv.FormatInt(moment.Unix(), 10),
		"local  " + moment.In(now.Location()).Format(layout),
		"utc    " + moment.UTC().Format(layout),
	}
	for _, zone := range zones {
		location, err := time.LoadLocation(zone)
		if err != nil {
			return "", err
		}
		lines = append(lines, zone+"  "+moment.In(location).Format(layout))
	}
	return strings.Join(lines, "\n"), nil
}

func UUID(isOrdered bool, now time.Time) string {
	var id [16]byte
	rand.Read(id[:])
	version := byte(0x40)
	if isOrdered {
		var stamp [8]byte
		binary.BigEndian.PutUint64(stamp[:], uint64(now.UnixMilli()))
		copy(id[:6], stamp[2:])
		version = 0x70
	}
	id[6] = id[6]&0x0f | version
	id[8] = id[8]&0x3f | 0x80
	text := hex.EncodeToString(id[:])
	return text[:8] + "-" + text[8:12] + "-" + text[12:16] + "-" + text[16:20] + "-" + text[20:]
}

func Secret(length int, format string) (string, error) {
	if length < 1 || length > maxSecretLength {
		return "", fmt.Errorf("length must be between 1 and %d", maxSecretLength)
	}
	switch format {
	case "alnum":
		out := make([]byte, length)
		limit := big.NewInt(int64(len(alphanumeric)))
		for i := range out {
			index, err := rand.Int(rand.Reader, limit)
			if err != nil {
				return "", err
			}
			out[i] = alphanumeric[index.Int64()]
		}
		return string(out), nil
	case "hex", "base64":
		raw := make([]byte, length)
		rand.Read(raw)
		if format == "hex" {
			return hex.EncodeToString(raw)[:length], nil
		}
		return base64.RawURLEncoding.EncodeToString(raw)[:length], nil
	}
	return "", errors.New("format is alnum, hex or base64")
}

func Base64(text string, isDecode, isURLSafe bool) (string, error) {
	encoding := base64.StdEncoding
	if isURLSafe {
		encoding = base64.URLEncoding
	}
	if !isDecode {
		return encoding.EncodeToString([]byte(text)), nil
	}
	clean := strings.TrimRight(strings.TrimSpace(text), "=")
	data, err := encoding.WithPadding(base64.NoPadding).DecodeString(clean)
	return string(data), err
}

func URL(text string, isDecode bool) (string, error) {
	if isDecode {
		return url.QueryUnescape(text)
	}
	return url.QueryEscape(text), nil
}

var algorithms = map[string]func() hash.Hash{"md5": md5.New, "sha1": sha1.New, "sha256": sha256.New, "sha512": sha512.New}

func GuessAlgorithm(sum string) string {
	switch len(strings.TrimSpace(sum)) {
	case md5.Size * 2:
		return "md5"
	case sha1.Size * 2:
		return "sha1"
	case sha512.Size * 2:
		return "sha512"
	}
	return "sha256"
}

func Hash(reader io.Reader, algorithm string) (string, error) {
	create, ok := algorithms[algorithm]
	if !ok {
		return "", errors.New("algorithm is md5, sha1, sha256 or sha512")
	}
	digest := create()
	if _, err := io.Copy(digest, reader); err != nil {
		return "", err
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}
