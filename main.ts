// Assignment A2 - Cube Side Length
// Calculates the side length of a cube given a volume.

// volume in mm³
const volume: number = 1000;

// cube root
const side: number = Math.cbrt(volume);

// output
console.log(
  `The length and width and height of a cube with a volume of ${volume} mm³ is ${side} mm.`
);
