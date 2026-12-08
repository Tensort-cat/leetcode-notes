package template

func HeadInsert(nums []int) *ListNode { // 头插法
	head := new(ListNode)
	for _, num := range nums {
		newNode := &ListNode{Val: num}
		newNode.Next = head.Next
		head.Next = newNode
	}

	return head.Next
}

func TailInsert(nums []int) *ListNode {
	head := new(ListNode)
	p := head
	for _, num := range nums {
		newNode := &ListNode{Val: num}
		p.Next = newNode
		p = p.Next
	}

	return head.Next
}
