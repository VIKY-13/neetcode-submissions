func permute(nums []int) [][]int {
	res := make([][]int,0)
	path := make([]int,0)
	used := make([]bool, len(nums))

	var backtrack func()

	backtrack = func(){
		if len(nums) == len(path){
			temp := make([]int, len(path))
			copy(temp, path)
			res = append(res, temp)
			return
		}

		for i:=0; i< len(nums); i++{
			if used[i]{
				continue
			}

			path = append(path, nums[i])
			used[i] = true

			backtrack()

			path = path[:len(path)-1]
			used[i] = false
		}
	}

	backtrack()
	return res
}
