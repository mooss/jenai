package session

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mooss/bagend/go/gitw"
	"github.com/mooss/jenai/go/config"
	"github.com/mooss/jenai/go/models"
	"github.com/mooss/jenai/go/utils"
	"gopkg.in/yaml.v3"
)

// OpenFile resolves a unique session path, creates its parent dir and opens it.
// It warns to stderr and returns nil when it cannot do so, callers must proceed nonetheless.
// The path is reserved atomically with O_CREATE|O_EXCL so concurrent invocations started within the
// same minute cannot resolve the same path.
func OpenFile() *utils.TeeFile {
	return openFileAt(time.Now())
}

func openFileAt(now time.Time) *utils.TeeFile {
	dir, err := sessionDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "can't determine session file (will proceed nonetheless): %s\n", err)
		return nil
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		fmt.Fprintf(os.Stderr, "can't create session dir (will proceed nonetheless): %s\n", err)
		return nil
	}

	stem := now.Format("2006-01-02_15h04m")
	candidate := filepath.Join(dir, stem+".md")
	for i := 1; ; i++ {
		f, err := os.OpenFile(candidate, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			// Reserve succeeded: this path is uniquely ours.
			// Let TeeFile own the path from here on.
			// Concurrent invocation will not claim it but will move on to the next .N suffix.
			return utils.OwnTeeFile(candidate, f)
		}
		if os.IsExist(err) {
			candidate = filepath.Join(dir, fmt.Sprintf("%s.%d.md", stem, i))
			continue
		}
		fmt.Fprintf(os.Stderr, "can't create session file (will proceed nonetheless): %s\n", err)
		return nil
	}
}

func sessionDir() (string, error) {
	if repo, err := gitw.New(context.Background()); err == nil {
		return filepath.Join(repo.Root(), ".jenai", "sessions"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".jenai", "sessions"), nil
}

// WriteHeader writes the session YAML prelude with full request metadata.
// It warns but never fails.
func WriteHeader(
	sessionFile *utils.TeeFile, qry *config.Query, prompt config.Prompt, spec models.Spec,
) {
	if !sessionFile.IsOpen() {
		return
	}

	header, err := mkHeader(qry, prompt, spec)
	if err != nil {
		fmt.Fprintf(os.Stderr, "can't build session header (will proceed nonetheless): %s\n", err)
		return
	}
	sessionFile.Write(header)
}

func mkHeader(qry *config.Query, prompt config.Prompt, spec models.Spec) (string, error) {
	metadata, err := utils.StructToMap(qry)
	if err != nil {
		return "", err
	}

	metadata["argv"] = os.Args
	metadata["date"] = time.Now().Format("2006-01-02")
	metadata["model"] = spec.QualifiedName()
	metadata["prompt"] = prompt.Static()
	metadata["stdin"] = prompt.Stdin
	metadata["files"] = prompt.Context.AsMap()
	delete(metadata, "positional") // Noise that should be present in `prompt` anyway.

	yamlmeta, err := yaml.Marshal(metadata)
	if err != nil {
		return "", err
	}

	return strings.Join([]string{"---", string(yamlmeta) + "---\n"}, "\n") + "\n", nil
}
