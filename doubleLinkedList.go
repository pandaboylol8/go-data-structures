package main

import "fmt"

type doubleNode struct{
    data int
    next *doubleNode
    previous *doubleNode
}

type doubleLinkedList struct{
    head *doubleNode
    length int
}

func (l *doubleLinkedList) prepend (n *doubleNode){
    second := l.head
    l.head = n
    l.head.next = second
    if second != nil {
        second.previous = l.head
    }
    l.length++
}

func (l doubleLinkedList) printDoubleLinkedList(){
    toPrint := l.head
    for toPrint != nil {
        fmt.Printf("%d ", toPrint.data)
        toPrint = toPrint.next
    }
    fmt.Printf("\n")
}

// func main() {
//     list := doubleLinkedList{}
//     doubleNode1 := &doubleNode{data:48}
//     doubleNode2 := &doubleNode{data:21}
//     doubleNode3 := &doubleNode{data:67}
//     list.prepend(doubleNode1)
//     list.prepend(doubleNode2)
//     list.prepend(doubleNode3)
//     list.printDoubleLinkedList()
// }