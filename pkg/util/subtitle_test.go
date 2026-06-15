package util

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSplitTextSentences(t *testing.T) {
	originSentence := "Now, I'm Ryan D'Aris, founder and CEO of flowstate.com"
	sentences := SplitTextSentences(originSentence, 55)
	if len(sentences) != 1 {
		t.Errorf("Expected 1 sentence, got %d sentences", len(sentences))
	}
}

func TestNormalizeSrtFileSortsRenumbersAndTrimsOverlap(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "subtitle.srt")
	input := strings.Join([]string{
		"1",
		"00:00:05,000 --> 00:00:08,000",
		"late",
		"",
		"2",
		"00:00:02,000 --> 00:00:06,000",
		"early",
		"",
	}, "\n")
	if err := os.WriteFile(path, []byte(input), 0644); err != nil {
		t.Fatal(err)
	}

	if err := NormalizeSrtFile(path); err != nil {
		t.Fatal(err)
	}

	gotBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.TrimSpace(string(gotBytes))
	want := strings.TrimSpace(strings.Join([]string{
		"1",
		"00:00:02,000 --> 00:00:04,999",
		"early",
		"",
		"2",
		"00:00:05,000 --> 00:00:08,000",
		"late",
	}, "\n"))
	if got != want {
		t.Fatalf("normalized SRT mismatch\nwant:\n%s\ngot:\n%s", want, got)
	}
}
