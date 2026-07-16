package store

import "testing"

func TestStore_CreateNewStore(t *testing.T) {
	store := NewStore()
	if store == nil {
		t.Error("Store should not be nil.")
	}
}

func TestStore_SetAndGetASimpleKV(t *testing.T) {
	store := NewStore()
	key := "chat"
	value := "noir"

	store.Set(key, value)
	got, ok := store.Get(key)
	if !ok {
		t.Error("Error getting the key.")
	}
	expected := value

	if got != expected {
		t.Errorf("Error retrieving value. Expected %s   Got %s", expected, got)
	}
}
