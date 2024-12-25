package util

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const (
	BaseURL     = "https://www.umweltdatenbank.de"
	AreaPrefix  = "/cms/lexikon/"
	Steps       = 8
	ScrapeEvery = 7 * 24 * time.Hour // re-scrape every 7 days
)

// UDBScraper holds the scraped data and provides methods to extract, refresh, or retrieve it.
type UDBScraper struct {
	areaURLs    map[string]string          // area -> link
	wordsInArea map[string]map[string]bool // area -> set of words
	wordURLs    map[string]string          // word -> link
	lastScraped time.Time                  // timestamp of last scrape
}

// NewUDBScraper initializes and returns a pointer to UDBScraper.
func NewUDBScraper() *UDBScraper {
	return &UDBScraper{
		areaURLs:    make(map[string]string),
		wordsInArea: make(map[string]map[string]bool),
		wordURLs:    make(map[string]string),
		lastScraped: time.Time{}, // zero time; ensures first fetch triggers a scrape
	}
}

// EnsureUpToDate verifies if data is older than ScrapeEvery, then re-scrapes if needed.
func (u *UDBScraper) EnsureUpToDate() error {
	if time.Since(u.lastScraped) > ScrapeEvery {
		// Clear old data
		u.areaURLs = make(map[string]string)
		u.wordsInArea = make(map[string]map[string]bool)
		u.wordURLs = make(map[string]string)

		// Re-scrape everything
		err := u.fetchAllAreas()
		if err != nil {
			return err
		}

		// For each area, get words
		for area := range u.areaURLs {
			if err := u.fetchWordsForArea(area); err != nil {
				return err
			}
		}

		u.lastScraped = time.Now()
	}
	return nil
}

// fetchAllAreas finds all area anchors that start with "/cms/lexikon/" but excludes deeper directories.
func (u *UDBScraper) fetchAllAreas() error {
	resp, err := http.Get(BaseURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to fetch index page, status: %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return err
	}

	// Find links starting with AREA_PREFIX
	doc.Find("a[href^='" + AreaPrefix + "']").Each(func(_ int, s *goquery.Selection) {
		link, exists := s.Attr("href")
		if !exists {
			return
		}
		// Skip if it has more than 3 slashes => deeper path => not an area
		if strings.Count(link, "/") > 3 {
			return
		}
		// Link’s last 6th char from end => area
		if len(link) >= 6 {
			area := string(link[len(link)-6])
			u.areaURLs[area] = link
		}
	})

	return nil
}

// fetchWordsForArea retrieves all pages in that area (by scanning the “Seite X von Y” text, then iterating).
func (u *UDBScraper) fetchWordsForArea(area string) error {
	areaLink, ok := u.areaURLs[area]
	if !ok {
		return fmt.Errorf("area '%s' not found in areaURLs", area)
	}

	// Download the area page
	resp, err := http.Get(BaseURL + areaLink)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to fetch area page '%s', status: %d", areaLink, resp.StatusCode)
	}

	bodyDoc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return err
	}

	pageText := bodyDoc.Text()
	re := regexp.MustCompile(`Seite (\d+) von (\d+)`)
	matches := re.FindStringSubmatch(pageText)
	if len(matches) < 3 {
		// If page pattern is not found, assume just 1 page
		matches = []string{"", "1", "1"}
	}

	maxPageCount, err := strconv.Atoi(matches[2])
	if err != nil {
		maxPageCount = 1
	}

	// Parse words out of the first page
	u.parsePageForWords(area, bodyDoc, areaLink)

	// Check subsequent pages
	for page := 1; page < maxPageCount; page++ {
		startVal := page * Steps
		urlWithPagination := BaseURL + strings.TrimSuffix(areaLink, ".html") + fmt.Sprintf("?start=%d", startVal)

		respX, errX := http.Get(urlWithPagination)
		if errX != nil {
			return errX
		}
		defer respX.Body.Close()

		if respX.StatusCode != http.StatusOK {
			return fmt.Errorf("failed to fetch area page '%s', status: %d", urlWithPagination, respX.StatusCode)
		}

		docX, errX := goquery.NewDocumentFromReader(respX.Body)
		if errX != nil {
			return errX
		}

		u.parsePageForWords(area, docX, areaLink)
	}

	return nil
}

func (u *UDBScraper) parsePageForWords(area string, doc *goquery.Document, areaLink string) {
	doc.Find(fmt.Sprintf("a[href^='%s']", strings.TrimSuffix(areaLink, ".html"))).Each(func(_ int, s *goquery.Selection) {
		link, exists := s.Attr("href")
		if !exists {
			return
		}
		link = strings.TrimSpace(link)
		text := strings.TrimSpace(s.Text())
		text = strings.ReplaceAll(text, "'", "")
		if !strings.HasSuffix(link, ".html") || strings.Count(link, "/") < 4 {
			return
		}

		u.wordURLs[text] = link
		if _, ok := u.wordsInArea[area]; !ok {
			u.wordsInArea[area] = make(map[string]bool)
		}
		u.wordsInArea[area][text] = true
	})
}

// fetchArticleForWord replicates the Python fetch_article_for_word(word).
func (u *UDBScraper) fetchArticleForWord(word string) (string, error) {
	link, ok := u.wordURLs[word]
	if !ok {
		return "", errors.New("word not found in wordURLs")
	}

	resp, err := http.Get(BaseURL + link)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to fetch word page '%s', status: %d", link, resp.StatusCode)
	}

	bodyBytes := new(strings.Builder)
	_, _ = io.Copy(bodyBytes, resp.Body)

	return bodyBytes.String(), nil
}

// extractDefinition returns just the first block of meaningful text.
func (u *UDBScraper) extractDefinition(article string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(article))
	if err != nil {
		return ""
	}

	articleBody := doc.Find("div.com-content-article__body")
	if articleBody.Length() == 0 {
		return ""
	}

	// Remove <em> tags
	articleBody.Find("em").Each(func(i int, s *goquery.Selection) {
		s.Remove()
	})

	blockLevelTags := map[string]bool{
		"p": true, "div": true, "section": true, "article": true, "ol": true, "ul": true, "li": true,
		"table": true, "tr": true, "td": true, "blockquote": true,
		"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	}

	var chunkParts []string

	// GoQuery doesn’t offer a flat iteration over top-level children as easily as Python’s, so we do:
	articleBody.Contents().Each(func(i int, sel *goquery.Selection) {
		if goquery.NodeName(sel) == "#text" {
			textVal := strings.TrimSpace(sel.Text())
			if textVal != "" {
				chunkParts = append(chunkParts, textVal)
			}
		} else {
			tagName := goquery.NodeName(sel)
			if tagName == "br" {
				return
			}
			if blockLevelTags[tagName] {
				textVal := strings.TrimSpace(sel.Text())
				if textVal != "" {
					// If we find block-level text, take it and break out
					if len(chunkParts) == 0 {
						chunkParts = append(chunkParts, textVal)
					}
				}
			} else {
				textVal := strings.TrimSpace(sel.Text())
				if textVal != "" {
					chunkParts = append(chunkParts, textVal)
				}
			}
		}
	})

	return strings.Join(chunkParts, " ")
}

// GetAllWords ensures the data is up-to-date and returns a list of all words across all areas.
func (u *UDBScraper) GetAllWords() ([]string, error) {
	if err := u.EnsureUpToDate(); err != nil {
		return nil, err
	}
	var allWords []string
	for _, wordSet := range u.wordsInArea {
		for w := range wordSet {
			allWords = append(allWords, w)
		}
	}
	return allWords, nil
}

// GetDefinition ensures data is up-to-date, then fetches the definition for the given word.
func (u *UDBScraper) GetDefinition(word string) (string, string, error) {
	if err := u.EnsureUpToDate(); err != nil {
		return "", "", err
	}
	article, err := u.fetchArticleForWord(word)
	if err != nil {
		return "", "", err
	}
	return u.extractDefinition(article), u.wordURLs[word], nil
}

// SearchWords ensures data is up-to-date, then returns words that start with the given query.
func (u *UDBScraper) SearchWords(query string) ([]string, error) {
	if err := u.EnsureUpToDate(); err != nil {
		return nil, err
	}
	q := strings.ToLower(strings.TrimSpace(query))
	var results []string
	for w := range u.wordURLs {
		if strings.HasPrefix(strings.ToLower(w), q) {
			results = append(results, w)
		}
	}
	return results, nil
}
