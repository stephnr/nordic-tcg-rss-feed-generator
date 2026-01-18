package main

import (
	"log"
	"net/http"
	"time"

	"github.com/GoogleCloudPlatform/functions-framework-go/functions"
	"github.com/gorilla/feeds"
)

var Creators = map[string][]string{
	"instagram": {"combatglue"},
	"threads":   {"combatglue"},
	"tiktok":    {"combatglue"},
	"twitch":    {"combatglue"},
	"youtube":   {"combatglue"},
}

func rssFeed(w http.ResponseWriter, r *http.Request) {
	now := time.Now()

	// Create a new feed
	feed := &feeds.Feed{
		Title:       "Social RSS Feed Generator",
		Link:        &feeds.Link{Href: "https://example.com/rss"},
		Description: "A simple RSS feed generator for social media content",
		Author:      &feeds.Author{Name: "RSS Generator", Email: "rss@example.com"},
		Created:     now,
	}

	// Add some sample items
	feed.Items = []*feeds.Item{
		{
			Title:       "Sample Post 1",
			Link:        &feeds.Link{Href: "https://example.com/post1"},
			Description: "This is a sample social media post.",
			Author:      &feeds.Author{Name: "User1"},
			Created:     now.Add(-time.Hour),
		},
		{
			Title:       "Sample Post 2",
			Link:        &feeds.Link{Href: "https://example.com/post2"},
			Description: "Another sample post with more content.",
			Author:      &feeds.Author{Name: "User2"},
			Created:     now.Add(-2 * time.Hour),
		},
		{
			Title:       "Sample Post 3",
			Link:        &feeds.Link{Href: "https://example.com/post3"},
			Description: "Third sample post in the feed.",
			Author:      &feeds.Author{Name: "User3"},
			Created:     now.Add(-3 * time.Hour),
		},
	}

	// Generate RSS
	rss, err := feed.ToRss()
	if err != nil {
		log.Printf("Error generating RSS: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Set content type and write response
	w.Header().Set("Content-Type", "application/rss+xml")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(rss))
}

func init() {
	functions.HTTP("RSSFeed", rssFeed)
}

func main() {
	// This will be ignored when deployed to Cloud Functions
}
