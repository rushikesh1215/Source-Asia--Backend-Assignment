package helper

import "net/url"

func ValidateURLs(urls []string) bool {

	for _, rawURL := range urls {

		if len(rawURL) > 2048 {
			return false
		}

		parsedURL, err := url.Parse(rawURL)

		if err != nil {
			return false
		}

		if parsedURL.Scheme != "http" &&
			parsedURL.Scheme != "https" {
			return false
		}
	}
	return true
}