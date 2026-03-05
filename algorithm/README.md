# Algorithm 算法目录

本目录包含常用的算法实现，使用 Go 语言编写。

## 目录结构

```
algorithm/
├── README.md                      # 本文件
├── binary_insertion_sort.go       # 二分插入排序
└── binary_insertion_sort_test.go  # 测试文件
```

## 算法列表

### 1. 二分插入排序 (Binary Insertion Sort)

- **文件**: `binary_insertion_sort.go`
- **时间复杂度**: O(n²)
- **空间复杂度**: O(1)
- **稳定性**: 稳定

特点：
- 使用二分查找优化插入位置的查找
- 比较次数从 O(n) 降低到 O(log n)
- 移动次数不变，仍为 O(n)
- 适合数据量较小或基本有序的场景

#### 使用方法

```go
package main

import (
    "fmt"
    "github.com/wittam/test/algorithm"
)

func main() {
    arr := []int{64, 34, 25, 12, 22, 11, 90}
    sorted := algorithm.BinaryInsertionSort(arr)
    fmt.Println(sorted) // [11 12 22 25 34 64 90]
}
```

#### 泛型版本（Go 1.18+）

```go
arr := []int{64, 34, 25, 12, 22, 11, 90}
sorted := algorithm.BinaryInsertionSortGeneric(arr, func(a, b int) bool {
    return a < b
})
```

#### 运行测试

```bash
go test -v ./algorithm/...
go test -bench=. ./algorithm/...
```

## 许可证

MIT
