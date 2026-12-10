package test

import (
	"testing"

	neuralnetwork "github.com/dkotik/ml-hellow-world"
	"github.com/dkotik/ml-hellow-world/models/whichdigit"
)

var withUnknownOrOne = whichdigit.WithDigits(whichdigit.Unknown, whichdigit.One)

func load(t *testing.T) *whichdigit.Detector {
	t.Helper()

	nn, err := neuralnetwork.New(neuralnetwork.WithLayers(1, 2))
	if err != nil {
		t.Fatalf("could not create neural network: %v", err)
	}
	nn.Layers[1].Neurons[0].Inbound[0].Weight = 0
	nn.Layers[1].Neurons[1].Inbound[0].Weight = 1

	model, err := whichdigit.New(whichdigit.WithNeuralNetwork(nn), withUnknownOrOne)
	if err != nil {
		t.Fatalf("could not create digit detector: %v", err)
	}
	return model
}

func TestDetectsOne(t *testing.T) {
	model := load(t)
	got, confidence, err := model.Detect([]byte{255})
	if err != nil {
		t.Fatalf("could not detect digit: %v", err)
	}
	if got != whichdigit.One {
		t.Fatalf("detected %v, want %v", got, whichdigit.One)
	}
	if confidence != 1 {
		t.Fatalf("confidence = %v, want 1", confidence)
	}
}
