package z01

func Strlen(s string) int {
	c := 0
	for range s {
		c++
	}
	return len(s)

}
