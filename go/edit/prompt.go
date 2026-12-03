package edit

import (
	"fmt"

	"github.com/mooss/jenai/go/config"
	"github.com/mooss/jenai/go/edit/searep"
	"github.com/mooss/jenai/go/prompts"
)

//nolint:revive
const editPromptText = `Edit the requested files according to the user's instructions.

Return only one or more search/replace blocks in the exact format below.
Do not include anything but those search/replace blocks.
Use only file paths from the ` + "`## Editable files`" + ` section.

FILE PATH
` + "```language" + `
%s
SEARCH CONTENT
%s
REPLACEMENT CONTENT
%s
` + "```" + `

For instance:

go/flag/parser.go
` + "```go" + `
%s
// Set is a set of elements of type T.
type Set[T comparable] map[T]struct{}
%s
// Set is an unordered set of unique elements of type T.
type Set[T comparable] map[T]struct{}
%s
` + "```" + `

The search content must match the file verbatim and appear exactly once.
Make the search content as short as possible while still making it unique, search content CANNOT appear twice.
Preserve the file's indentation and style.
The search content must be A FULL LINE, not the beginning, not the end, the whole line.
The replacement content is the exact text that will replace the search content.
Make sure to close the code block fence.`

func BuildPrompt(qry *config.Query, lib prompts.Library) (config.Prompt, error) {
	qry.Context.Readable.Title = "Read-only files"
	prompt, err := qry.BuildOneshotPrompt(lib)
	if err != nil {
		return config.Prompt{}, err
	}

	instructions := fmt.Sprintf(
		editPromptText,
		searep.SearchMarker, searep.SeparatorMarker, searep.ReplaceMarker,
		searep.SearchMarker, searep.SeparatorMarker, searep.ReplaceMarker,
	)
	prompt.Primary = instructions

	return prompt, nil
}
