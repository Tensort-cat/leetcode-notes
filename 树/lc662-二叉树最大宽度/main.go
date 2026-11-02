package main

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func widthOfBinaryTree(root *TreeNode) int {
	type pair struct {
		node *TreeNode
		num  int
	}

	res := 1
	queue := []pair{{root, 1}}
	for len(queue) > 0 {
		res = max(res, queue[len(queue)-1].num-queue[0].num+1)
		tmp := []pair{}
		for _, p := range queue {
			if p.node.Left != nil {
				tmp = append(tmp, pair{p.node.Left, p.num * 2})
			}
			if p.node.Right != nil {
				tmp = append(tmp, pair{p.node.Right, p.num*2 + 1})
			}
		}
		queue = tmp
	}

	return res
}
