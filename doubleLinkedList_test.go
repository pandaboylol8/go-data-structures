package main

import "testing"

func testPrepend(t *testing.T) {
	list := doubleLinkedList{}
	doubleNode1 := &doubleNode{data:48}
	list.prepend(doubleNode1)


	if list.head.data != 48 {
		t.Errorf("got head %d; want 48", list.head.data)
	}
	if list.length != 1 {
		t.Errorf("got length %d; want 1", list.length)
	}
}