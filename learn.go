package neuralnetwork

import (
	"fmt"
	"math"
)

func (nn *NeuralNetwork) Learn(loss Loss, finder MinimumFinder) {
	nn.LearnedSamplesCount++
	var changes int
	var startingWeight, betterWeight, cumulative float64
	for _, layer := range nn.Layers {
		for _, neuron := range layer.Neurons {
			for _, dendron := range neuron.Inbound {
				startingWeight = dendron.Weight
				betterWeight = finder.FindMinimum(
					startingWeight,
					func(tryWeight float64) (score float64) {
						dendron.Weight = tryWeight // adjust
						neuron.Activate()          // activate the neuron whose inbound weight changed
						neuron.Propagate()         // propagate the change to later layers
						return loss()              // calculate loss
					},
				)
				delta := (betterWeight - startingWeight) / float64(nn.LearnedSamplesCount)
				dendron.Weight = startingWeight + delta
				neuron.Activate()
				neuron.Propagate()
				if delta == 0 {
					continue
				}
				cumulative += math.Abs(delta)
				changes++
			}
		}
	}
	fmt.Printf("Learning iteration %d made %d dendron changes of %.6f combined magnitude.\n", nn.LearnedSamplesCount, changes, cumulative)
}
