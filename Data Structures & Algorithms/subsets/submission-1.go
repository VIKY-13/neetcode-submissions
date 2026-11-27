func subsets(nums []int) [][]int {
	res := make([][]int, 0)
	path := make([]int, 0)

	var backtrack func(idx int)

	backtrack = func(idx int){
		if idx == len(nums){
			return
		}

		path = append(path, nums[idx])

		backtrack(idx+1)

		temp := make([]int, len(path))
		copy(temp, path)
		res = append(res, temp)

		path = path[:len(path)-1]
		backtrack(idx+1)
	}

	backtrack(0)
	res = append(res, []int{})
	return res
}
