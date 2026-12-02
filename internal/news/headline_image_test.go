package news

import "testing"

func TestHeadlineImageURLOnlyAcceptsGoogleImageHost(t *testing.T) {
	if got := headlineImageURL([]byte(`<meta property="og:image" content="https://lh3.googleusercontent.com/example=s0-w300">`)); got != "https://lh3.googleusercontent.com/example=s0-w300" {
		t.Fatalf("image URL %q", got)
	}
	if got := headlineImageURL([]byte(`<meta property="og:image" content="https://bad-googleusercontent.com/other">`)); got != "" {
		t.Fatalf("unexpected host %q", got)
	}
}
