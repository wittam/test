package algorithm

import (
	"reflect"
	"testing"
)

func TestBinaryInsertionSort(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "空数组",
			input:    []int{},
			expected: []int{},
		},
		{
			name:     "单个元素",
			input:    []int{5},
			expected: []int{5},
		},
		{
			name:     "已排序数组",
			input:    []int{1, 2, 3, 4, 5},
			expected: []int{1, 2, 3, 4, 5},
		},
		{
			name:     "逆序数组",
			input:    []int{5, 4, 3, 2, 1},
			expected: []int{1, 2, 3, 4, 5},
		},
		{
			name:     "随机数组",
			input:    []int{64, 34, 25, 12, 22, 11, 90},
			expected: []int{11, 12, 22, 25, 34, 64, 90},
		},
		{
			name:     "包含重复元素",
			input:    []int{3, 1, 4, 1, 5, 9, 2, 6, 5},
			expected: []int{1, 1, 2, 3, 4, 5, 5, 6, 9},
		},
		{
			name:     "负数数组",
			input:    []int{-5, 2, -8, 0, 3, -1},
			expected: []int{-8, -5, -1, 0, 2, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 复制输入数组，避免修改原始数据
			input := make([]int, len(tt.input))
			copy(input, tt.input)
			
			result := BinaryInsertionSort(input)
			
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("BinaryInsertionSort() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestBinaryInsertionSortGeneric(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "泛型版本-随机数组",
			input:    []int{64, 34, 25, 12, 22, 11, 90},
			expected: []int{11, 12, 22, 25, 34, 64, 90},
		},
		{
			name:     "泛型版本-逆序数组",
			input:    []int{5, 4, 3, 2, 1},
			expected: []int{1, 2, 3, 4, 5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := make([]int, len(tt.input))
			copy(input, tt.input)
			
			result := BinaryInsertionSortGeneric(input, func(a, b int) bool {
				return a < b
			})
			
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("BinaryInsertionSortGeneric() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func BenchmarkBinaryInsertionSort(b *testing.B) {
	arr := []int{64, 34, 25, 12, 22, 11, 90, 50, 30, 20, 80, 70, 60, 40, 10}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		input := make([]int, len(arr))
		copy(input, arr)
		BinaryInsertionSort(input)
	}
}

func BenchmarkBinaryInsertionSortGeneric(b *testing.B) {
	arr := []int{64, 34, 25, 12, 22, 11, 90, 50, 30, 20, 80, 70, 60, 40, 10}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		input := make([]int, len(arr))
		copy(input, arr)
		BinaryInsertionSortGeneric(input, func(a, b int) bool {
			return a < b
		})
	}
}
