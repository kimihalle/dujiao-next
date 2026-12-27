package htmltext

import "testing"

func TestStripToPlainText(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"whitespace only", "   \n\t  ", ""},
		{"plain text passthrough", "hello world", "hello world"},
		{"strip script tags but keep body (plain text sink is safe)",
			"<script>alert(1)</script>ok", "alert(1)ok"},
		{"br becomes newline", "a<br>b<br/>c<br />d", "a\nb\nc\nd"},
		{"paragraph block inserts double newline",
			"<p>one</p><p>two</p>", "one\n\ntwo"},
		{"list items prefixed with bullet",
			"<ul><li>a</li><li>b</li></ul>", "• a\n• b"},
		{"decode common entities",
			"&lt;a&gt;&amp;&nbsp;x&#39;y", "<a>& x'y"},
		{"collapse consecutive blank lines",
			"a\n\n\n\nb", "a\n\nb"},
		{"anchor tag stripped, content kept",
			`<a href="https://x">link</a>`, "link"},
		{"nested formatting stripped",
			"<p><strong>bold</strong> and <em>italic</em></p>", "bold and italic"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := StripToPlainText(tc.in)
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStripMapToPlainText(t *testing.T) {
	input := map[string]interface{}{
		"zh-CN": `<b>英国</b> - <font color="#e0a13c">新鲜</font>`,
		"en-US": "Facebook account",
		"meta":  7,
	}
	got := StripMapToPlainText(input)
	if got["zh-CN"] != "英国 - 新鲜" {
		t.Fatalf("zh-CN = %#v, want plain title", got["zh-CN"])
	}
	if got["en-US"] != "Facebook account" {
		t.Fatalf("en-US = %#v, want unchanged plain title", got["en-US"])
	}
	if got["meta"] != 7 {
		t.Fatalf("meta = %#v, want original non-string value", got["meta"])
	}
	if input["zh-CN"] != `<b>英国</b> - <font color="#e0a13c">新鲜</font>` {
		t.Fatal("input map was mutated")
	}
}

func TestStripEmoji(t *testing.T) {
	if got, want := StripEmoji("🌱 Threads - 新号 🚀"), "Threads - 新号"; got != want {
		t.Fatalf("StripEmoji() = %q, want %q", got, want)
	}
	if got, want := StripEmoji("<b>🌱 Threads</b>"), "<b> Threads</b>"; got != want {
		t.Fatalf("StripEmoji() should not parse HTML: got %q, want %q", got, want)
	}
}

func TestStripMapToPlainTextWithoutEmoji(t *testing.T) {
	got := StripMapToPlainTextWithoutEmoji(map[string]interface{}{
		"zh-CN": "🌱 <b>Threads</b> - 新号 🚀",
		"en-US": "🧸 Facebook account",
	})
	if got["zh-CN"] != "Threads - 新号" || got["en-US"] != "Facebook account" {
		t.Fatalf("unexpected cleaned titles: %#v", got)
	}
}
