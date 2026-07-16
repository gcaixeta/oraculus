package oraculus

import (
	"sync"
	"testing"
	"time"

	"github.com/gcaixeta/oraculus/store"
)

func Test_CreateAStore(t *testing.T) {
	store := store.NewStore()

	if store == nil {
		t.Error("Store is null.")
	}
}

func TestStore_SetKey(t *testing.T) {
	store := store.NewStore()

	tests := []struct {
		key   string
		value string
	}{
		{key: "chat", value: "noir"},
		{key: "chevale", value: "rouge"},
		{key: "chien", value: "blanche"},
	}

	for _, c := range tests {
		store.Set(c.key, c.value)

		obj, ok := store.Dict[c.key]

		if !ok {
			t.Errorf("Key %s doesn't exist in the dictionary.", c.key)
		}
		if obj.Value != c.value {
			t.Errorf("Key has wrong value. Got: %s; Expected: %s\n", obj.Value, c.value)
		}
	}
}

func TestStore_HandlesExpiration(t *testing.T) {
	store := store.NewStore()
	tests := []struct {
		key   string
		value string
		ttl   int
	}{
		{key: "chat", value: "noir", ttl: 1},
		{key: "chevale", value: "rouge", ttl: 2},
		{key: "chien", value: "blanche", ttl: 5},
	}

	for _, c := range tests {
		store.SetWithExpiration(c.key, c.value, c.ttl)

		obj, ok := store.Dict[c.key]

		if !ok {
			t.Errorf("Key %s doesn't exist in the dictionary.", c.key)
		}
		if obj.Value != c.value {
			t.Errorf("Key has wrong value. Got: %s; Expected: %s\n", obj.Value, c.value)
		}
	}

	time.Sleep(time.Second * 1)
	value := store.Get("chat")
	if value != "" {
		t.Error("The key 'chat' should be expired and empty.")
	}

	value = store.Get("chevale")
	if value != "rouge" {
		t.Errorf("The key 'chevale' should not be expired. Expected: 'rouge'   Got: %s", value)
	}

	value = store.Get("chien")
	if value != "blanche" {
		t.Errorf("The key 'chien' should not be expired. Expected: 'blanche'   Got: %s", value)
	}

	time.Sleep(time.Second * 1)

	value = store.Get("chevale")
	if value != "" {
		t.Error("The key 'chevale' should be expired and its value should be ''.")
	}

	value = store.Get("chien")
	if value != "blanche" {
		t.Error("The key 'chien' should not be expired and its value should be 'blanche'.")
	}

	time.Sleep(time.Second * 3)

	value = store.Get("chien")
	if value != "" {
		t.Error("The key 'chien' should be expired and its value should be empty.")
	}
}

func TestConcurrentSetGet(t *testing.T) {
	store := store.NewStore()

	var wg sync.WaitGroup
	for range 100 {
		wg.Add(2)

		go func() {
			defer wg.Done()
			store.Set("key", "value")
		}()

		go func() {
			defer wg.Done()
			store.Get("key")
		}()
	}
	wg.Wait()
}
