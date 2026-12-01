package secret

import "testing"

func TestSaveLoadRoundTrip(t *testing.T) {
	useTestStore(t)
	const key = "spak_fixture-key"
	if err := Save(key); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if got := Load(); got != key {
		t.Fatalf("Load = %q, want %q", got, key)
	}
}

func TestLoadWithoutSavedKey(t *testing.T) {
	useTestStore(t)
	if got := Load(); got != "" {
		t.Fatalf("Load = %q, want empty", got)
	}
}

func TestSaveOverwrites(t *testing.T) {
	useTestStore(t)
	if err := Save("spak_first"); err != nil {
		t.Fatal(err)
	}
	if err := Save("spak_second"); err != nil {
		t.Fatal(err)
	}
	if got := Load(); got != "spak_second" {
		t.Fatalf("Load = %q, want %q", got, "spak_second")
	}
}

func TestDelete(t *testing.T) {
	useTestStore(t)
	if err := Save("spak_fixture-key"); err != nil {
		t.Fatal(err)
	}
	if err := Delete(); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if got := Load(); got != "" {
		t.Fatalf("Load after Delete = %q, want empty", got)
	}
}

func TestDeleteWithoutSavedKey(t *testing.T) {
	useTestStore(t)
	if err := Delete(); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}
