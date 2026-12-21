func productExceptSelf(nums []int) []int {
	// lm = [1,1,2,6]
	// nums[i-1] * lm[i-1]
// 1[1,2,3,4]

// [1,1,2,6]1
// nums[i+1] * lm[i]

	res := make([]int,len(nums))
	res[0] = 1

	for i:=1; i < len(nums); i++{
		res[i] = nums[i-1]* res[i-1]
	}

	postFix := 1

	for i:=len(nums)-1; i >= 0; i--{
		res[i] = res[i] * postFix
		postFix *= nums[i]
	}

	return res
}
