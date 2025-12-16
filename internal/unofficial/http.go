package unofficial

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

const detailsUrl = "https://www.dbschenker.com/nges-portal/api/public/tracking-public/shipments/land/%s"
const queryUrl = "https://www.dbschenker.com/nges-portal/api/public/tracking-public/shipments?query=%s"

// GetPuzzleForQuery fetches the captcha puzzle for querying given reference number (QuerySttNumber).
func GetPuzzleForQuery(referenceNumber string) (string, error) {
	url := fmt.Sprintf(queryUrl, referenceNumber)
	return getPuzzleForUrl(url)
}

// GetPuzzleForDetails fetches the captcha puzzle for getting details for given stt number (GetPackageDetails).
func GetPuzzleForDetails(stt string) (string, error) {
	url := fmt.Sprintf(detailsUrl, stt)
	return getPuzzleForUrl(url)
}

// QuerySttNumber fetches the stt number for a given reference number that can be of different format.
// Requires a valid captcha solution (can be obtained from GetPuzzleForQuery and solved with SolveCaptcha)
func QuerySttNumber(reference string, captchaSolution string) (string, error) {
	url := fmt.Sprintf(queryUrl, reference)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")
	req.Header.Set("Captcha-Solution", captchaSolution)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("reference not found")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result ReferenceQueryResponse
	err = json.Unmarshal(body, &result)
	if err != nil {
		return "", err
	}

	if len(result.Result) == 0 {
		return "", errors.New("reference not found")
	}

	return result.Result[0].Id, nil
}

// GetPackageDetails fetches the details for a given stt number.
// Requires a valid captcha solution (can be obtained from GetPuzzleForDetails and solved with SolveCaptcha)
func GetPackageDetails(stt string, captchaSolution string) (TrackingResponse, error) {
	url := fmt.Sprintf(detailsUrl, stt)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return TrackingResponse{}, err
	}

	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")
	req.Header.Set("Captcha-Solution", captchaSolution)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return TrackingResponse{}, err
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return TrackingResponse{}, err
	}

	var result TrackingResponse
	err = json.Unmarshal(body, &result)
	if err != nil {
		return TrackingResponse{}, err
	}

	return result, nil
}

// getPuzzleForUrl fetches the captcha puzzle from "Captcha-Puzzle" for given url.
// Returns an error if no puzzle header is found or if the request fails.
func getPuzzleForUrl(url string) (string, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br, zstd")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	puzzle := resp.Header.Get("Captcha-Puzzle")
	if puzzle == "" {
		return "", fmt.Errorf("no puzzle header found")
	}

	return puzzle, nil
}
