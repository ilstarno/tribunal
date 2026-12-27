// Project: Tribunal contributors
// Author: Indrit Zeqiri

package syntaxtree

import (
	"context"
	"errors"
	"io"
	"sync/atomic"
	"unicode/utf8"

	"github.com/ilstarno/tribunal/internal/document"
	gts "github.com/odvcencio/gotreesitter"
)

const (
	maxDepth    = 256
	maxNodes    = 32768
	parseNodes  = 65536
	parseWork   = 1_000_000
	parseTime   = 2_000_000
	parseMemory = 32 << 20
)

var (
	ErrInput  = errors.New("invalid or oversized syntax input")
	ErrParse  = errors.New("syntax parser did not return a complete tree")
	ErrBudget = errors.New("syntax tree exceeds limits")
)

func Load(ctx context.Context, language *gts.Language, in io.Reader) (Tree, error) {
	if err := ctx.Err(); err != nil {
		return Tree{}, err
	}
	if language == nil {
		return Tree{}, ErrParse
	}
	source, err := io.ReadAll(io.LimitReader(in, document.MaxBytes+1))
	if err != nil {
		return Tree{}, err
	}
	if len(source) > document.MaxBytes || !utf8.Valid(source) {
		return Tree{}, ErrInput
	}
	return parse(ctx, language, source)
}

func parse(ctx context.Context, language *gts.Language, source []byte) (Tree, error) {
	if err := ctx.Err(); err != nil {
		return Tree{}, err
	}
	parser := gts.NewParser(language)
	parser.SetTimeoutMicros(parseTime)
	parser.SetMemoryBudgetBytes(parseMemory)
	parser.SetParseWorkLimits(gts.ParseWorkLimits{IterationLimit: parseWork, NodeLimit: parseNodes})
	var cancelled uint32
	parser.SetCancellationFlag(&cancelled)
	stop := context.AfterFunc(ctx, func() { atomic.StoreUint32(&cancelled, 1) })
	defer stop()
	tree, err := parser.ParseStrict(source)
	if tree != nil {
		defer tree.Release()
	}
	if err := ctx.Err(); err != nil {
		return Tree{}, err
	}
	if err != nil || tree == nil || tree.ParseStoppedEarly() || tree.RetryStopReason() != gts.ParseStopNone {
		return Tree{}, ErrParse
	}
	root := tree.RootNode()
	if root == nil {
		return Tree{}, ErrParse
	}
	builder := treeBuilder{grammar: language, size: uint32(len(source)), tree: Tree{recovered: root.HasError()}}
	if err := builder.append(ctx, root, NoParent, ""); err != nil {
		return Tree{}, err
	}
	if err := ctx.Err(); err != nil {
		return Tree{}, err
	}
	return builder.tree, nil
}
