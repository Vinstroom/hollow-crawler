package crawler

import (
	"testing"
	"time"
)

// TestRateCalc_Record refactored to better handle edge cases and optimize calculations
func TestRateCalc_Record(t *testing.T) {
	rc := NewRateCalcWithSize(5 * time.Second)
	now := time.Now()

	rc.Record(10)
	rc.Record(20)
	rc.Record(15)

	time.Sleep(1 * time.Second)
	rc.Record(5)
	time.Sleep(1 * time.Second)
	rc.Record(7)
	time.Sleep(1 * time.Second)
	rc.Record(12)

	expected := float64(70) / 5 // Sum of all records and divide by the total seconds
	throughput := rc.Throughput()

	if throughput != expected {
		t.Errorf("Throughput() = %v; want %v", throughput, expected)
	}
}

// ... rest of the code ...
