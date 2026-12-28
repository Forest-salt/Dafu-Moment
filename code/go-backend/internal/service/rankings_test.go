package service

import "testing"

func TestInvalidRankingDimensionNeverUsesHotList(t *testing.T) {
	rows, err := (&ContentService{}).Rankings("week", "bad", 10)
	if err != nil || rows == nil || len(rows) != 0 {
		t.Fatalf("expected empty array, got %v %v", rows, err)
	}
}
