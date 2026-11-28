package config

import (
	"strings"

	"github.com/mooss/jenai/go/workspace"
)

type Prompt struct {
	// Context is the paths and content of the included files.
	Context workspace.FileContext

	// ContextAbove is true when the context files should be included at the top of the prompt.
	ContextAbove bool

	// Clipboard is the content read from the clipboard.
	Clipboard string

	// Positional is the joined positional arguments.
	Positional string

	// Primary is the compiled named prompt or the content of the clipboard.
	Primary string

	// Stdin is the content from the standard input.
	Stdin string
}

// Empty returns true when the prompt is empty (the context does not count here).
func (p Prompt) Empty() bool {
	return p.Clipboard == "" && p.Positional == "" && p.Primary == "" && p.Stdin == ""
}

// String returns the full content of the prompt.
func (p Prompt) String() string {
	return strings.Join(p.addContext(p.static()), "\n\n")
}

func (p Prompt) static() []string {
	buf := []string{}
	if len(p.Primary) > 0 {
		buf = append(buf, p.Primary)
	}

	appendSource := func(name, content string) {
		if len(content) == 0 {
			return
		}
		if len(buf) > 0 {
			buf = append(buf, "## "+name)
		}
		buf = append(buf, content)
	}

	appendSource("CLI arguments", p.Positional)
	appendSource("Clipboard", p.Clipboard)
	appendSource("Stdin", p.Stdin)

	return buf
}

// Static returns the static part of the prompt (without the context).
func (p Prompt) Static() string {
	return strings.Join(p.static(), "\n\n")
}

func (p Prompt) addContext(buf []string) []string {
	if p.Context.Empty() {
		return buf
	}

	if p.ContextAbove {
		buf = append([]string{p.Context.Markdown()}, buf...)
	} else {
		buf = append(buf, p.Context.Markdown())
	}

	return buf
}
