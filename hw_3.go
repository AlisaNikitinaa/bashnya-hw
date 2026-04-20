package main

import "fmt"

type Stack struct {
	elements []int
}

func (stack *Stack) Push(elem int) {
	stack.elements = append(stack.elements, elem)
}

func (stack *Stack) Pop() (int, bool) {
	if stack.IsEmpty() {
		return 0, false
	}
	lindx := len(stack.elements) - 1
	elem := stack.elements[lindx]
	stack.elements = stack.elements[:lindx]
	return elem, true
}

func (stack *Stack) IsEmpty() bool {
	if len(stack.elements) == 0 {
		return true
	} else {
		return false
	}
}

func (stack *Stack) Size() int {
	length := len(stack.elements)
	return length
}

func (stack *Stack) Clear() {
	stack.elements = []int{}
}

type Deque struct {
	elements []int
}

func (deque *Deque) PushFront(elem int) {
	deque.elements = append([]int{elem}, deque.elements...)
}

func (deque *Deque) PushBack(elem int) {
	deque.elements = append(deque.elements, elem)
}

func (deque *Deque) PopFront() (int, bool) {
	if deque.IsEmpty() {
		return 0, false
	}

	elem := deque.elements[0]
	deque.elements = deque.elements[1:]
	return elem, true
}

func (deque *Deque) PopBack() (int, bool) {
	if deque.IsEmpty() {
		return 0, false
	}
	lindx := len(deque.elements) - 1
	elem := deque.elements[lindx]
	deque.elements = deque.elements[:lindx]
	return elem, true
}

func (deque *Deque) IsEmpty() bool {
	if len(deque.elements) == 0 {
		return true
	} else {
		return false
	}
}

func (deque *Deque) Size() int {
	length := len(deque.elements)
	return length
}

func (deque *Deque) Clear() {
	deque.elements = []int{}
}

func main() {
	fmt.Println("СТЭК:")
	stack := Stack{}
	stack.Push(21)
	stack.Push(19)
	stack.Push(59)
	fmt.Println("Размер стэка в данный момент:", stack.Size()) //3
	if elem, isempty := stack.Pop(); isempty {
		fmt.Println("Удалили из стэка:", elem) // 59
	}
	if stack.IsEmpty() {
		fmt.Println("Стэк пуст")
	} else {
		fmt.Println("В стэке есть элементы")
	}

	stack.Clear()
	if stack.IsEmpty() {
		fmt.Println("Стэк пуст")
	} else {
		fmt.Println("В стэке есть элементы")
	}

	fmt.Println("ДВУСТОРОННЯЯ ОЧЕРЕДЬ:")

	deque := Deque{}
	deque.PushFront(1)
	deque.PushBack(99)
	deque.PushFront(2)
	deque.PushBack(98)
	fmt.Println("Размер дека в данный момент:", deque.Size()) //4
	if first_elem, isempty := deque.PopFront(); isempty {
		fmt.Printf("Первый элемент в деке сейчас: %d\n", first_elem)
	}
	if last_elem, isempty := deque.PopBack(); isempty {
		fmt.Printf("Последний элемент в деке сейчас: %d\n", last_elem)
	}

	if first_elem, isempty := deque.PopFront(); isempty {
		fmt.Printf("Первый элемент в деке сейчас: %d\n", first_elem)
	}
	fmt.Println("Размер дека в данный момент:", deque.Size())

	if last_elem, isempty := deque.PopBack(); isempty {
		fmt.Printf("Последний элемент в деке сейчас: %d\n", last_elem)
	}
	fmt.Println("Размер дека в данный момент:", deque.Size())

	if deque.IsEmpty() {
		fmt.Println("Дек пуст")
	} else {
		fmt.Println("В деке есть элементы")
		fmt.Println("Размер дека в данный момент:", deque.Size())
	}

	deque.Clear()
	if deque.IsEmpty() {
		fmt.Println("Дек пуст")
	} else {
		fmt.Println("В деке есть элементы")
		fmt.Println("Размер дека в данный момент:", deque.Size())
	}

}
