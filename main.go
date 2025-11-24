package main
// Assignment A2 - Cube Side Length
// Calculates the side length of a cube from a volume.

import (
	"fmt"
	"math"
)

func main() {
	// volume in mm³
	volume := 1000.0

	// cube root
	side := math.Cbrt(volume)

	// output
	fmt.Printf("The length and width and height of a cube with a volume of %.0f mm³ is %.0f mm.\n", volume, side)
}
