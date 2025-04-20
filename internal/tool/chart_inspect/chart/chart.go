package chart

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"tuvi/internal/tool/chart_inspect/element"
	"tuvi/internal/tool/chart_inspect/palace"
	"tuvi/internal/tool/chart_inspect/star"
	"tuvi/internal/util"
)

type Chart struct {
	Info struct {
		YingYang          string `json:"AmDuong"`
		AscendantPos      int    `json:"VTMenh"`
		YearHeavenlyStem  int    `json:"CanNam"`
		YearEarthlyBranch int    `json:"ChiNam"`
		SoCuc             int    `json:"SoCuc"`
		HourStemBranch    string `json:"GioCC"`
		DayStemBranch     int    `json:"GioCCNH"`
		NgayCC            string `json:"NgayCC"`
		NgayCCNH          int    `json:"NgayCCNH"`
		ThangCC           string `json:"ThangCC"`
		ThangCCNH         int    `json:"ThangCCNH"`
		Gio               string `json:"Gio"`
		Ngay              int    `json:"Ngay"`
		Thang             int    `json:"Thang"`
		Nam               string `json:"Nam"`
		NguyetHan         string `json:"NguyetHan"`
		Cuc2              int    `json:"Cuc2"`
		TuoiAm            int    `json:"Tuoi"`
		TuoiDuong         int    `json:"Tuoi2"`
		NamHan            string `json:"NamHan"`
		NguHanhHan        int    `json:"NguHanhHan"`
		Cuc               string `json:"Cuc"`
		CucNH             int    `json:"CucNH"`
		MenhCuc           string `json:"MenhCuc"`
		MenhCuc2          int    `json:"MenhCuc2"`
		ChuMenh           string `json:"ChuMenh"`
		ChuThan           string `json:"ChuThan"`
		SaoChuCuc         string `json:"SaoChuCuc"`
		DiemHuyenKhi      string `json:"DiemHuyenKhi"`
		DiemCungKhi       string `json:"DiemCungKhi"`
		LaiNhanCung       string `json:"LaiNhanCung"`
		NguyenThan        string `json:"NguyenThan"`
	} `json:"Info"`
	Palaces []palace.Palace `json:"Cac_cung"`
}

func NewChart(solar, male, chi, hh, mm, DD, MM, YY, showFlyingStars, targetYear, autoPlace4Hoa, show4Hoa, showOtherFlyingStars int) *Chart {
	endpoint := "https://tuvi.cohoc.net/Core.html"
	layoutId := 0
	name := "Anon"

	url := fmt.Sprintf(
		"%s?&hoten=%s&isDuong=%d&isNam=%d&gio=%d&ngay=%d&thang=%d&nam=%d&mau=%d&luuthaitue=%d&gioDH=%d&gioDM=%d&kieuls=%d&namHan=%d&anTuHoa=%d&check4Hoa=%d&checkLuuKhac=%d",
		endpoint, name, solar, male, chi, DD, MM, YY, 0, showFlyingStars, hh, mm, layoutId, targetYear, autoPlace4Hoa, show4Hoa, showOtherFlyingStars,
	)

	client := &http.Client{}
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
	var parsedResp Chart
	err = json.Unmarshal(body, &parsedResp)
	if err != nil {
		log.Fatal("Error parsing JSON", "error", err)
	}

	parsedResp.markTuanTriet()
	return &parsedResp
}

func (c *Chart) PrintAllStars() {
	for _, palace := range c.Palaces {
		stars := palace.GetFixedStars()
		for _, st := range stars {
			if st.Type != nil && *st.Type == star.FlyingStar {
				continue
			}

			var elm string
			switch st.Element {
			case element.WATER:
				elm = "element.WATER"
			case element.WOOD:
				elm = "element.WOOD"
			case element.FIRE:
				elm = "element.FIRE"
			case element.EARTH:
				elm = "element.EARTH"
			case element.METAL:
				elm = "element.METAL"
			default:
				elm = "Unknown"
			}

			var typeStr string
			if st.Type == nil {
				typeStr = "nil"
			} else {
				switch *st.Type {
				case star.FixedStar:
					typeStr = "star.FixedStar"
				case star.FlyingStar:
					typeStr = "star.FlyingStar"
				}
			}
			var highlightStr string
			if st.Highlight != nil {
				highlightStr = fmt.Sprintf("%d", *st.Highlight)
			} else {
				highlightStr = "nil"
			}

			variableName := strings.ReplaceAll(strings.Title(util.RemoveVietnameseAccents(st.Name)), " ", "")

			fmt.Printf("%s = Star{Name: '%s', Element: %s, Type: %s, Highlight: %v, Status: '%s'}\n", variableName, st.Name, elm, typeStr, highlightStr, func() string {
				if st.Status != nil {
					return *st.Status
				}
				if st.Name == "" {
					return "''"
				}
				return "nil"
			}())
		}
	}
}

func (c *Chart) GetCombinations(p palace.Palace) []star.StarCombination {
	supportingPalaces := c.GetSupportingPalaces(p)
	if len(supportingPalaces) != 4 {
		log.Fatalf("Expected 4 supporting palaces, got %d", len(supportingPalaces))
		return nil
	}

	currentStars := supportingPalaces[0].GetFixedStars()
	supportingStars :=
		append(
			supportingPalaces[1].GetFixedStars(),
			supportingPalaces[2].GetFixedStars()...,
		)
	opposingStars := append(currentStars, supportingPalaces[3].GetFixedStars()...)

	return star.FindCombinations(currentStars, opposingStars, supportingStars)
}

func (c *Chart) GetSupportingPalaces(p palace.Palace) []*palace.Palace {
	pIdx := c.indexOf(p)
	if pIdx == -1 {
		return nil
	}

	pCount := len(c.Palaces)
	if pCount != 12 {
		return nil
	}
	opIdx := (pIdx + 6) % pCount

	palaces := []*palace.Palace{
		&c.Palaces[pIdx],
		&c.Palaces[(opIdx+2)%pCount],
		&c.Palaces[(opIdx+pCount-2)%pCount],
		&c.Palaces[opIdx],
	}

	return palaces
}

func (c *Chart) WherePalace(palaceType palace.PalaceType) palace.Palace {
	for i := 0; i < len(c.Palaces); i++ {
		if c.Palaces[i].Name == palaceType.String() {
			return c.Palaces[i]
		}
	}

	return palace.Palace{}
}

func (c *Chart) indexOf(palace palace.Palace) int {
	for i := 0; i < len(c.Palaces); i++ {
		if c.Palaces[i].Name == palace.Name {
			return i
		}
	}

	return -1
}

func (c *Chart) markTuanTriet() {
	for i := 0; i < len(c.Palaces); i++ {
		if c.Palaces[i].Triet == 1 {
			c.Palaces[(i+1)%len(c.Palaces)].Triet = 1
			break
		}
	}

	for i := 0; i < len(c.Palaces); i++ {
		if c.Palaces[i].Tuan == 1 {
			c.Palaces[(i+1)%len(c.Palaces)].Tuan = 1
			break
		}
	}
}
