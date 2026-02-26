package earthquake_ign

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Earthquake struct {
	DateTime  time.Time
	Magnitude float64
	Location  string
	Lat       float64
	Long      float64
	Depth     float64
	EventID   string
}

const earthquakeURL = "https://www.ign.es/web/ign/portal/ultimos-terremotos/-/ultimos-terremotos/get10dias"

var (
	cellRegex = regexp.MustCompile(`<td[^>]*>(.*?)</td>`)
	tagRegex  = regexp.MustCompile(`<[^>]+>`)
)

var myClient = &http.Client{Timeout: 15 * time.Second}

func FetchEarthquakes() ([]Earthquake, error) {
	r, err := myClient.Get(earthquakeURL)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}

	return parseHTML(string(body))
}

func parseHTML(html string) ([]Earthquake, error) {
	cells := cellRegex.FindAllStringSubmatch(html, -1)

	var earthquakes []Earthquake
	// Each earthquake row = 12 cells:
	// [0] eventID, [1] date, [2] UTC time, [3] local time,
	// [4] lat, [5] long, [6] depth, [7] magnitude,
	// [8] mag type, [9] intensity, [10] location, [11] info link
	for i := 0; i+11 < len(cells); i += 12 {
		eventID := cleanCell(cells[i][1])
		dateStr := cleanCell(cells[i+1][1])
		timeStr := cleanCell(cells[i+2][1])
		latStr := cleanCell(cells[i+4][1])
		longStr := cleanCell(cells[i+5][1])
		depthStr := cleanCell(cells[i+6][1])
		magStr := cleanCell(cells[i+7][1])
		location := cleanCell(cells[i+10][1])

		mag, _ := strconv.ParseFloat(magStr, 64)
		lat, _ := strconv.ParseFloat(latStr, 64)
		long, _ := strconv.ParseFloat(longStr, 64)
		depth, _ := strconv.ParseFloat(depthStr, 64)
		dt := parseDateTime(dateStr, timeStr)

		earthquakes = append(earthquakes, Earthquake{
			EventID:   eventID,
			DateTime:  dt,
			Magnitude: mag,
			Location:  location,
			Lat:       lat,
			Long:      long,
			Depth:     depth,
		})
	}

	return earthquakes, nil
}

func cleanCell(s string) string {
	s = tagRegex.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "&nbsp;", "")
	s = strings.ReplaceAll(s, "&amp;", "&")
	return strings.TrimSpace(s)
}

func parseDateTime(date, t string) time.Time {
	combined := date + " " + t
	for _, layout := range []string{"02/01/2006 15:04:05", "02/01/2006 3:04:05", "2/01/2006 15:04:05", "2/01/2006 3:04:05"} {
		parsed, err := time.Parse(layout, combined)
		if err == nil {
			return parsed
		}
	}
	return time.Time{}
}

type Region int

const (
	RegionCanarias     Region = iota
	RegionAndalucia
	RegionMediterraneo
	RegionAtlantico
	RegionOtras
)

func ClassifyRegion(eq Earthquake) Region {
	loc := strings.ToLower(eq.Location)

	switch {
	case strings.Contains(loc, "canarias") ||
		strings.Contains(loc, "tenerife") ||
		strings.Contains(loc, "gran canaria") ||
		strings.Contains(loc, "lanzarote") ||
		strings.Contains(loc, "fuerteventura") ||
		strings.Contains(loc, "la palma") ||
		strings.Contains(loc, "la gomera") ||
		strings.Contains(loc, "el hierro") ||
		(eq.Lat >= 27.0 && eq.Lat <= 30.0 && eq.Long >= -19.0 && eq.Long <= -13.0):
		return RegionCanarias

	case strings.Contains(loc, "andaluc") ||
		strings.Contains(loc, "granada") ||
		strings.Contains(loc, "málaga") ||
		strings.Contains(loc, "malaga") ||
		strings.Contains(loc, "almería") ||
		strings.Contains(loc, "almeria") ||
		strings.Contains(loc, "jaén") ||
		strings.Contains(loc, "jaen") ||
		strings.Contains(loc, "cádiz") ||
		strings.Contains(loc, "cadiz") ||
		strings.Contains(loc, "sevilla") ||
		strings.Contains(loc, "córdoba") ||
		strings.Contains(loc, "cordoba") ||
		strings.Contains(loc, "huelva") ||
		strings.Contains(loc, "alborán") ||
		strings.Contains(loc, "alboran"):
		return RegionAndalucia

	case strings.Contains(loc, "mediterrán") ||
		strings.Contains(loc, "mediterran") ||
		strings.Contains(loc, "valencia") ||
		strings.Contains(loc, "alicante") ||
		strings.Contains(loc, "murcia") ||
		strings.Contains(loc, "cataluñ") ||
		strings.Contains(loc, "catalun") ||
		strings.Contains(loc, "barcelona") ||
		strings.Contains(loc, "baleares") ||
		strings.Contains(loc, "mallorca") ||
		strings.Contains(loc, "ibiza"):
		return RegionMediterraneo

	case strings.Contains(loc, "atlántic") ||
		strings.Contains(loc, "atlantic") ||
		strings.Contains(loc, "galicia") ||
		strings.Contains(loc, "asturias") ||
		strings.Contains(loc, "cantabria") ||
		strings.Contains(loc, "país vasco") ||
		strings.Contains(loc, "pais vasco"):
		return RegionAtlantico

	default:
		return RegionOtras
	}
}

func RegionDisplayName(r Region) string {
	switch r {
	case RegionCanarias:
		return "Canarias"
	case RegionAndalucia:
		return "Andalucía"
	case RegionMediterraneo:
		return "Mediterráneo"
	case RegionAtlantico:
		return "Atlántico"
	case RegionOtras:
		return "Otras"
	default:
		return "Desconocida"
	}
}

func RegionCallbackName(r Region) string {
	switch r {
	case RegionCanarias:
		return "canarias"
	case RegionAndalucia:
		return "andalucia"
	case RegionMediterraneo:
		return "mediterraneo"
	case RegionAtlantico:
		return "atlantico"
	case RegionOtras:
		return "otras"
	default:
		return "otras"
	}
}

func RegionFromCallback(s string) Region {
	switch s {
	case "canarias":
		return RegionCanarias
	case "andalucia":
		return RegionAndalucia
	case "mediterraneo":
		return RegionMediterraneo
	case "atlantico":
		return RegionAtlantico
	case "otras":
		return RegionOtras
	default:
		return RegionOtras
	}
}

func AllRegions() []Region {
	return []Region{RegionCanarias, RegionAndalucia, RegionMediterraneo, RegionAtlantico, RegionOtras}
}

func SeverityEmoji(mag float64) string {
	switch {
	case mag >= 5:
		return "🔴"
	case mag >= 4:
		return "🟠"
	case mag >= 3:
		return "🟡"
	default:
		return "🟢"
	}
}

func FormatMagnitude(mag float64) string {
	return fmt.Sprintf("%.1f", mag)
}
