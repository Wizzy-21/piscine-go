package main

func Enigma(a ***int, b *int, c *******int, d ****int) {
	// Store the current values first
	va := ***a
	vb := *b
	vc := *******c
	vd := ****d

	// Perform the "moves" according to the rules
	*******c = va // a -> c
	****d = vc    // c -> d
	*b = vd       // d -> b
	***a = vb     // b -> a
}
