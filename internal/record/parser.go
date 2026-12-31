package record

import (
	"bytes"
	"encoding/base64"
	"regexp"
	"strings"

	"github.com/callmegautam/axo/internal/last"
)

const (
	keptBlocks = 20
	maxOutput  = 1 << 20
)

var (
	marker = regexp.MustCompile(`\x1b\](133;[AC]|7773;[A-Za-z0-9+/=]*)(\x07|\x1b\\)`)
	escape = regexp.MustCompile(`\x1b(\][^\x07\x1b]*(\x07|\x1b\\)|\[[0-?]*[ -/]*[@-~]|[()][A-Z0-9]|.)`)
)

type parser struct {
	pending  []byte
	output   []byte
	command  string
	isOutput bool
	blocks   []last.Block
}

// feed reports whether a command finished, so the log can be saved.
func (p *parser) feed(data []byte) bool {
	p.pending = append(p.pending, data...)
	finished := false
	for {
		match := marker.FindSubmatchIndex(p.pending)
		if match == nil {
			break
		}
		p.collect(p.pending[:match[0]])
		body := string(p.pending[match[2]:match[3]])
		p.pending = p.pending[match[1]:]
		switch {
		case body == "133;C":
			p.isOutput, p.output = true, nil
		case body == "133;A":
			if p.isOutput {
				p.blocks = append(p.blocks, last.Block{Command: p.command, Output: render(p.output)})
				if len(p.blocks) > keptBlocks {
					p.blocks = p.blocks[1:]
				}
				finished = true
			}
			p.isOutput, p.command = false, ""
		default:
			decoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(body, "7773;"))
			if err == nil {
				p.command = strings.TrimSpace(string(decoded))
			}
		}
	}
	// Keep a possibly unfinished escape sequence for the next read.
	keep := bytes.LastIndexByte(p.pending, 0x1b)
	if keep < 0 || len(p.pending)-keep > 8192 {
		keep = len(p.pending)
	}
	p.collect(p.pending[:keep])
	p.pending = p.pending[keep:]
	return finished
}

func (p *parser) collect(data []byte) {
	if p.isOutput && len(p.output) < maxOutput {
		p.output = append(p.output, data...)
	}
}

func render(raw []byte) string {
	// The shell prints its end of line mark and padding after the last output.
	if mark := bytes.LastIndex(raw, []byte("\u2060")); mark >= 0 {
		raw = raw[:mark]
	}
	text := escape.ReplaceAllString(string(raw), "")
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, line := range lines {
		var cells []rune
		column := 0
		for _, char := range line {
			switch {
			case char == '\r':
				column = 0
			case char == '\b':
				column = max(column-1, 0)
			case char < ' ' && char != '\t':
			case column < len(cells):
				cells[column] = char
				column++
			default:
				cells = append(cells, char)
				column++
			}
		}
		lines[i] = strings.TrimRight(string(cells), " ")
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}
