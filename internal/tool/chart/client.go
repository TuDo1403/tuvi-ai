package chart

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"tuvi/internal/config"

	"github.com/ethereum/go-ethereum/log"
)

// APIClient handles external chart API communication
type APIClient struct {
	endpoint string
	client   *http.Client
	logger   log.Logger
}

// NewAPIClient creates a new API client
func NewAPIClient(cfg *config.Config) *APIClient {
	return &APIClient{
		endpoint: "https://tuvi.cohoc.net/Core.html",
		client:   &http.Client{},
		logger:   cfg.GetLoggerForComponent("APIClient"),
	}
}

// ChartRequest represents the parameters for chart generation
type ChartRequest struct {
	Name          string
	Solar         int // isDuong - solar calendar flag
	Male          int // isNam - gender (1 for male, 0 for female)
	EarthlyBranch int // gio - hour in earthly branch format
	Day           int // ngay - day
	Month         int // thang - month
	Year          int // nam - year
	Hour          int // gioDH - hour in 24h format
	Minute        int // gioDM - minute
	TargetYear    int // namHan - target year for analysis
}

// FetchChart retrieves chart data from the external API
func (api *APIClient) FetchChart(req ChartRequest) (*RawChartData, error) {
	// URL encode the name parameter properly
	encodedName := url.QueryEscape(req.Name)

	requestURL := fmt.Sprintf(
		"%s?version=20211215&hoten=%s&isDuong=%d&isNam=%d&gio=%d&ngay=%d&thang=%d&nam=%d&mau=%d&luuthaitue=%d&gioDH=%d&gioDM=%d&kieuls=%d&namHan=%d&anTuHoa=%d&check4Hoa=%d&checkLuuKhac=%d",
		api.endpoint, encodedName, req.Solar, req.Male, req.EarthlyBranch, req.Day, req.Month, req.Year, 1, 0, req.Hour, req.Minute, 0, req.TargetYear, 1, 1, 1,
	)

	api.logger.Debug("Requesting chart data", "url", requestURL)

	httpReq, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers from the original curl command
	httpReq.Header.Set("Accept", "*/*")
	httpReq.Header.Set("Accept-Language", "en-US,en;q=0.7")
	httpReq.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36")

	resp, err := api.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		api.logger.Debug("API response", "status", resp.StatusCode, "body", string(body))
		return nil, fmt.Errorf("API returned status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var chartData RawChartData
	if err := json.Unmarshal(body, &chartData); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return &chartData, nil
}
