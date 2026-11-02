package main

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func recoverTree(root *TreeNode) {
	var orderL, orderR func(*TreeNode, *TreeNode) bool
	orderL = func(child, father *TreeNode) bool {
		if child == nil {
			return false
		}
		if child.Val > father.Val {
			child.Val, father.Val = father.Val, child.Val
			return true
		}

		return orderL(child.Left, father) && orderL(child.Right, father)
	}

	orderR = func(child, father *TreeNode) bool {
		if child == nil {
			return false
		}
		if child.Val < father.Val {
			child.Val, father.Val = father.Val, child.Val
			return true
		}

		return orderR(child.Left, father) && orderR(child.Right, father)
	}

	var order func(*TreeNode)
	order = func(node *TreeNode) {
		if node != nil {
			if orderL(node.Left, node) {
				return
			}
			if orderR(node.Right, node) {
				return
			}

			order(node.Left)
			order(node.Right)
		}
	}

	order(root)
}
