import "strconv"

func compress(chars []byte) int {
	i := 0
	write := 0

	for i < len(chars) {
		count := 1

		for j := i + 1; j < len(chars); j++ {
			if chars[i] == chars[j] {
				count++
			} else {
				break
			}
		}

		chars[write] = chars[i]
		write++

		if count > 1 {
			countStr := strconv.Itoa(count)
			for k := 0; k < len(countStr); k++ {
				chars[write] = countStr[k]
				write++
			}
		}

		i += count
	}

	return write
}
