package snapshot

import (
	neuralnetwork "github.com/dkotik/ml-hellow-world"
)

func (s *Snapshot) NeuralNetwork() (*neuralnetwork.NeuralNetwork, error) {
	err := s.Validate()
	if err != nil {
		return nil, err
	}

	processedDendrons := 0
	nn, err := neuralnetwork.New(
		neuralnetwork.WithLayers(s.Layers...),
		neuralnetwork.WithDendronFactory(
			func(n *neuralnetwork.Neuron) (*neuralnetwork.Dendron, error) {
				d := &neuralnetwork.Dendron{
					Weight: s.Weights[processedDendrons],
					Neuron: n,
				}
				processedDendrons++
				return d, nil
			},
		),
	)
	if err != nil {
		return nil, err
	}
	nn.LearnedSamplesCount = int(s.LearnedExamples)
	return nn, nil
}
