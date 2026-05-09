package main

func QSortElementsHT(arr []LinkedList, l, r int) []LinkedList {
	if l < r {
		s := Partition_Hoa(arr, l, r)
		arr = QSortElementsHT(arr, l, s)
		arr = QSortElementsHT(arr, s+1, r)
	}
	return arr
}

func Partition_Hoa(arr []LinkedList, l, r int) int {
	p := arr[(l+r)/2].name
	i := l - 1
	j := r + 1

	for {
		for {
			i++
			if arr[i].name >= p {
				break
			}
		}
		for {
			j--
			if arr[j].name <= p {
				break
			}
		}

		if i >= j {
			return j
		}

		arr[i], arr[j] = arr[j], arr[i]
	}
}
