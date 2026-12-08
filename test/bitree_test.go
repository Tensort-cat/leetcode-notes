package test

import (
	template "leetcode-notes/template/bitree"
	"testing"
)

func TestCreateBiTree(t *testing.T) {
	tree := []int{1, 2, 3, 8, 5, -1, 9}
	root := template.CreateBiTree(tree)

	template.PreOrderTravel(root)
}
