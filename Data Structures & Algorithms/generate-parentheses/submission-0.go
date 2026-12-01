func generateParenthesis(n int) []string {
	var res []string
	var path string

	var backtrack func(open, close int)

	backtrack = func(open, close int){
		if len(path) == 2*n{
			res = append(res, path)
			return
		}

		if open < n{
			path += "("
			backtrack(open+1, close)
			path = path[:len(path) - 1]
		}

		if close < open{
			path += ")"
			backtrack(open, close+1)
			path = path[:len(path) - 1]
		}
	}

	backtrack(0,0)
	return res
}
