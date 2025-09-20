// Empty file
package piscine 

func Split(s, sep string) []string {
	var result []string
	sepLen := len(sep)
	start := 0

	for i := 0; i <= len(s)-sepLen; i++ {
		if s[i:i+sepLen] == sep {
			result = append(result, s[start:i])
			start = i + sepLen
			i = start - 1 // adjust because loop will increment i
		}
	}
	// Add the last segment
	result = append(result, s[start:])
	return result
}