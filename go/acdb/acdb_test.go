package acdb

import (
	"errors"
	"os"
	"testing"
)

func TestClient(t *testing.T) {
	for _, client := range []*Client{Mem(), Doc(t.TempDir()), Lru(4), Map(t.TempDir())} {
		client.Log(0)
		client.SetEncode("n", 1)
		n, err := client.GetInt("n")
		if err != nil || n != 1 {
			t.FailNow()
		}
		client.SetEncode("s", "Hello World!")
		s, err := client.GetString("s")
		if err != nil || s != "Hello World!" {
			t.FailNow()
		}
	}
}

func TestLruDriverGet(t *testing.T) {
	driver := NewLruDriver(2)
	if _, err := driver.Get("missing"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing key: got %v, want os.ErrNotExist", err)
	}
	if err := driver.Set("nil", nil); err != nil {
		t.Fatal(err)
	}
	value, err := driver.Get("nil")
	if err != nil || value != nil {
		t.Fatalf("stored nil: got %v, %v", value, err)
	}
}
