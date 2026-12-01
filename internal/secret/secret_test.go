package secret

import "testing"

func TestSaveLoadRoundTrip(t *testing.T) {
	useTestStore(t)
	for _, name := range []string{NameSoloistKey, NameSpotifyClientID} {
		t.Run(name, func(t *testing.T) {
			const value = "fixture-value"
			if err := Save(name, value); err != nil {
				t.Fatalf("Save: %v", err)
			}
			if got := Load(name); got != value {
				t.Fatalf("Load = %q, want %q", got, value)
			}
		})
	}
}

func TestNamesDoNotLeakAcrossEntries(t *testing.T) {
	useTestStore(t)
	if err := Save(NameSoloistKey, "soloist-value"); err != nil {
		t.Fatal(err)
	}
	if got := Load(NameSpotifyClientID); got != "" {
		t.Fatalf("client id leaked from soloist entry: %q", got)
	}
	if err := Save(NameSpotifyClientID, "client-value"); err != nil {
		t.Fatal(err)
	}
	if got := Load(NameSoloistKey); got != "soloist-value" {
		t.Fatalf("soloist entry changed: %q", got)
	}
	if got := Load(NameSpotifyClientID); got != "client-value" {
		t.Fatalf("client id = %q, want %q", got, "client-value")
	}
}

func TestLoadWithoutSavedSecret(t *testing.T) {
	useTestStore(t)
	for _, name := range []string{NameSoloistKey, NameSpotifyClientID} {
		if got := Load(name); got != "" {
			t.Fatalf("Load(%q) = %q, want empty", name, got)
		}
	}
}

func TestSaveOverwrites(t *testing.T) {
	useTestStore(t)
	if err := Save(NameSoloistKey, "first"); err != nil {
		t.Fatal(err)
	}
	if err := Save(NameSoloistKey, "second"); err != nil {
		t.Fatal(err)
	}
	if got := Load(NameSoloistKey); got != "second" {
		t.Fatalf("Load = %q, want %q", got, "second")
	}
}

func TestDelete(t *testing.T) {
	useTestStore(t)
	if err := Save(NameSoloistKey, "fixture-value"); err != nil {
		t.Fatal(err)
	}
	if err := Delete(NameSoloistKey); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if got := Load(NameSoloistKey); got != "" {
		t.Fatalf("Load after Delete = %q, want empty", got)
	}
}

func TestDeleteWithoutSavedSecret(t *testing.T) {
	useTestStore(t)
	for _, name := range []string{NameSoloistKey, NameSpotifyClientID} {
		if err := Delete(name); err != nil {
			t.Fatalf("Delete(%q): %v", name, err)
		}
	}
}

func TestRejectsUnknownName(t *testing.T) {
	useTestStore(t)
	if err := Save("other", "fixture-value"); err == nil {
		t.Fatal("Save accepted an unknown name")
	}
	if got := Load("other"); got != "" {
		t.Fatalf("Load of an unknown name = %q, want empty", got)
	}
	if err := Delete("other"); err == nil {
		t.Fatal("Delete accepted an unknown name")
	}
}
