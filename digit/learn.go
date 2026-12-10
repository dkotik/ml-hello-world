package digit

import (
	"fmt"
	"os"

	"github.com/dkotik/ml-hellow-world/minimum"
)

func (d *DigitParser) Learn(digit uint8) {
	target := []float64{1, 0}
	if d.target == digit {
		target = []float64{0, 1}
	}
	loss, err := d.model.LinearLoss(target...)
	if err != nil {
		panic(err)
	}
	finder, err := minimum.NewLinear()
	if err != nil {
		panic(err)
	}
	d.model.Learn(loss, finder)
}

func (d *DigitParser) Dump(p string) error {
	handle, err := os.Create(p)
	if err != nil {
		return fmt.Errorf("cannot create a model file: %w", err)
	}
	defer handle.Close()
	return d.model.Dump(handle)
}
