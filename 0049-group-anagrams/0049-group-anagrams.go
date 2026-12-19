func groupAnagrams(strs []string) [][]string {
	anagramsGroup := make(map[[26]int][]string)

	for _, str := range strs {
		var count [26]int
		for i := 0; i < len(str); i++ {
			count[str[i]-'a']++
		}
		anagramsGroup[count] = append(anagramsGroup[count], str)
	}

	result := make([][]string, 0, len(anagramsGroup))
	for _, group := range anagramsGroup {
		result = append(result, group)
	}

	return result
}
