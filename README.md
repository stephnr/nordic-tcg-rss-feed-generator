# Social RSS Feed Generator

A simple Go application that generates RSS feeds, useful for aggregating social media content or other feeds. Now compatible with Google Cloud Functions.

## Features

- Generates RSS 2.0 feeds
- Easy to customize with sample items
- Uses the gorilla/feeds library for robust feed generation
- Deployable to Google Cloud Functions

## Prerequisites

- Go 1.19 or later
- For local development: Google Cloud SDK (optional, for deployment)

## Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/yourusername/social-rss-feed-generator.git
   cd social-rss-feed-generator
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

## Usage

### Local Development

To run locally (requires functions-framework binary or modify main.go):

```bash
# If you have functions-framework installed globally
functions-framework --target=RSSFeed

# Or modify main.go to include a local server
```

### Deployment to Google Cloud Functions

1. Build and deploy:
   ```bash
   gcloud functions deploy rss-feed-generator \
     --runtime go121 \
     --trigger-http \
     --allow-unauthenticated \
     --entry-point RSSFeed
   ```

2. The function will be accessible via HTTP and return the RSS feed.

## Customization

Edit `main.go` to customize the feed:

- Change the feed title, description, and link
- Modify or add items to the feed
- Adjust timestamps and authors

## Output

The application generates a valid RSS 2.0 XML feed that can be served via HTTP.

## License

MIT License