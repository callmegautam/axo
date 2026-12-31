package ui

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"golang.org/x/term"
)

const visibleRows = 12

var (
	ErrCancelled = errors.New("cancelled")
	errNoInput   = errors.New("needs a terminal")
)

func StdinIsTerminal() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

func IsInteractive() bool { return StdinIsTerminal() && term.IsTerminal(int(os.Stderr.Fd())) }

func Prompt(question string) (string, error) {
	if !StdinIsTerminal() {
		return "", errNoInput
	}
	fmt.Fprint(os.Stderr, question)
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return "", ErrCancelled
	}
	return strings.TrimSpace(line), nil
}

func Confirm(question string, assumeYes bool) error {
	if assumeYes {
		return nil
	}
	answer, err := Prompt(question + " [y/N] ")
	if errors.Is(err, errNoInput) {
		return errors.New("not a terminal, pass --yes to confirm")
	}
	if err != nil {
		return err
	}
	if !strings.EqualFold(answer, "y") && !strings.EqualFold(answer, "yes") {
		return ErrCancelled
	}
	return nil
}

func Choose(title string, items []string) (int, error) {
	chosen, err := pick(title, items, false)
	if err != nil {
		return 0, err
	}
	return chosen[0], nil
}

func ChooseMany(title string, items []string) ([]int, error) {
	return pick(title, items, true)
}

func matching(items []string, filter string) []int {
	var found []int
	for i, item := range items {
		if strings.Contains(strings.ToLower(item), strings.ToLower(filter)) {
			found = append(found, i)
		}
	}
	return found
}

func pick(title string, items []string, isMany bool) ([]int, error) {
	if !IsInteractive() {
		return nil, errNoInput
	}
	state, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return nil, err
	}
	defer term.Restore(int(os.Stdin.Fd()), state)

	width, _, err := term.GetSize(int(os.Stderr.Fd()))
	if err != nil || width < 10 {
		width = 80
	}
	filter, cursor, drawn := "", 0, 0
	selected := map[int]bool{}
	erase := func() {
		if drawn > 0 {
			fmt.Fprintf(os.Stderr, "\x1b[%dA", drawn)
		}
		fmt.Fprint(os.Stderr, "\r\x1b[J")
	}
	defer erase()

	input := make([]byte, 64)
	for {
		found := matching(items, filter)
		cursor = max(0, min(cursor, len(found)-1))
		erase()
		hint := ""
		if isMany {
			hint = " (space selects)"
		}
		fmt.Fprintf(os.Stderr, "%s%s> %s\r\n", title, hint, filter)
		drawn = 1
		top := max(0, cursor-visibleRows+1)
		for row := top; row < len(found) && row < top+visibleRows; row++ {
			pointer, box := " ", ""
			if row == cursor {
				pointer = ">"
			}
			if isMany {
				box = "[ ] "
				if selected[found[row]] {
					box = "[x] "
				}
			}
			line := []rune(strings.ReplaceAll(pointer+" "+box+items[found[row]], "\n", " "))
			fmt.Fprintf(os.Stderr, "%s\r\n", string(line[:min(len(line), width-1)]))
			drawn++
		}

		count, err := os.Stdin.Read(input)
		if err != nil {
			return nil, ErrCancelled
		}
		switch key := string(input[:count]); key {
		case "\x03", "\x1b":
			return nil, ErrCancelled
		case "\x1b[A", "\x10":
			cursor--
		case "\x1b[B", "\x0e":
			cursor++
		case "\x7f", "\b":
			if runes := []rune(filter); len(runes) > 0 {
				filter = string(runes[:len(runes)-1])
			}
		case "\r":
			if len(found) == 0 {
				continue
			}
			if !isMany {
				return []int{found[cursor]}, nil
			}
			var chosen []int
			for index, isOn := range selected {
				if isOn {
					chosen = append(chosen, index)
				}
			}
			slices.Sort(chosen)
			return chosen, nil
		case " ":
			if isMany && len(found) > 0 {
				selected[found[cursor]] = !selected[found[cursor]]
				continue
			}
			filter += key
		default:
			if key >= " " {
				filter += key
			}
		}
	}
}
