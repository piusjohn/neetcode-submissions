var vowel []string
func reverseVowels(s string) string {
 var vowel []string
	word := strings.Split(s, "")
	//fmt.Println(word)
	for i := len(s) - 1; i >= 0; i-- {
		if strings.ContainsAny(string(s[i]), "aeiouAEIOU") {
			vowel = append(vowel, string(s[i]))
		}
	}
	//fmt.Println(vowel)
	n := 0
	for i := 0; i < len(word); i++ {

		if strings.ContainsAny((word[i]), "aeiouAEIOU") {

			word[i] = vowel[n]
			n += 1

		}
	}
    return (strings.Join(word, ""))
}