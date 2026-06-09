package helpers

import (
	"os"
	"strings"
)

func EnforceHTTP(url string) string {
	if !strings.HasPrefix(url, "https://") {
		url = strings.Replace(url, "http://", "https://", 1)
	}
	return url
}

func RemoveDomainError(url string) bool {
	// check if url contains the domain of the service
	// this is to prevent infinite loop when resolving url
	if strings.Contains(url, os.Getenv("DOMAIN")) {
		return true
	}

	newURL := strings.Replace(url, "http://", "", 1)
	newURL = strings.Replace(newURL, "https://", "", 1)
	newURL = strings.Replace(newURL, "www.", "", 1)
	newURL = strings.Split(newURL, "/")[0]

	if newURL == os.Getenv("DOMAIN") {
		return false
	}
	return true
}
