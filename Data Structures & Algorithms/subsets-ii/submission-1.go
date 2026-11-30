import "slices"

func subsetsWithDup(nums []int) [][]int {
	slices.Sort(nums)

	res := make([][]int, 0)
	path := make([]int, 0)

	var backtrack func(idx int)

	backtrack = func(idx int){
		if idx == len(nums){
			return
		}

		path = append(path, nums[idx])

		temp := make([]int, len(path))
		copy(temp, path)
		res = append(res, temp)

		backtrack(idx+1)

		nextIdx := idx+1
		for nextIdx < len(nums) && nums[nextIdx] == nums[idx]{
			nextIdx++
		}

		path = path[:len(path)-1]
		backtrack(nextIdx)
	}

	res = append(res, []int{})
	backtrack(0)
	return res
}
