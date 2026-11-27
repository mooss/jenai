package workspace

import (
	"fmt"
	"slices"

	"github.com/mooss/bagend/go/obj/oset"
)

// Fileset handles the interaction with files and directories.
type Fileset struct {
	Readable    FileSection `yaml:"readable" json:"readable"`
	Writable    FileSection `yaml:"writable" json:"writable"`
	Above       bool        `yaml:"above,omitempty" json:"above,omitempty"`
	LineNumbers bool        `yaml:"linenumbers,omitempty" json:"linenumbers,omitempty"`

	resolved *resolvedCache
}

func (fs *Fileset) Empty() bool {
	return fs.Readable.Empty() && fs.Writable.Empty()
}

// Resolve expands files and dirs once and splits writable paths by existence.
func (fs *Fileset) Resolve() (ResolvedPaths, error) {
	if fs.resolved == nil {
		res, err := fs.resolveImpl()
		fs.resolved = &resolvedCache{res, err}
	}

	return fs.resolved.paths, fs.resolved.err
}

func (fs *Fileset) resolveImpl() (ResolvedPaths, error) {
	readable, err := fs.Readable.readablePaths()
	if err != nil {
		return ResolvedPaths{}, err
	}
	writable, creatable, err := fs.Writable.writablePaths()
	if err != nil {
		return ResolvedPaths{}, err
	}
	return ResolvedPaths{
		Readable:  readable,
		Writable:  writable,
		Creatable: creatable,
	}, nil
}

// Build builds a FileContext from the included paths.
func (fs *Fileset) Build() (FileContext, error) {
	var zero FileContext
	if fs.Empty() {
		return zero, nil
	}

	paths, err := fs.Resolve()
	if err != nil {
		return zero, fs.wrap(err)
	}

	dupes := oset.New(paths.Readable...).Intersect(slices.Values(paths.Editable()))
	if !dupes.Empty() {
		msg := "files %v were provided as both readable and writable"
		return zero, fs.wrap(fmt.Errorf(msg, slices.Sorted(dupes.Keys())))
	}

	readTitle := fs.Readable.titleOr("Additional context (files)")
	readable, err := newPathContentSection(readTitle, paths.Readable, fs.LineNumbers)
	if err != nil {
		return zero, fs.wrap(err)
	}

	writeTitle := fs.Writable.titleOr("Editable files")
	writable, err := newPathContentSection(writeTitle, paths.Writable, false)
	if err != nil {
		return zero, fs.wrap(err)
	}

	return FileContext{
		Readable:  readable,
		Writable:  writable,
		Creatable: paths.Creatable,
	}, nil
}

func (*Fileset) wrap(err error) error {
	return fmt.Errorf("failed to build file context: %w", err)
}
