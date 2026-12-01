package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)
	nums := []int{}
	for i := 0; i < n; i++ {
		var x int
		fmt.Scan(&x)
		nums = append(nums, x)
	}
	fmt.Println(nums)

	max := nums[0]
	min := nums[0]
	for _, v := range nums {
		if v > max {
			max = v
		}
		if v < min {
			min = v
		}
	}
	fmt.Println("Largest:", max)
	fmt.Println("Smallest:", min)

	count := map[int]int{}
	for _, v := range nums {
		count[v]++
	}
	for k, v := range count {
		fmt.Println(k, v)
	}

	var i int
	fmt.Scan(&i)

	newNums := []int{}
	for j := 0; j < len(nums); j++ {
		if j != i {
			newNums = append(newNums, nums[j])
		}
	}
	fmt.Println(newNums)
}
