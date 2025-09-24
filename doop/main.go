package main

import (
	"os"
)

// parseInt parses string s to int.
// Returns value and true if valid, or 0 and false if invalid.
func parseInt(s string) (int, bool) {
	if len(s) == 0 {
		return 0, false
	}

	sign := 1
	start := 0

	if s[0] == '-' {
		sign = -1
		start = 1
	} else if s[0] == '+' {
		start = 1
	}

	if start == len(s) { // only '+' or '-' sign
		return 0, false
	}

	var num int
	for i := start; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false // invalid character
		}

		digit := int(c - '0')

		if num > (1<<31-1-digit)/10 {
			return 0, false // overflow
		}

		num = num*10 + digit
	}

	return num * sign, true
}

func main() {
	if len(os.Args) != 4 {
		return
	}

	a, ok1 := parseInt(os.Args[1])
	op := os.Args[2]
	b, ok2 := parseInt(os.Args[3])

	if !ok1 || !ok2 {
		return
	}

	var res int
	if op == "+" {
		res = a + b
	} else if op == "-" {
		res = a - b
	} else if op == "*" {
		res = a * b
	} else if op == "/" {
		if b == 0 {
			os.Stdout.WriteString("No division by 0\n")
			return
		}
		res = a / b
	} else if op == "%" {
		if b == 0 {
			os.Stdout.WriteString("No Modulus by 0\n")
			return
		}
		res = a % b
	} else {
		return
	}

	printInt(res)
	os.Stdout.Write([]byte{'\n'})
}

// printInt prints an int to stdout without using strconv or fmt.
func printInt(n int) {
	var buf [12]byte // enough for int32 with sign
	i := len(buf)

	neg := false
	if n < 0 {
		neg = true
		n = -n
	}

	if n == 0 {
		os.Stdout.Write([]byte{'0'})
		return
	}

	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}

	if neg {
		i--
		buf[i] = '-'
	}

	os.Stdout.Write(buf[i:])
}
