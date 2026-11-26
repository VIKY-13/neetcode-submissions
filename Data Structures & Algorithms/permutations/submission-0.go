func permute(nums []int) [][]int {
	res := make([][]int,0)
	path := make([]int,0)
	used := make([]bool, len(nums))

	var backtrack func(idx int)

	backtrack = func(idx int){
		if len(nums) == len(path){
			temp := make([]int, len(path))
			copy(temp, path)
			res = append(res, temp)
			return
		}

		if idx == len(nums){
			return
		}

		if !used[idx]{
			used[idx] = true
			path = append(path, nums[idx])

			backtrack(0)

			path = path[:len(path)-1]
			used[idx] = false
		}

		backtrack(idx+1)
	}

	backtrack(0)
	return res
}
