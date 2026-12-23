func isPalindrome(s string) bool {
	left, right := 0, len(s)-1

	for left <= right{
		leftChar := s[left]

		if leftChar >= 'A' && leftChar <= 'Z'{
			leftChar += 32
		}

		if (leftChar < 'a' || leftChar > 'z') && (leftChar < '0' || leftChar > '9'){
			left++
			continue
		}

		rightChar := s[right]

		if rightChar >= 'A' && rightChar <= 'Z'{
			rightChar += 32
		}

		if (rightChar < 'a' || rightChar > 'z') && (rightChar < '0' || rightChar > '9'){
			right--
			continue
		}

		if leftChar != rightChar{
			return false
		}

		left++
		right--
	}

	return true
}
