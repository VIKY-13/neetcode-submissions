func groupAnagrams(strs []string) [][]string {
	groups := make(map[[26]int][]string)

	for _, str := range strs{
		var count [26]int
		for _, l := range str {
			val := l - 'a'
			count[val]++
		}

		groups[count] = append(groups[count], str)
	}

	var res [][]string
	for _, group := range groups{
		res = append(res, group)
	}

	return res
}
