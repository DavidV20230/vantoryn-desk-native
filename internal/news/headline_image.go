package news

import (
	"context"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var ogImageTag = regexp.MustCompile(`(?is)<meta\b[^>]*\bproperty=["']og:image["'][^>]*>`)
var ogImageContent = regexp.MustCompile(`(?is)\bcontent=["']([^"']+)["']`)

func headlineImageURL(page []byte) string {
	tag := ogImageTag.Find(page)
	if len(tag) == 0 {
		return ""
	}
	match := ogImageContent.FindSubmatch(tag)
	if len(match) < 2 {
		return ""
	}
	parsed, err := url.Parse(html.UnescapeString(string(match[1])))
	if err != nil || parsed == nil {
		return ""
	}
	host := strings.ToLower(parsed.Hostname())
	if parsed.Scheme != "https" || (host != "googleusercontent.com" && !strings.HasSuffix(host, ".googleusercontent.com")) {
		return ""
	}
	// Google News often supplies its own square application logo as og:image.
	// The path is stable across size variants; keep the space for the headline.
	asset, _, _ := strings.Cut(parsed.Path, "=")
	if asset == "/J6_coFbogxhRI9iM864NL_liGXvsQp2AupsKei7z0cNNfDvGUmWUy20nuUhkREQyrpY4bEeIBuc" {
		return ""
	}
	return parsed.String()
}

func fetchHeadlineImage(ctx context.Context, article string) []byte {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	client := &http.Client{Timeout: 4 * time.Second}
	req, err := http.NewRequestWithContext(ctx, "GET", article, nil)
	if err != nil {
		return nil
	}
	response, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return nil
	}
	// Google News may place the article preview metadata near the end of a
	// 600 KB HTML response; a 512 KB cap silently removed the hero image.
	page, err := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	if err != nil {
		return nil
	}
	imageURL := headlineImageURL(page)
	if imageURL == "" {
		return nil
	}
	imageReq, err := http.NewRequestWithContext(ctx, "GET", imageURL, nil)
	if err != nil {
		return nil
	}
	imageResponse, err := client.Do(imageReq)
	if err != nil {
		return nil
	}
	defer imageResponse.Body.Close()
	if imageResponse.StatusCode != 200 {
		return nil
	}
	if kind := imageResponse.Header.Get("Content-Type"); !strings.HasPrefix(kind, "image/png") && !strings.HasPrefix(kind, "image/jpeg") {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(imageResponse.Body, 1500<<10))
	if err != nil {
		return nil
	}
	return data
}
