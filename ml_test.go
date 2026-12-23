package main

import (
	"math/rand"
	"testing"
)

func TestTrainForestOnAI4I(t *testing.T) {
	rows, err := parseCSV(ai4iCSV)
	if err != nil {
		t.Fatal(err)
	}
	X, y, names, err := extractXY(rows)
	if err != nil {
		t.Fatal(err)
	}
	if len(X) < 9000 {
		t.Fatalf("expected ~10000 rows, got %d", len(X))
	}
	// keep only the 5 core sensor features, like the API does
	keep := []string{"Air temperature [K]", "Process temperature [K]", "Rotational speed [rpm]", "Torque [Nm]", "Tool wear [min]"}
	var idx []int
	for _, k := range keep {
		for i, n := range names {
			if n == k {
				idx = append(idx, i)
			}
		}
	}
	for i := range X {
		row := make([]float64, len(idx))
		for k, j := range idx {
			row[k] = X[i][j]
		}
		X[i] = row
	}
	result, pred := trainModel("forest", X, y, keep, "test")
	if result.ROCAUC < 0.9 {
		t.Fatalf("ROC-AUC too low: %.3f", result.ROCAUC)
	}
	if result.F1 < 0.5 {
		t.Fatalf("F1 too low: %.3f", result.F1)
	}
	if p := pred.PredictProba(X[0]); p < 0 || p > 1 {
		t.Fatalf("probability out of range: %f", p)
	}
	t.Logf("Random Forest on AI4I: accuracy=%.3f F1=%.3f ROC-AUC=%.3f", result.Accuracy, result.F1, result.ROCAUC)
}

func TestSimulationFaultChangesState(t *testing.T) {
	rng = rand.New(rand.NewSource(1))
	state = seedState()
	activeModel = nil
	m := findMachine("MTR-001")
	m.Fault = "overheating"
	state.Sim.Speed = 5
	startTemp := m.Temp
	for i := 0; i < 15; i++ {
		simulateTick()
	}
	if m.Temp <= startTemp+5 {
		t.Fatalf("overheating fault did not raise temperature: %.1f -> %.1f", startTemp, m.Temp)
	}
	if len(state.Alerts) == 0 {
		t.Fatal("expected an alert after overheating")
	}
}

func TestROCAUCPerfect(t *testing.T) {
	if auc := rocAUC([]float64{0.1, 0.2, 0.9, 0.95}, []int{0, 0, 1, 1}); auc != 1 {
		t.Fatalf("expected AUC 1, got %f", auc)
	}
}
