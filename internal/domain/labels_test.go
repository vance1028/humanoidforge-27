package domain

import "testing"

func TestNormalizeLabelsCopiesAndCleansValues(t *testing.T) {
	labels := map[string]string{" Robot ": " North ", "": "ignored", "empty": " "}
	got := NormalizeLabels(labels)
	if got["robot"] != "North" || len(got) != 1 {
		t.Fatalf("labels=%v", got)
	}
	got["robot"] = "changed"
	if labels[" Robot "] != " North " {
		t.Fatal("source labels were mutated")
	}
}
