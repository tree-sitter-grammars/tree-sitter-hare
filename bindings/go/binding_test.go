package tree_sitter_hare_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_hare "github.com/tree-sitter-grammars/tree-sitter-hare/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_hare.Language())
	if language == nil {
		t.Errorf("Error loading Hare grammar")
	}
}
