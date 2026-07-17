package store

import (
	"testing"
	"time"
)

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

func TestStore_SetAndGetAKVWithTtl(t *testing.T) {
	store := NewStore()
	key := "chat"
	value := "noir"
	ttl := 1

	store.SetWithExpiration(key, value, ttl)
	got, ok := store.Get(key)
	if !ok {
		t.Error("Error getting the key.")
	}
	expected := value

	if got != expected {
		t.Errorf("Error retrieving value. Expected %s   Got %s", expected, got)
	}

	time.Sleep(time.Second * 2)

	_, ok = store.Get(key)
	if ok {
		t.Error("The key should've expirated.")
	}
}

func TestStore_DeletesAExistingKey(t *testing.T) {
	store := NewStore()

	key := "chat"
	value := "noir"

	store.Set(key, value)
	ok := store.Delete(key)
	if !ok {
		t.Error("The deletion was not successful.")
	}

	_, gotKey := store.Get(key)
	if gotKey {
		t.Errorf("The key %s should had been deleted.", key)
	}
}
