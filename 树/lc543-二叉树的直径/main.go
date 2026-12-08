package main

import template "leetcode-notes/template/bitree"

func diameterOfBinaryTree(root *template.TreeNode) int {
	res := 0

	var dfs func(*template.TreeNode) int
	dfs = func(node *template.TreeNode) int {
		if node == nil {
			return 0
		}

		l := dfs(node.Left)
		r := dfs(root.Right)
		res = max(res, l+r)

		return max(l, r) + 1
	}

	dfs(root)
	return res
}
