package format

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Location struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
	Distance  *int     `json:"distance"`
}

type Line struct {
	Name        string `json:"name"`
	Product     string `json:"product"`
	ProductName string `json:"productName"`
	Mode        string `json:"mode"`
}

type Stopover struct {
	When            string   `json:"when"`
	PlannedWhen     string   `json:"plannedWhen"`
	Delay           *int     `json:"delay"`
	Platform        string   `json:"platform"`
	PlannedPlatform string   `json:"plannedPlatform"`
	Cancelled       bool     `json:"cancelled"`
	Direction       string   `json:"direction"`
	Line            Line     `json:"line"`
	Stop            Location `json:"stop"`
}

type JourneysResponse struct {
	Journeys []Journey `json:"journeys"`
}

// Price represents ticket pricing info.
type Price struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	Hint     *string `json:"hint"`
}

type Journey struct {
	Legs      []Leg  `json:"legs"`
	Transfers *int   `json:"transfers"`
	Price     *Price `json:"price"`
}

type Leg struct {
	Origin             *Location `json:"origin"`
	Destination        *Location `json:"destination"`
	Departure          string    `json:"departure"`
	PlannedDep         string    `json:"plannedDeparture"`
	DepartureDelay     *int      `json:"departureDelay"`
	Arrival            string    `json:"arrival"`
	PlannedArr         string    `json:"plannedArrival"`
	ArrivalDelay       *int      `json:"arrivalDelay"`
	Line               *Line     `json:"line"`
	Direction          string    `json:"direction"`
	Walking            bool      `json:"walking"`
	Distance           *int      `json:"distance"`
	DeparturePlatform  string    `json:"departurePlatform"`
	ArrivalPlatform    string    `json:"arrivalPlatform"`
	PlannedDepPlatform string    `json:"plannedDeparturePlatform"`
	PlannedArrPlatform string    `json:"plannedArrivalPlatform"`
}

type TripResponse struct {
	Trip Trip `json:"trip"`
}

type Trip struct {
	Line      Line       `json:"line"`
	Stopovers []TripStop `json:"stopovers"`
}

type TripStop struct {
	Stop             Location `json:"stop"`
	Arrival          string   `json:"arrival"`
	PlannedArrival   string   `json:"plannedArrival"`
	Departure        string   `json:"departure"`
	PlannedDeparture string   `json:"plannedDeparture"`
	Platform         string   `json:"platform"`
	PlannedPlatform  string   `json:"plannedPlatform"`
}

type RadarResponse struct {
	Movements []Movement `json:"movements"`
}

type Movement struct {
	Line      Line     `json:"line"`
	Direction string   `json:"direction"`
	Location  Position `json:"location"`
}

type Position struct {
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

type stopoversEnvelope struct {
	Departures []Stopover `json:"departures"`
	Arrivals   []Stopover `json:"arrivals"`
	Stopovers  []Stopover `json:"stopovers"`
}

// LocationsPlain formats /locations responses into line-based text.
func LocationsPlain(data []byte, withHeader bool) (string, error) {
	var locations []Location
	if err := json.Unmarshal(data, &locations); err != nil {
		return "", err
	}
	if len(locations) == 0 {
		if withHeader {
			return "no results\n", nil
		}
		return "", nil
	}
	var b strings.Builder
	if withHeader {
		b.WriteString("id\tname\ttype\tlatitude\tlongitude\tdistance_m\n")
	}
	for _, loc := range locations {
		b.WriteString(fmt.Sprintf("%s\t%s\t%s\t%s\t%s\t%s\n",
			loc.ID,
			loc.Name,
			loc.Type,
			formatFloat(loc.Latitude),
			formatFloat(loc.Longitude),
			formatInt(loc.Distance),
		))
	}
	return b.String(), nil
}

// StopoversPlain formats departures/arrivals into line-based text.
func StopoversPlain(data []byte, withHeader bool) (string, error) {
	stopovers, err := parseStopovers(data)
	if err != nil {
		return "", err
	}
	if len(stopovers) == 0 {
		if withHeader {
			return "no results\n", nil
		}
		return "", nil
	}
	var b strings.Builder
	if withHeader {
		b.WriteString("time\tline\tdirection\tplatform\tdelay\tstatus\n")
	}
	for _, s := range stopovers {
		timeValue := pickTime(s.When, s.PlannedWhen)
		platform := pickString(s.Platform, s.PlannedPlatform)
		status := "-"
		if s.Cancelled {
			status = "cancelled"
		}
		b.WriteString(fmt.Sprintf("%s\t%s\t%s\t%s\t%s\t%s\n",
			timeValue,
			s.Line.Name,
			s.Direction,
			platform,
			formatDelay(s.Delay),
			status,
		))
	}
	return b.String(), nil
}

// JourneysPlain formats /journeys responses into line-based text.
func JourneysPlain(data []byte, withHeader bool) (string, error) {
	var resp JourneysResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", err
	}
	if len(resp.Journeys) == 0 {
		if withHeader {
			return "no results\n", nil
		}
		return "", nil
	}
	var b strings.Builder
	if withHeader {
		b.WriteString("departure\torigin\tarrival\tdestination\ttransfers\tprice\n")
	}
	for _, journey := range resp.Journeys {
		if len(journey.Legs) == 0 {
			continue
		}
		first := journey.Legs[0]
		last := journey.Legs[len(journey.Legs)-1]
		origin := locationName(first.Origin)
		destination := locationName(last.Destination)
		departure := pickTime(first.Departure, first.PlannedDep)
		arrival := pickTime(last.Arrival, last.PlannedArr)
		price := formatPrice(journey.Price)
		transfers := getTransferCount(journey)
		b.WriteString(fmt.Sprintf("%s\t%s\t%s\t%s\t%d\t%s\n",
			departure,
			origin,
			arrival,
			destination,
			transfers,
			price,
		))
	}
	return b.String(), nil
}

// JourneysHuman formats /journeys responses into detailed human-readable text.
func JourneysHuman(data []byte) (string, error) {
	var resp JourneysResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", err
	}
	if len(resp.Journeys) == 0 {
		return "no results\n", nil
	}
	var b strings.Builder
	for i, journey := range resp.Journeys {
		if len(journey.Legs) == 0 {
			continue
		}

		first := journey.Legs[0]
		last := journey.Legs[len(journey.Legs)-1]
		origin := locationName(first.Origin)
		destination := locationName(last.Destination)
		depTime := pickTime(first.Departure, first.PlannedDep)
		arrTime := pickTime(last.Arrival, last.PlannedArr)
		duration := formatDuration(depTime, arrTime)
		price := formatPrice(journey.Price)

		b.WriteString("═══════════════════════════════════════════════════════════════════════════════\n")
		b.WriteString(fmt.Sprintf("Journey %d: %s → %s\n", i+1, origin, destination))
		b.WriteString("───────────────────────────────────────────────────────────────────────────────\n")
		b.WriteString(fmt.Sprintf("  Departure: %s    Arrival: %s    Duration: %s\n", formatTimeShort(depTime), formatTimeShort(arrTime), duration))
		transfers := getTransferCount(journey)
		b.WriteString(fmt.Sprintf("  Transfers: %d", transfers))
		if price != "-" {
			b.WriteString(fmt.Sprintf("    Price: %s", price))
		}
		b.WriteString("\n")
		b.WriteString("───────────────────────────────────────────────────────────────────────────────\n")

		for j, leg := range journey.Legs {
			legOrigin := locationName(leg.Origin)
			legDest := locationName(leg.Destination)
			legDep := pickTime(leg.Departure, leg.PlannedDep)
			legArr := pickTime(leg.Arrival, leg.PlannedArr)
			depPlatform := pickString(leg.DeparturePlatform, leg.PlannedDepPlatform)
			arrPlatform := pickString(leg.ArrivalPlatform, leg.PlannedArrPlatform)

			if leg.Walking {
				walkDist := ""
				if leg.Distance != nil {
					walkDist = fmt.Sprintf(" (%dm)", *leg.Distance)
				}
				b.WriteString(fmt.Sprintf("  🚶 Walk%s\n", walkDist))
				b.WriteString(fmt.Sprintf("     %s → %s\n", legOrigin, legDest))
			} else {
				lineName := "-"
				lineProduct := ""
				if leg.Line != nil {
					lineName = leg.Line.Name
					if leg.Line.Product != "" {
						lineProduct = fmt.Sprintf(" (%s)", leg.Line.Product)
					}
				}
				direction := leg.Direction
				if direction == "" {
					// Use destination as fallback when direction is not provided
					direction = "towards " + legDest
				}

				b.WriteString(fmt.Sprintf("  🚆 %s%s → %s\n", lineName, lineProduct, direction))
				b.WriteString(fmt.Sprintf("     Dep: %s from %s", formatTimeShort(legDep), legOrigin))
				if depPlatform != "-" {
					b.WriteString(fmt.Sprintf(" [Platform %s]", depPlatform))
				}
				depDelay := formatDelayInline(leg.DepartureDelay)
				if depDelay != "" {
					b.WriteString(fmt.Sprintf(" %s", depDelay))
				}
				b.WriteString("\n")

				b.WriteString(fmt.Sprintf("     Arr: %s at   %s", formatTimeShort(legArr), legDest))
				if arrPlatform != "-" {
					b.WriteString(fmt.Sprintf(" [Platform %s]", arrPlatform))
				}
				arrDelay := formatDelayInline(leg.ArrivalDelay)
				if arrDelay != "" {
					b.WriteString(fmt.Sprintf(" %s", arrDelay))
				}
				b.WriteString("\n")
			}

			// Show transfer info if not the last leg
			if j < len(journey.Legs)-1 {
				nextLeg := journey.Legs[j+1]
				transferDur := formatDuration(leg.Arrival, nextLeg.Departure)
				if transferDur != "" && !nextLeg.Walking && !leg.Walking {
					b.WriteString(fmt.Sprintf("     ─── Transfer: %s ───\n", transferDur))
				}
			}
		}
	}
	b.WriteString("═══════════════════════════════════════════════════════════════════════════════\n")
	return b.String(), nil
}

// TripPlain formats /trips/{id} responses into line-based text.
func TripPlain(data []byte, withHeader bool) (string, error) {
	var resp TripResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", err
	}
	if len(resp.Trip.Stopovers) == 0 {
		if withHeader {
			return "no results\n", nil
		}
		return "", nil
	}
	var b strings.Builder
	if withHeader {
		b.WriteString("line\tstop\tarrival\tdeparture\tplatform\n")
	}
	for _, stop := range resp.Trip.Stopovers {
		arrival := pickTime(stop.Arrival, stop.PlannedArrival)
		departure := pickTime(stop.Departure, stop.PlannedDeparture)
		platform := pickString(stop.Platform, stop.PlannedPlatform)
		b.WriteString(fmt.Sprintf("%s\t%s\t%s\t%s\t%s\n",
			resp.Trip.Line.Name,
			stop.Stop.Name,
			arrival,
			departure,
			platform,
		))
	}
	return b.String(), nil
}

// RadarPlain formats /radar responses into line-based text.
func RadarPlain(data []byte, withHeader bool) (string, error) {
	var resp RadarResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", err
	}
	if len(resp.Movements) == 0 {
		if withHeader {
			return "no results\n", nil
		}
		return "", nil
	}
	var b strings.Builder
	if withHeader {
		b.WriteString("line\tdirection\tlatitude\tlongitude\n")
	}
	for _, movement := range resp.Movements {
		b.WriteString(fmt.Sprintf("%s\t%s\t%s\t%s\n",
			movement.Line.Name,
			movement.Direction,
			formatFloat(movement.Location.Latitude),
			formatFloat(movement.Location.Longitude),
		))
	}
	return b.String(), nil
}

func formatFloat(value *float64) string {
	if value == nil {
		return "-"
	}
	return fmt.Sprintf("%.6f", *value)
}

func formatInt(value *int) string {
	if value == nil {
		return "-"
	}
	return fmt.Sprintf("%d", *value)
}

func formatDelay(delay *int) string {
	if delay == nil {
		return "-"
	}
	if *delay == 0 {
		return "0m"
	}
	if *delay%60 == 0 {
		return fmt.Sprintf("%+dm", *delay/60)
	}
	return fmt.Sprintf("%+ds", *delay)
}

func pickString(primary, fallback string) string {
	if strings.TrimSpace(primary) != "" {
		return primary
	}
	if strings.TrimSpace(fallback) != "" {
		return fallback
	}
	return "-"
}

func pickTime(primary, fallback string) string {
	if strings.TrimSpace(primary) != "" {
		return primary
	}
	if strings.TrimSpace(fallback) != "" {
		return fallback
	}
	return "-"
}

func locationName(loc *Location) string {
	if loc == nil {
		return "-"
	}
	if strings.TrimSpace(loc.Name) != "" {
		return loc.Name
	}
	return loc.ID
}

func parseStopovers(data []byte) ([]Stopover, error) {
	var stopovers []Stopover
	if err := json.Unmarshal(data, &stopovers); err == nil {
		return stopovers, nil
	} else {
		var env stopoversEnvelope
		if errEnv := json.Unmarshal(data, &env); errEnv == nil {
			if env.Departures != nil {
				return env.Departures, nil
			}
			if env.Arrivals != nil {
				return env.Arrivals, nil
			}
			if env.Stopovers != nil {
				return env.Stopovers, nil
			}
		}
		return nil, err
	}
}

func formatPrice(price *Price) string {
	if price == nil {
		return "-"
	}
	if price.Amount == 0 {
		return "-"
	}
	return fmt.Sprintf("%.2f %s", price.Amount, price.Currency)
}

func formatDuration(startStr, endStr string) string {
	if startStr == "" || endStr == "" || startStr == "-" || endStr == "-" {
		return ""
	}
	start, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		return ""
	}
	end, err := time.Parse(time.RFC3339, endStr)
	if err != nil {
		return ""
	}
	dur := end.Sub(start)
	if dur < 0 {
		return ""
	}
	hours := int(dur.Hours())
	minutes := int(dur.Minutes()) % 60
	if hours > 0 {
		return fmt.Sprintf("%dh%02dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

func formatTimeShort(timeStr string) string {
	if timeStr == "" || timeStr == "-" {
		return "-"
	}
	t, err := time.Parse(time.RFC3339, timeStr)
	if err != nil {
		return timeStr
	}
	return t.Format("15:04")
}

func formatDelayInline(delay *int) string {
	if delay == nil || *delay == 0 {
		return ""
	}
	if *delay%60 == 0 {
		return fmt.Sprintf("(%+dm)", *delay/60)
	}
	return fmt.Sprintf("(%+ds)", *delay)
}

// getTransferCount returns the number of transfers for a journey.
// If the API provides a transfer count, it's used directly.
// Otherwise, it's calculated as the number of non-walking legs minus 1.
func getTransferCount(journey Journey) int {
	if journey.Transfers != nil {
		return *journey.Transfers
	}
	// Count non-walking legs when API doesn't provide transfers
	count := 0
	for _, leg := range journey.Legs {
		if !leg.Walking {
			count++
		}
	}
	if count > 0 {
		return count - 1
	}
	return 0
}
