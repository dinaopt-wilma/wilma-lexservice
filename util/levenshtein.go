package util

func LevenshteinDistance(a, b string) int {
	ar, br := []rune(a), []rune(b)
	la, lb := len(ar), len(br)

	da := make([][]int, la+1)
	for i := range da {
		da[i] = make([]int, lb+1)
	}

	for i := 0; i <= la; i++ {
		da[i][0] = i
	}
	for j := 0; j <= lb; j++ {
		da[0][j] = j
	}

	for i, ra := range ar {
		for j, rb := range br {
			cost := 0
			if ra != rb {
				cost = 1
			}
			da[i+1][j+1] = m(
				da[i][j+1]+1,
				da[i+1][j]+1,
				da[i][j]+cost,
			)
		}
	}
	return da[la][lb]
}

func m(a, b, c int) int {
	if a < b && a < c {
		return a
	} else if b < c {
		return b
	}
	return c
}
