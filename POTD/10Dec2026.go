func arrayChange(nums []int, operations [][]int) []int {
	n := len(nums)
	pos := make(map[int]int, n)
	for i := 0; i < n; i++ {
		pos[nums[i]] = i
	}

	for _, op := range operations {
		x, y := op[0], op[1]
		index := pos[x]
		nums[index] = y
		delete(pos, x)
		pos[y] = index
	}

	return nums
}
