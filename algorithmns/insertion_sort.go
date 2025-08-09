package algorithmns

func Insertion_sort(s []string) []string {
	n := len(s)

	for i := 1; i < n; i++ {
		j := i
		for j > 0 && s[j] < s[j-1] {
			s[j], s[j-1] = s[j-1], s[j]
			j--
		}
	}

	return s
}
