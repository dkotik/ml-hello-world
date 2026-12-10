package snapshot

import (
	"bytes"
	"reflect"
	"testing"

	neuralnetwork "github.com/dkotik/ml-hellow-world"
)

func TestWrite(t *testing.T) {
	b := &bytes.Buffer{}

	nn, err := neuralnetwork.NewWithoutLearning(28*28, 32, 16, 2)
	if err != nil {
		t.Fatal("cannot create a neural network:", err)
	}

	s1, err := New(nn)
	if err != nil {
		t.Fatal("cannot create snapshot:", err)
	}

	if err = s1.WriteTo(b); err != nil {
		t.Fatal("cannot write:", err)
	}

	s2, err := FromReader(b)
	if err != nil {
		t.Fatal("cannot read:", err)
	}

	if !reflect.DeepEqual(s1, s2) {
		t.Fatalf("snapshot round trip did not preserve data:\nwant: %#v\n got: %#v", s1, s2)
	}

	restored, err := s2.NeuralNetwork()
	if err != nil {
		t.Fatalf("cannot restore network: %v", err)
	}
	s3, err := New(restored)
	if err != nil {
		t.Fatalf("cannot snapshot restored network: %v", err)
	}
	if !reflect.DeepEqual(s1, s3) {
		t.Fatalf("network round trip did not preserve data:\nwant: %#v\n got: %#v", s1, s3)
	}
}
