func topKFrequent(nums []int, k int) []int {
	freqMap := make(map[int]int)

	for _, num := range nums{
		freqMap[num]++
	}

	freqTable := make([][]int, len(nums)+1)
	for num, freq := range freqMap{
		freqTable[freq] = append(freqTable[freq],num)
	}

	var res []int
	for row := len(freqTable)-1; row >= 0; row--{
		for col := len(freqTable[row])-1; col >=0; col--{
			res = append(res, freqTable[row][col])

			if len(res) == k{
				return res
			}
		}
	}

	return res
}
