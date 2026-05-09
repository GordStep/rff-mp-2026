package main

import (
	"fmt"
)

/*
Связный список (LinkedListPhoneBook)

Узел представляется словарём: `{'name': 'Имя', 'phone': '123', 'next': None}.`

Функции:

def ll_insert(head, name, phone) — проходит до конца (или сразу добавляет в конец) и возвращает новую голову (если вставка в начало) или изменяет список по ссылке. Удобнее возвращать новую голову, если вставка может быть в начало.

def ll_find(head, name) — ищет узел, возвращает телефон или None.

def ll_delete(head, name) — удаляет узел, возвращает новую голову.

def ll_list_all(head) — собирает все записи в список и сортирует (сортировка вынесена отдельно).
*/

type LinkedList struct {
	name  string
	phone string

	next *LinkedList
}

func NewLinkedList(name, phone string) *LinkedList {
	return &LinkedList{
		name:  name,
		phone: phone,
		next:  nil,
	}
}

func (ll *LinkedList) ToString() string {
	return fmt.Sprintf("Имя: %s, Телефон: %s", ll.name, ll.phone)
}

func (ll *LinkedList) Len() int {

	if ll == nil {
		return 0
	}
	len := 0

	current := ll
	for current != nil {
		len++
		current = current.next
	}

	return len
}

func (ll *LinkedList) Insert(name, phone string) *LinkedList {
	newNode := NewLinkedList(name, phone)

	if ll == nil {
		return newNode
	}

	current := ll
	for current.next != nil {
		current = current.next
	}
	current.next = newNode
	return ll
}

func (ll *LinkedList) Search(targetName string) (string, bool) {
	current := ll

	for current != nil {
		if current.name == targetName {
			return current.phone, true
		}

		current = current.next
	}
	return "", false
}

func (ll *LinkedList) PrintAll() {
	current := ll
	index := 0

	for current != nil {
		fmt.Printf("[%d] %s\n", index, current.ToString())
		index++
		current = current.next
	}
}

func (ll *LinkedList) Delete(targetName string) (*LinkedList, bool) {

	if ll == nil {
		return nil, false
	}
	if ll.name == targetName {
		return ll.next, true
	}

	prev := ll
	current := ll.next

	for current != nil {
		if current.name == targetName {
			prev.next = current.next
		}
		prev = current
		current = current.next
	}

	return ll, false
}

func (ll *LinkedList) listAll() []LinkedList {
	current := ll

	listLL := make([]LinkedList, ll.Len())
	ind := 0
	for current != nil {
		listLL[ind] = *current
		ind++
		current = current.next
	}

	listLL = QSortElementsHT(listLL, 0, len(listLL)-1)
	return listLL
}
