package main

import "testing"

func TestExtractExample(t *testing.T) {
	page := `<pre><code>not this</code></pre><p>blah</p><p>For example:</p>
<pre><code>1 &lt; 2
<em>ab</em>c
</code></pre><pre><code>later</code></pre>`
	got := extractExample(page)
	want := "1 < 2\nabc\n"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
