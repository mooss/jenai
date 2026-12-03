// Package prompts implements prompt evaluation using Go templates.
package prompts

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"text/template"
)

// EvalContext provides the context for evaluating templates.
type EvalContext struct {
	Library
	PositionalArguments *[]string
	tmpl                *template.Template
}

func NewEvalContext(lib Library, args *[]string) *EvalContext {
	res := EvalContext{
		Library:             lib,
		PositionalArguments: args,
	}
	res.tmpl = template.New("prompt").Funcs(res.functions())

	return &res
}

// Interpolate runs the given prompt through the template engine and returns its interpolated value.
func Interpolate(prompt string, lib Library, args *[]string) (string, error) {
	return NewEvalContext(lib, args).execute(prompt, nil)
}

// Evaluate executes the requested prompt within the current context.
func (ctx *EvalContext) Evaluate(name string) (string, error) {
	content, err := ctx.RawPrompt(name)
	if err != nil {
		return "", lastError(err)
	}

	result, err := ctx.execute(content, nil)
	if err != nil {
		return "", lastError(err)
	}

	return result, nil
}

func lastError(err error) error {
	for err != nil {
		unwrapper, ok := err.(interface{ Unwrap() error })
		if !ok {
			return err
		}

		unwrapped := unwrapper.Unwrap()
		if unwrapped == nil {
			return err
		}
		err = unwrapped
	}

	return nil
}

func (ctx *EvalContext) functions() template.FuncMap {
	return template.FuncMap{
		"git":     gitCommand,
		"join":    joinStrings,
		"strings": stringsFlat,

		"insert": ctx.inserts,
		"sec2":   ctx.section2,

		"consume_args": ctx.consumeArgs,
	}
}

func (ctx *EvalContext) execute(content string, dot any) (string, error) {
	var err error
	ctx.tmpl, err = ctx.tmpl.Parse(content)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := ctx.tmpl.Execute(&buf, dot); err != nil {
		return "", err
	}

	return buf.String(), nil
}

////////////////////////
// Template functions //

// gitCommand executes a git command and returns its output.
func gitCommand(args ...any) (string, error) {
	strargs, err := stringsFlat(args...)
	if err != nil {
		return "", err
	}

	cmd := exec.CommandContext(context.Background(), "git", strargs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		errstr := err.Error() // Not wrapping the error to let lastError catch what is below.
		msg := "`git %s` failed: %s:\n%s"
		return "", fmt.Errorf(msg, strings.Join(strargs, " "), errstr, output)
	}

	if len(output) == 0 {
		return "", fmt.Errorf("`git %s` returned nothing", strings.Join(strargs, " "))
	}

	return string(output), nil
}

// joinStrings joins strings with a separator.
func joinStrings(sep string, elems []string) string {
	return strings.Join(elems, sep)
}

// stringsFlat recursively flattens nested slices of strings.
func stringsFlat(args ...any) ([]string, error) {
	var res []string

	for _, arg := range args {
		switch concrete := arg.(type) {
		case string:
			res = append(res, concrete)
		case []string:
			res = append(res, concrete...)
		case []any:
			flattened, err := stringsFlat(concrete...)
			if err != nil {
				return nil, err
			}

			res = append(res, flattened...)
		default:
			return nil, fmt.Errorf("cannot flatten %T to []string", arg)
		}
	}

	return res, nil
}

//////////////////////
// Template methods //

// consumeArgs consumes and returns the positional arguments.
// The goal is to avoid duplication so that when they are used inside a prompt, they are not
// additionally appended at the end.
func (ctx *EvalContext) consumeArgs() ([]string, error) {
	if len(*ctx.PositionalArguments) == 0 {
		return nil, errors.New("no positional arguments")
	}

	res := *ctx.PositionalArguments
	*ctx.PositionalArguments = nil
	return res, nil
}

// inserts returns the inserts template with the given name.
func (ctx *EvalContext) inserts(name string, args ...any) (string, error) {
	content, exists := ctx.Inserts[name]
	if !exists {
		return "", fmt.Errorf("unknown insert: %s", name)
	}

	return ctx.execute(content, args)
}

// section2 returns the section2 template with the given name and arguments.
func (ctx *EvalContext) section2(name string, args ...any) (string, error) {
	content, exists := ctx.Section2[name]
	if !exists {
		return "", fmt.Errorf("unknown section1: %s", name)
	}

	return ctx.execute(content, args)
}
