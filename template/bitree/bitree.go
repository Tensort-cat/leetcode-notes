package template

import "fmt"

type TreeNode struct {
	Val         int
	Left, Right *TreeNode
}

func PreOrderTravel(root *TreeNode) {
	if root != nil {
		fmt.Println(root.Val)
		PreOrderTravel(root.Left)
		PreOrderTravel(root.Right)
	}
}

func InOrderTravel(root *TreeNode) {
	if root != nil {
		InOrderTravel(root.Left)
		fmt.Println(root.Val)
		InOrderTravel(root.Right)
	}
}

func BackOrderTravel(root *TreeNode) {
	if root != nil {
		BackOrderTravel(root.Left)
		BackOrderTravel(root.Right)
		fmt.Println(root.Val)
	}
}

func CreateBiTree(nums []int) *TreeNode {
	if len(nums) == 0 {
		return nil
	}

	hmap := make(map[int]*TreeNode)
	for i, num := range nums {
		node, exists := hmap[num]
		if !exists {
			hmap[num] = &TreeNode{Val: num}
			node = hmap[num]
		}

		lIdx, rIdx := i*2+1, i*2+2
		if lIdx < len(nums) && nums[lIdx] != -1 {
			l := &TreeNode{Val: nums[lIdx]}
			hmap[nums[lIdx]] = l
			node.Left = l
		}
		if rIdx < len(nums) && nums[rIdx] != -1 {
			r := &TreeNode{Val: nums[rIdx]}
			hmap[nums[rIdx]] = r
			node.Right = r
		}
	}

	return hmap[nums[0]]
}
