package chart_test

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"tuvi/internal/chart"
)

func ExampleGet() {
	client := &http.Client{}

	endpoint := "https://tuvi.cohoc.net/Core.html"
	fullName := "TuDo"
	isGregorianDate := 1    // 1: Dương lịch, 0: Âm lịch
	isMale := 1             // 1: Nam, 0: Nữ
	earthlyBranchIndex := 0 // Non-zero if `isGregorianDate` == 0
	birthDay := 14
	birthMonth := 3
	birthYear := 2000
	themeId := 0
	showLuuThaiTue := 1 // 1: Có Lưu Thái Tuế, 0: Không có
	birthHour := 15
	birthMinute := 45
	chartLayoutId := 0
	targetYear := 2025
	autoPlaceTuHoa := 1
	showFourHoa := 1
	showOtherLuuStars := 1

	url := fmt.Sprintf(
		"%s?&hoten=%s&isDuong=%d&isNam=%d&gio=%d&ngay=%d&thang=%d&nam=%d&mau=%d&luuthaitue=%d&gioDH=%d&gioDM=%d&kieuls=%d&namHan=%d&anTuHoa=%d&check4Hoa=%d&checkLuuKhac=%d",
		endpoint, fullName, isGregorianDate, isMale, earthlyBranchIndex, birthDay, birthMonth, birthYear, themeId, showLuuThaiTue, birthHour, birthMinute, chartLayoutId, targetYear, autoPlaceTuHoa, showFourHoa, showOtherLuuStars,
	)

	// Create a new GET request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatal("Error creating request", "error", err)
	}

	// Send the request
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal("Error sending request", "error", err)
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal("Error reading response body", "error", err)
	}

	// If has StatusCode, return error
	if resp.StatusCode != http.StatusOK {
		log.Fatal("Error response status: ", resp.StatusCode)
	}

	// Parse the JSON response
	var parsedResp chart.Chart
	err = json.Unmarshal(body, &parsedResp)
	if err != nil {
		log.Fatal("Error parsing JSON", "error", err)
	}

	fmt.Printf("Parsed response: %+v\n", parsedResp)

	fmt.Printf("Done")
	// Output: Done
}
