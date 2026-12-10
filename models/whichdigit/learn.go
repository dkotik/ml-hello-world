package whichdigit

import (
	"fmt"
	"math"

	"github.com/dkotik/ml-hellow-world/minimum"
)

func (d *Detector) Learn(image []byte, label Digit) (err error) {
	if err = d.IsDetectableImage(image); err != nil {
		return err
	}
	d.activateUsingImage(image)

	finder, err := minimum.NewLinear()
	if err != nil {
		return fmt.Errorf("could not create a minimum finder: %w", err)
	}
	d.network.Learn(func() (score float64) {
		for digit, neuron := range d.digits {
			if digit == label {
				score += math.Abs(1.0 - neuron.Activation)
				continue
			}
			score += math.Abs(neuron.Activation)
		}
		return score
	}, finder)
	return nil
}
