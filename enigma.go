package piscine

func Enigma(a ***int, b *int, c *******int, d ****int) {
	// Store original values in temporary variables
	tempA := ***a     // value pointed by a
	tempB := *b       // value pointed by b
	tempC := *******c // value pointed by c
	tempD := ****d    // value pointed by d

	// Perform the swaps
	*******c = tempA // a -> c
	****d = tempC    // c -> d
	*b = tempD       // d -> b
	***a = tempB     // b -> a
}
