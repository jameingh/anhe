package state

import "testing"

func TestUpsertAndFindHistory(t *testing.T) {
	var list []HistoryEntry
	list = UpsertHistory(list, HistoryEntry{Source: "/a.mkv", Title: "A", Position: 10, Duration: 100})
	list = UpsertHistory(list, HistoryEntry{Source: "/b.mkv", Title: "B", Position: 20, Duration: 200})
	list = UpsertHistory(list, HistoryEntry{Source: "/a.mkv", Title: "A", Position: 45, Duration: 100})

	if len(list) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(list))
	}
	if list[0].Source != "/a.mkv" || list[0].Position != 45 {
		t.Fatalf("expected updated /a.mkv at front, got %+v", list[0])
	}
	found, ok := FindHistory(list, "/b.mkv")
	if !ok || found.Position != 20 {
		t.Fatalf("FindHistory(/b.mkv) = %+v, %v", found, ok)
	}
}
