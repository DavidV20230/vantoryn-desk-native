package news

import (
	"context"
	"encoding/xml"
	"errors"
	"html"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Item is a provider-supplied headline; links are only returned from HTTPS URLs.
type Item struct {
	Title     string
	URL       string
	Published time.Time
}
type Snapshot struct {
	Region    string
	Items     []Item
	Updated   time.Time
	Err       error
	HeroImage []byte
}
type feed struct {
	Channel struct {
		Items []struct {
			Title   string `xml:"title"`
			Link    string `xml:"link"`
			PubDate string `xml:"pubDate"`
		} `xml:"item"`
	} `xml:"channel"`
}

func Parse(raw []byte) ([]Item, error) {
	var f feed
	if err := xml.Unmarshal(raw, &f); err != nil {
		return nil, err
	}
	var out []Item
	for _, it := range f.Channel.Items {
		title := strings.TrimSpace(html.UnescapeString(it.Title))
		u, e := url.Parse(strings.TrimSpace(it.Link))
		if title == "" || e != nil || u.Scheme != "https" || u.Host == "" {
			continue
		}
		date, _ := time.Parse(time.RFC1123Z, strings.TrimSpace(it.PubDate))
		if date.IsZero() {
			date, _ = time.Parse(time.RFC1123, strings.TrimSpace(it.PubDate))
		}
		out = append(out, Item{Title: title, URL: u.String(), Published: date})
		if len(out) == 15 {
			break
		}
	}
	if len(out) == 0 {
		return nil, errors.New("沒有可用的新聞")
	}
	return out, nil
}

func Fetch(ctx context.Context, query string) Snapshot {
	return FetchLocale(ctx, query, "zh-TW", "")
}

func FetchLocale(ctx context.Context, query, locale, region string) Snapshot {
	client := &http.Client{Timeout: 12 * time.Second}
	out := fetchEdition(ctx, client, "https://news.google.com", query, locale, region)
	if out.Err == nil && len(out.Items) > 0 {
		out.HeroImage = fetchHeadlineImage(ctx, out.Items[0].URL)
	}
	return out
}

func fetchEdition(ctx context.Context, client *http.Client, endpoint, query, locale, region string) Snapshot {
	edition, feed := feedURL(endpoint, query, locale, region)
	out := Snapshot{Region: edition.Region}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feed, nil)
	if err != nil {
		out.Err = err
		return out
	}
	res, err := client.Do(req)
	if err != nil {
		out.Err = err
		return out
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		out.Err = errors.New("新聞服務暫時無法使用")
		return out
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 512<<10))
	if err != nil {
		out.Err = err
		return out
	}
	out.Items, out.Err = Parse(b)
	out.Updated = time.Now()
	return out
}

// HeadlineParts extracts the feed publisher suffix without losing legitimate
// dashes in the headline; the UI can render a compact source badge.
func HeadlineParts(headline string) (title, source string) {
	headline = strings.TrimSpace(headline)
	at := strings.LastIndex(headline, " - ")
	if at < 1 || at >= len(headline)-3 {
		return headline, ""
	}
	title = strings.TrimSpace(headline[:at])
	source = strings.TrimSpace(headline[at+3:])
	if title == "" || source == "" {
		return headline, ""
	}
	return title, source
}
