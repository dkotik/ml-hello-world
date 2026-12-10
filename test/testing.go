package test

import (
	"fmt"

	"github.com/moverest/mnist"
)

func dumpImage(image *mnist.Image) {
	for i := range 28 {
		line := [28]byte{}
		for j := range 28 {
			if image[i*28+j] > 127 {
				line[j] = '*'
			} else {
				line[j] = ' '
			}
		}
		fmt.Printf("%s\n", line[:])
	}
}
