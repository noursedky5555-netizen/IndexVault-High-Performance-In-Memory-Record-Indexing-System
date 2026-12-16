package benchmark

import "testing"

func TestRunReturnsMeasuredComparisons(t *testing.T) {
	result, err := Run(64)
	if err != nil {
		t.Fatal(err)
	}
	if result.DatasetSize != 64 || len(result.Measures) != 3 {
		t.Fatalf("unexpected result shape: %+v", result)
	}
	t.Logf("%+v", result.Measures)
	for _, measurement := range result.Measures {
		if measurement.NsPerOp <= 0 || measurement.Operations <= 0 {
			t.Fatalf("invalid measurement: %+v", measurement)
		}
	}
}

func TestRunRejectsInvalidSizes(t *testing.T) {
	if _, err := Run(0); err == nil {
		t.Fatal("expected invalid dataset size error")
	}
}
