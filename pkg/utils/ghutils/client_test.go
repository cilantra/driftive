package ghutils

import "testing"

func TestURLWithToken(t *testing.T) {
	got, err := URLWithToken("https://github.com/org/repo", "abc")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://x-access-token:abc@github.com/org/repo"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
