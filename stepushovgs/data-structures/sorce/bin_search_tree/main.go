package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
)

const (
	countNumbers = 64
)

func pressEnterToContinue() {
	fmt.Print("Нажмите Enter для продолжения...")
	bufio.NewReader(os.Stdin).ReadBytes('\n')
}

// isInArr проверяет, содержится ли target в срезе arr[:len]
func isInArr(arr []int, length int, target int) bool {
	for i := 0; i < length; i++ {
		if arr[i] == target {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println("hello world!")

	var head *BinSearchTree = nil

	arr := make([]int, countNumbers)

	var temp int
	for i := 0; i < countNumbers; i++ {
		// Генерируем уникальное случайное число
		for {
			temp = rand.Intn(100) // 0 до 99
			if !isInArr(arr, i, temp) {
				break
			}
		}

		arr[i] = temp

		nameStr := fmt.Sprintf("name_%02d", temp)
		phoneStr := fmt.Sprintf("phone_%02d", temp)

		head = head.Insert(nameStr, phoneStr)
		fmt.Printf("%d ", arr[i])
	}

	fmt.Printf("\n\nКоличество узлов: %d\n", head.Len())

	pressEnterToContinue()

	fmt.Println("\ninorder traversal:")
	head.BstInorderTraversal()

	tarName := "name_44"

	fmt.Printf("\nПоиск '%s' перед удалением: ", tarName)
	if found, ok := head.Search(tarName); ok {
		fmt.Printf("Найден: %s\n", found)
	} else {
		fmt.Printf("НЕ найден!\n")
	}

	fmt.Printf("\nУдаляем элемент с значением %s:\n", tarName)

	head = head.Delete(tarName)

	fmt.Printf("\nКоличество узлов после удаления: %d\n", countNodes(head))

	fmt.Printf("Поиск '%s' после удаления: ", tarName)
	if found, ok := head.Search(tarName); ok {
		fmt.Printf("ОШИБКА! Все еще существует: %s\n", found)
	} else {
		fmt.Printf("Успешно удален\n")
	}

	fmt.Println("\ninorder traversal after delete:")
	head.BstInorderTraversal()
}

func countNodes(root *BinSearchTree) int {
	if root == nil {
		return 0
	}
	return 1 + countNodes(root.left) + countNodes(root.right)
}
