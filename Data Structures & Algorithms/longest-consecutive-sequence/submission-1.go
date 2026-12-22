func longestConsecutive(nums []int) int {
	hash := make(map[int]struct{})
	for _, num := range nums{
		hash[num] = struct{}{}
	}

	maxConsecutiveCount := 0
	for key := range hash{
		delete(hash, key)
		consecutive := 1
		right, left := key, key

		for	{
			right++
			if _,exists := hash[right]; exists{
				consecutive++
				delete(hash, right)
			}else{
				break
			}
		}

		for	{
			left--
			if _,exists := hash[left]; exists{
				consecutive++
				delete(hash, left)
			}else{
				break
			}
		}

		if consecutive > maxConsecutiveCount{
			maxConsecutiveCount = consecutive
		}
	}

	return maxConsecutiveCount
}
