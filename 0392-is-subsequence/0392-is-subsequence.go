func isSubsequence(s string, t string) bool {
	pointer := 0
	if len(s) == 0 {
		return true
	}

	for i := 0; i < len(t); i++ {
		if t[i] == s[pointer] {
			pointer++
		}
		if pointer == len(s) {
			return true
		}
	}

	return false
}
