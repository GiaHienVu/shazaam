package download

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func requestSpotify(endpoint string) ([]byte, error) {
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("error on making the requestSpotify")
	}

	bearer, err := AccessToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}
	req.Header.Add("Authorization", "Bearer "+bearer)

	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("do requestSpotify failed: %w", err)
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return nil, fmt.Errorf("read body failed: %w", readErr)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		fmt.Printf("HTTP error: %s\nBody: %s\n", resp.Status, string(body))
		return nil, fmt.Errorf("http error: %s", resp.Status)
	}
	return body, nil
}

func requestYoutube(endpoint string) ([]byte, error) {
	client := &http.Client{Timeout: 15 * time.Second}

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	// optional nhưng hữu ích để debug
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	b, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return nil, fmt.Errorf("read body: %w", readErr)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// In đầy đủ body để thấy message kiểu:
		// {"error":{"code":403,"message":"...","errors":[...]}}
		return nil, fmt.Errorf("youtube request failed: status=%d body=%s", resp.StatusCode, string(b))
	}

	return b, nil
}
