package template

import "fmt"

func TravelLinkedList(head *ListNode) {
	p := head
	for p != nil {
		fmt.Println(p.Val)
		p = p.Next
	}
}
