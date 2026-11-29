package handlers

import "testing"

func TestSpeakingTitleAndKeySentences(t *testing.T) {
	s := "**Tập 4 – Chủ đề: Thứ Hai đi làm**\n\n## Phần 1: Kịch bản\nHOST: hi\n## Phần 3: 6 câu chính\n1. Sorry I'm late.\n2) **What a hectic day.**\n"
	if n, title := speakingTitle(s); n != 4 || title != "Thứ Hai đi làm" {
		t.Fatalf("title = %d %q", n, title)
	}
	if k := speakingKeySentences(s); len(k) != 2 || k[1] != "What a hectic day." {
		t.Fatalf("key sentences = %q", k)
	}
	if n, title := speakingTitle("# Tập 2 - Đi chợ\nHOST: x"); n != 2 || title != "Đi chợ" {
		t.Fatalf("title = %d %q", n, title)
	}
	if n, _ := speakingTitle("HOST: no title here"); n != 0 {
		t.Fatalf("want no title, got %d", n)
	}
}
