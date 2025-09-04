package handler

import (
	"compress/gzip"
	"crypto/sha1"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const targetURL = "https://api.podcastindex.org/api/1.0/podcasts/bymedium"

func generateAuthHeader(apiKey, apiSecret, timestamp string) string {
	// Create the input string for hashing
	input := apiKey + apiSecret + timestamp

	// Create SHA1 hash
	hasher := sha1.New()
	hasher.Write([]byte(input))
	hash := hex.EncodeToString(hasher.Sum(nil))

	return hash
}

// Handler - our main function handler
func Handler(w http.ResponseWriter, r *http.Request) {
	apiKey := os.Getenv("PODCAST_INDEX_API_KEY")
	apiSecret := os.Getenv("PODCAST_INDEX_API_SECRET")

	if apiKey == "" || apiSecret == "" {
		http.Error(w, "PODCAST_INDEX_API_KEY or PODCAST_INDEX_API_SECRET not configured", http.StatusInternalServerError)
		return
	}

	// Create timestamp for x-auth-date
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)

	// Generate authorization header
	authHeader := generateAuthHeader(apiKey, apiSecret, timestamp)

	// Create HTTP client
	client := &http.Client{}
	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Add query parameters
	q := req.URL.Query()
	q.Add("medium", "music")
	q.Add("val", "lightning")
	q.Add("max", "100")
	req.URL.RawQuery = q.Encode()

	// Add headers
	req.Header.Set("User-Agent", "V4V Player App (ericpp@gmail.com)")
	req.Header.Set("X-Auth-Key", apiKey)
	req.Header.Set("X-Auth-Date", timestamp)
	req.Header.Set("Authorization", authHeader)

	// Make the request
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// Copy status code and headers
	w.Header().Set("Content-Type", "application/json")

	// Check if client accepts gzip encoding
	acceptEncoding := r.Header.Get("Accept-Encoding")
	supportsGzip := strings.Contains(strings.ToLower(acceptEncoding), "gzip")

	if supportsGzip {
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(resp.StatusCode)

		// Create gzip writer
		gz := gzip.NewWriter(w)
		defer gz.Close()

		// Stream and compress the response body
		_, err = io.Copy(gz, resp.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		w.WriteHeader(resp.StatusCode)

		// Stream uncompressed response body
		_, err = io.Copy(w, resp.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}
