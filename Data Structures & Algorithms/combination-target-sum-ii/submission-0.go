import "slices"

func combinationSum2(candidates []int, target int) [][]int {
	res := make([][]int,0)

	path := make([]int,0)

	slices.Sort(candidates)

	var backtrack func(idx, sum int)

	backtrack = func(idx, currSum int){
		if currSum == target{
			temp := make([]int, len(path))
			copy(temp, path)
			res = append(res, temp)
			return
		}

		if idx == len(candidates) || currSum > target{
			return
		}

		path = append(path, candidates[idx])
		backtrack(idx+1, currSum + candidates[idx])

		path = path[:len(path)-1]

		nextIdx := idx+1
		for nextIdx < len(candidates) && candidates[nextIdx] == candidates[idx]{
			nextIdx++
		}

		backtrack(nextIdx, currSum)
	}

	backtrack(0,0)
	return res
}
