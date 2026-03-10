package main

func longestCommonPrefix(strs []string) string {
	result := ""

	for i := range len(strs[0]) {
		for _, s := range strs {
			if i == len(s) || s[i] != strs[0][i] {
				return result
			}
		}
		result = string(strs[0][:i+1])
	}

	return result
}
