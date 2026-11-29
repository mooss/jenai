package workspace

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/mooss/bagend/go/fun/eager/lie"
	"github.com/mooss/jenai/go/highlight"
)

// FileContext carries file contents so they can be rendered or reused in various ways.
type FileContext struct {
	Readable  PathContentSection
	Writable  PathContentSection
	Creatable []string
}

// AsMap serialises the file context as a map.
func (fc FileContext) AsMap() map[string]any {
	res := map[string]any{}
	res["readable"] = fc.Readable.AsMap()
	res["writable"] = fc.Writable.AsMap()
	res["creatable"] = fc.Creatable
	return res
}

// Empty reports whether the context holds no files.
func (fc FileContext) Empty() bool {
	return fc.Readable.Empty() && fc.Writable.Empty() && len(fc.Creatable) == 0
}

// Paths returns every path in display order.
func (fc FileContext) Paths() []string {
	return slices.Concat(fc.Readable.Paths(), fc.Writable.Paths(), fc.Creatable)
}

// Markdown renders the whole context as Markdown.
func (fc FileContext) Markdown() string {
	var sb strings.Builder
	first := true
	prevHasLinum := false

	if !fc.Readable.Empty() {
		fc.Readable.writeTo(&sb, first, prevHasLinum)
		first = false
		prevHasLinum = fc.Readable.LineNumbers
	}
	if !fc.Writable.Empty() {
		fc.Writable.writeTo(&sb, first, prevHasLinum)
		first = false
		// prevHasLinum = prevHasLinum || fc.Writable.LineNumbers
	}
	if len(fc.Creatable) > 0 {
		writeCreatableSection(&sb, fc.Creatable, first)
	}
	return sb.String()
}

////////////////////////
// PathContentSection //

// PathContentSection groups file contents under a title.
type PathContentSection struct {
	Title       string
	Files       []PathContent
	LineNumbers bool
}

func (s PathContentSection) AsMap() map[string]string {
	fun := func(pc PathContent) (string, string) { return pc.Path, string(pc.Content) }
	return lie.ToMap(fun, s.Files)
}

// newPathContentSection loads all paths into a section.
func newPathContentSection(title string, paths []string, linum bool) (PathContentSection, error) {
	section := PathContentSection{Title: title, LineNumbers: linum}
	for _, path := range paths {
		pc, err := readPathContent(path)
		if err != nil {
			return PathContentSection{}, err
		}
		section.Files = append(section.Files, pc)
	}
	return section, nil
}

// Empty reports whether the section holds no files.
func (s PathContentSection) Empty() bool {
	return len(s.Files) == 0
}

func (s PathContentSection) Paths() []string { return lie.Map(PathContent.GetPath, s.Files) }

// writeTo renders a single section, including its header and files.
//
//revive:disable:line-length-limit
func (s PathContentSection) writeTo(sb *strings.Builder, first bool, prevHasLinum bool) {
	if !first {
		sb.WriteRune('\n')
	}
	sb.WriteString("## ")
	sb.WriteString(s.Title)
	sb.WriteString("\n")

	if first {
		sb.WriteString("\nFiles are provided in Markdown code blocks, with a `### Start of $FILENAME` section above and a `> End of $FILENAME` quote below.")
		sb.WriteString("\nThe Markdown code block fences (triple backticks) just after the start and just before the end are not part of the files.")
	}
	if s.LineNumbers {
		sb.WriteString("\nThe files in this section are prefixed with the line number in the format `line: `.")
	} else if !first && prevHasLinum {
		// A previous section has line numbers, clarify that this one does not.
		sb.WriteString("\nThe files in this section do not contain line numbers.")
	}
	sb.WriteString("\n")

	for _, pc := range s.Files {
		pc.writeTo(sb, s.LineNumbers)
	}
}

/////////////////
// PathContent //

// PathContent carries a file path along with its raw content.
type PathContent struct {
	Path    string
	Content []byte
}

// readPathContent reads a single path into a PathContent.
func readPathContent(path string) (PathContent, error) {
	reader, err := readContent(path)
	if err != nil {
		return PathContent{}, fmt.Errorf("error reading content from %s: %w", path, err)
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		return PathContent{}, fmt.Errorf("failed to read %s content: %w", path, err)
	}
	return PathContent{Path: path, Content: data}, nil
}

func (pc PathContent) GetPath() string { return pc.Path }

// writeTo renders a single file with header, fenced content and footer.
func (pc PathContent) writeTo(sb *strings.Builder, linum bool) {
	sb.WriteString("\n### Start of ")
	sb.WriteString(pc.Path)
	sb.WriteString("\n```")
	sb.WriteString(languageFor(pc.Path))
	sb.WriteRune('\n')

	if linum {
		writeWithLineNumbers(sb, pc.Content)
	} else {
		sb.Write(pc.Content)
		if len(pc.Content) > 0 && pc.Content[len(pc.Content)-1] != '\n' {
			sb.WriteRune('\n')
		}
	}

	sb.WriteString("```\n> End of ")
	sb.WriteString(pc.Path)
	sb.WriteString("\n")
}

///////////////////////
// Utility functions //

// languageFor returns the markdown fence language for a path, defaulting to text.
func languageFor(path string) string {
	if isURL(path) {
		return "text"
	}
	if lang := highlight.LanguageMatcher().DetectLanguage(path).MDName(); lang != "" {
		return lang
	}
	return "text"
}

// writeCreatableSection lists writable paths that do not exist yet and can be created.
//
//revive:disable:line-length-limit
func writeCreatableSection(sb *strings.Builder, paths []string, first bool) {
	if !first {
		sb.WriteRune('\n')
	}
	sb.WriteString("## Creatable files\n\n")
	sb.WriteString("The following writable files do not exist yet, but can be created with a search/replace block if needed.\n")
	for _, path := range paths {
		sb.WriteString("- ")
		sb.WriteString(path)
		sb.WriteRune('\n')
	}
}

// writeWithLineNumbers writes content prefixed with `line: ` numbers.
func writeWithLineNumbers(sb *strings.Builder, content []byte) {
	line := 1
	for len(content) > 0 {
		var lineContent []byte
		if idx := bytes.IndexByte(content, '\n'); idx >= 0 {
			lineContent = content[:idx]
			content = content[idx+1:]
		} else {
			lineContent = content
			content = nil
		}
		lineContent = bytes.TrimSuffix(lineContent, []byte("\r"))
		sb.WriteString(strconv.Itoa(line))
		sb.WriteString(": ")
		sb.Write(lineContent)
		sb.WriteRune('\n')
		line++
	}
}
