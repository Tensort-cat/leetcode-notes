package main

import template "leetcode-notes/template/linked_list"

func reverseList1(head *template.ListNode) *template.ListNode { // 迭代法
	var prev *template.ListNode
	cur := head
	for cur != nil {
		next := cur.Next
		cur.Next = prev
		prev = cur
		cur = next
	}

	return prev
}

func reverseList2(head *template.ListNode) *template.ListNode { // 递归法
	if head == nil || head.Next == nil {
		return head
	}

	newHead := reverseList2(head.Next)
	head.Next.Next = head
	head.Next = nil

	return newHead
}

func main() {

}
