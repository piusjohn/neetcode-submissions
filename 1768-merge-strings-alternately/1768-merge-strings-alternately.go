func mergeAlternately(word1 string, word2 string) string {
    var str strings.Builder
    for i := 0; i < max(len(word1), len(word2)); i++{
        if i < len(word1){
            str.WriteString(string(word1[i]))
        }
        if i < len(word2){
            str.WriteString(string(word2[i]))
        }
       
    }
        
    return str.String()
}