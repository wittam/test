package algorithm

// BinaryInsertionSort 二分插入排序
// 时间复杂度: O(n²)，最坏情况和最好情况都是 O(n²)
// 空间复杂度: O(1)
// 稳定性: 稳定
// 适用场景: 数据量较小，或基本有序的数据
func BinaryInsertionSort(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}

	// 从第二个元素开始，因为第一个元素已经是有序的
	for i := 1; i < len(arr); i++ {
		key := arr[i]
		
		// 在已排序部分 [0, i-1] 中使用二分查找找到插入位置
		left, right := 0, i-1
		for left <= right {
			mid := left + (right-left)/2
			if arr[mid] > key {
				right = mid - 1
			} else {
				left = mid + 1
			}
		}
		
		// 将 [left, i-1] 的元素后移一位
		for j := i - 1; j >= left; j-- {
			arr[j+1] = arr[j]
		}
		
		// 插入元素
		arr[left] = key
	}
	
	return arr
}

// BinaryInsertionSortGeneric 泛型版本的二分插入排序（Go 1.18+）
func BinaryInsertionSortGeneric[T any](arr []T, less func(a, b T) bool) []T {
	if len(arr) <= 1 {
		return arr
	}

	for i := 1; i < len(arr); i++ {
		key := arr[i]
		
		// 二分查找插入位置
		left, right := 0, i-1
		for left <= right {
			mid := left + (right-left)/2
			if less(key, arr[mid]) {
				right = mid - 1
			} else {
				left = mid + 1
			}
		}
		
		// 后移元素
		for j := i - 1; j >= left; j-- {
			arr[j+1] = arr[j]
		}
		
		arr[left] = key
	}
	
	return arr
}
