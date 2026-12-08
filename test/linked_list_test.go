package test

import (
	template "leetcode-notes/template/linked_list"
	"testing"
)

func TestMain(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5}
	head1 := template.HeadInsert(nums)
	head2 := template.TailInsert(nums)

	template.TravelLinkedList(head1)
	t.Log("====================================================")
	template.TravelLinkedList(head2)

	reservedHead := template.ReverseLinkedList(head2)
	t.Log("====================================================")
	template.TravelLinkedList(reservedHead)
}
