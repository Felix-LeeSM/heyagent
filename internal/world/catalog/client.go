package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/world"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
)

var defaultHTTPClient = &http.Client{
	Timeout: lookupTimeout,
	// Disable redirects so custom auth headers (X-Subscription-Token) never follow to another host.
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

const (
	defaultTMDBBaseURL        = "https://api.themoviedb.org/3"
	defaultGoogleBooksBaseURL = "https://www.googleapis.com/books/v1"
	defaultOpenLibraryBaseURL = "https://openlibrary.org"
	defaultITunesBaseURL      = "https://itunes.apple.com"
	defaultBraveBaseURL       = "https://api.search.brave.com/res/v1"
	lookupTimeout             = 8 * time.Second
	maxLookupBodyBytes        = 1 << 20
)

// Client performs sanitized public media and event lookups outside L1 Postgres store packages.
type Client struct {
	HTTP               *http.Client
	TMDBKey            string
	BraveKey           string
	TMDBBaseURL        string
	GoogleBooksBaseURL string
	OpenLibraryBaseURL string
	ITunesBaseURL      string
	BraveBaseURL       string
}

func (c Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return defaultHTTPClient
}

func baseOr(val, fallback string) string {
	val = strings.TrimRight(strings.TrimSpace(val), "/")
	if val == "" {
		return fallback
	}
	return val
}

// Lookup queries the external catalog source matching category using only sanitized {title, city}.
func (c Client) Lookup(ctx context.Context, title, category, city string) (public.WorkEntry, bool, error) {
	reqCtx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()
	switch category {
	case "film":
		return c.lookupTMDB(reqCtx, title)
	case "book":
		return c.lookupBook(reqCtx, title)
	case "music":
		return c.lookupITunes(reqCtx, title)
	case "event":
		return c.lookupBraveEvent(reqCtx, title, city)
	default:
		return public.WorkEntry{}, false, nil
	}
}

func (c Client) fetchJSON(ctx context.Context, rawURL string, headers map[string]string, dst any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := c.httpClient().Do(req)
	if err != nil {
		// Strip URL from transport errors so TMDB v3 api_key query parameters never leak in error strings.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			return 0, fmt.Errorf("catalog lookup failed: %w", urlErr.Err)
		}
		return 0, errors.New("catalog lookup failed")
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return res.StatusCode, nil
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxLookupBodyBytes))
	if err != nil {
		return res.StatusCode, err
	}
	if err := json.Unmarshal(body, dst); err != nil {
		return res.StatusCode, err
	}
	return res.StatusCode, nil
}

func (c Client) lookupTMDB(ctx context.Context, title string) (public.WorkEntry, bool, error) {
	key := strings.TrimSpace(c.TMDBKey)
	if key == "" {
		return public.WorkEntry{}, false, nil
	}
	params := url.Values{"query": {title}, "include_adult": {"false"}}
	headers := map[string]string{"Accept": "application/json"}
	// TMDB v4 Read Access Tokens are JWTs (long, dot-separated); v3 keys use api_key query param.
	if strings.Contains(key, ".") || len(key) > 64 {
		headers["Authorization"] = "Bearer " + key
	} else {
		params.Set("api_key", key)
	}
	endpoint := baseOr(c.TMDBBaseURL, defaultTMDBBaseURL) + "/search/movie?" + params.Encode()
	var payload struct {
		Results []struct {
			Title       string `json:"title"`
			Overview    string `json:"overview"`
			ReleaseDate string `json:"release_date"`
		} `json:"results"`
	}
	status, err := c.fetchJSON(ctx, endpoint, headers, &payload)
	if err != nil || status != http.StatusOK || len(payload.Results) == 0 {
		return public.WorkEntry{}, false, err
	}
	top := payload.Results[0]
	summary := strings.TrimSpace(top.Overview)
	if len(top.ReleaseDate) >= 4 && summary != "" {
		summary = top.ReleaseDate[:4] + " · " + summary
	} else if len(top.ReleaseDate) >= 4 {
		summary = top.ReleaseDate[:4]
	}
	return public.WorkEntry{Title: top.Title, Category: "film", Summary: summary, Source: "tmdb"}, true, nil
}

func (c Client) lookupBook(ctx context.Context, title string) (public.WorkEntry, bool, error) {
	params := url.Values{"q": {"intitle:" + title}, "maxResults": {"1"}}
	endpoint := baseOr(c.GoogleBooksBaseURL, defaultGoogleBooksBaseURL) + "/volumes?" + params.Encode()
	var gb struct {
		Items []struct {
			VolumeInfo struct {
				Title         string   `json:"title"`
				Authors       []string `json:"authors"`
				PublishedDate string   `json:"publishedDate"`
				Description   string   `json:"description"`
			} `json:"volumeInfo"`
		} `json:"items"`
	}
	status, err := c.fetchJSON(ctx, endpoint, nil, &gb)
	if err == nil && status == http.StatusOK && len(gb.Items) > 0 {
		v := gb.Items[0].VolumeInfo
		if strings.TrimSpace(v.Title) != "" {
			summary := strings.TrimSpace(v.Description)
			if summary == "" && len(v.Authors) > 0 {
				summary = strings.Join(v.Authors, ", ")
				if len(v.PublishedDate) >= 4 {
					summary += " (" + v.PublishedDate[:4] + ")"
				}
			}
			return public.WorkEntry{Title: v.Title, Category: "book", Summary: summary, Source: "books"}, true, nil
		}
	}
	olParams := url.Values{"title": {title}, "limit": {"1"}}
	olEndpoint := baseOr(c.OpenLibraryBaseURL, defaultOpenLibraryBaseURL) + "/search.json?" + olParams.Encode()
	var ol struct {
		Docs []struct {
			Title            string   `json:"title"`
			AuthorName       []string `json:"author_name"`
			FirstPublishYear int      `json:"first_publish_year"`
			FirstSentence    []string `json:"first_sentence"`
		} `json:"docs"`
	}
	olStatus, olErr := c.fetchJSON(ctx, olEndpoint, nil, &ol)
	if olErr != nil || olStatus != http.StatusOK || len(ol.Docs) == 0 {
		return public.WorkEntry{}, false, olErr
	}
	doc := ol.Docs[0]
	if strings.TrimSpace(doc.Title) == "" {
		return public.WorkEntry{}, false, nil
	}
	var parts []string
	if len(doc.AuthorName) > 0 {
		parts = append(parts, doc.AuthorName[0])
	}
	if doc.FirstPublishYear > 0 {
		parts = append(parts, fmt.Sprintf("%d", doc.FirstPublishYear))
	}
	summary := strings.Join(parts, " · ")
	if len(doc.FirstSentence) > 0 && strings.TrimSpace(doc.FirstSentence[0]) != "" {
		if summary != "" {
			summary += " — " + doc.FirstSentence[0]
		} else {
			summary = doc.FirstSentence[0]
		}
	}
	return public.WorkEntry{Title: doc.Title, Category: "book", Summary: summary, Source: "books"}, true, nil
}

func (c Client) lookupITunes(ctx context.Context, title string) (public.WorkEntry, bool, error) {
	params := url.Values{"term": {title}, "media": {"music"}, "entity": {"album"}, "limit": {"1"}}
	endpoint := baseOr(c.ITunesBaseURL, defaultITunesBaseURL) + "/search?" + params.Encode()
	var payload struct {
		Results []struct {
			ArtistName       string `json:"artistName"`
			CollectionName   string `json:"collectionName"`
			PrimaryGenreName string `json:"primaryGenreName"`
			ReleaseDate      string `json:"releaseDate"`
		} `json:"results"`
	}
	status, err := c.fetchJSON(ctx, endpoint, nil, &payload)
	if err != nil || status != http.StatusOK || len(payload.Results) == 0 {
		return public.WorkEntry{}, false, err
	}
	top := payload.Results[0]
	displayTitle := strings.TrimSpace(top.CollectionName)
	if top.ArtistName != "" && displayTitle != "" {
		displayTitle = top.ArtistName + " · " + displayTitle
	} else if displayTitle == "" {
		displayTitle = title
	}
	var parts []string
	if top.PrimaryGenreName != "" {
		parts = append(parts, top.PrimaryGenreName)
	}
	if len(top.ReleaseDate) >= 4 {
		parts = append(parts, top.ReleaseDate[:4])
	}
	return public.WorkEntry{Title: displayTitle, Category: "music", Summary: strings.Join(parts, " · "), Source: "itunes"}, true, nil
}

func (c Client) lookupBraveEvent(ctx context.Context, title, city string) (public.WorkEntry, bool, error) {
	key := strings.TrimSpace(c.BraveKey)
	if key == "" {
		return public.WorkEntry{}, false, nil
	}
	q := title
	if city != "" {
		q += " " + city
	}
	params := url.Values{"q": {q}, "count": {"2"}}
	endpoint := baseOr(c.BraveBaseURL, defaultBraveBaseURL) + "/web/search?" + params.Encode()
	var payload struct {
		Web struct {
			Results []struct {
				Title       string `json:"title"`
				Description string `json:"description"`
			} `json:"results"`
		} `json:"web"`
	}
	headers := map[string]string{"Accept": "application/json", "X-Subscription-Token": key}
	status, err := c.fetchJSON(ctx, endpoint, headers, &payload)
	if err != nil || status != http.StatusOK || len(payload.Web.Results) == 0 {
		return public.WorkEntry{}, false, err
	}
	var snippets []string
	for _, r := range payload.Web.Results {
		if cleaned := world.SanitizeWorkQuery(r.Description, 140); cleaned != "" {
			snippets = append(snippets, cleaned)
		}
		if len(snippets) == 2 {
			break
		}
	}
	if len(snippets) == 0 {
		return public.WorkEntry{}, false, nil
	}
	return public.WorkEntry{Title: title, Category: "event", Summary: strings.Join(snippets, " "), Source: "web"}, true, nil
}
