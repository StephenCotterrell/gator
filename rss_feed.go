package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
)

func fetchFeed(s *state, ctx context.Context, feedURL string) (feed *RSSFeed, err error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "gator")

	res, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := res.Body.Close(); err == nil && closeErr != nil {
			err = closeErr
		}
	}()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s: %s", res.Status, string(body))
	}

	var parsedFeed RSSFeed

	if err := xml.Unmarshal(body, &parsedFeed); err != nil {
		return nil, err
	}

	parsedFeed.Channel.Title = html.UnescapeString(parsedFeed.Channel.Title)
	parsedFeed.Channel.Description = html.UnescapeString(parsedFeed.Channel.Description)
	for i := range parsedFeed.Channel.Item {
		parsedFeed.Channel.Item[i].Title = html.UnescapeString(parsedFeed.Channel.Item[i].Title)
		parsedFeed.Channel.Item[i].Description = html.UnescapeString(parsedFeed.Channel.Item[i].Description)
	}
	return &parsedFeed, nil
}

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}
