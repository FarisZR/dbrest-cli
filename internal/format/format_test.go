package format

import (
	"strings"
	"testing"
)

func TestLocationsPlain(t *testing.T) {
	data := []byte(`[{"id":"123","name":"Berlin Hbf","type":"station","latitude":52.525,"longitude":13.369,"distance":120}]`)
	out, err := LocationsPlain(data, true)
	if err != nil {
		t.Fatalf("LocationsPlain error: %v", err)
	}
	expected := "id\tname\ttype\tlatitude\tlongitude\tdistance_m\n" +
		"123\tBerlin Hbf\tstation\t52.525000\t13.369000\t120\n"
	if out != expected {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func TestStopoversPlain(t *testing.T) {
	data := []byte(`[{"when":"2024-01-01T12:00:00+01:00","line":{"name":"S1"},"direction":"Frohnau","platform":"1","delay":120,"cancelled":false}]`)
	out, err := StopoversPlain(data, true)
	if err != nil {
		t.Fatalf("StopoversPlain error: %v", err)
	}
	expected := "time\tline\tdirection\tplatform\tdelay\tstatus\n" +
		"2024-01-01T12:00:00+01:00\tS1\tFrohnau\t1\t+2m\t-\n"
	if out != expected {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func TestStopoversPlainEnvelope(t *testing.T) {
	data := []byte(`{"departures":[{"when":"2024-01-01T12:00:00+01:00","line":{"name":"S1"},"direction":"Frohnau","platform":"1","delay":0,"cancelled":false}]}`)
	out, err := StopoversPlain(data, true)
	if err != nil {
		t.Fatalf("StopoversPlain error: %v", err)
	}
	expected := "time\tline\tdirection\tplatform\tdelay\tstatus\n" +
		"2024-01-01T12:00:00+01:00\tS1\tFrohnau\t1\t0m\t-\n"
	if out != expected {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func TestJourneysPlain(t *testing.T) {
	data := []byte(`{"journeys":[{"legs":[{"origin":{"name":"Berlin Hbf"},"destination":{"name":"München Hbf"},"departure":"2024-01-01T08:00:00+01:00","arrival":"2024-01-01T12:00:00+01:00","line":{"name":"ICE 905"}}],"transfers":0,"price":{"amount":79.99,"currency":"EUR"}}]}`)
	out, err := JourneysPlain(data, true)
	if err != nil {
		t.Fatalf("JourneysPlain error: %v", err)
	}
	expected := "departure\torigin\tarrival\tdestination\ttransfers\tprice\n" +
		"2024-01-01T08:00:00+01:00\tBerlin Hbf\t2024-01-01T12:00:00+01:00\tMünchen Hbf\t0\t79.99 EUR\n"
	if out != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", out, expected)
	}
}

func TestJourneysPlainWithNullTransfers(t *testing.T) {
	// When transfers is null (omitted), it should count legs minus 1
	data := []byte(`{"journeys":[{"legs":[{"origin":{"name":"Berlin Hbf"},"destination":{"name":"Nürnberg Hbf"},"departure":"2024-01-01T08:00:00+01:00","arrival":"2024-01-01T12:00:00+01:00","line":{"name":"ICE 905"}},{"origin":{"name":"Nürnberg Hbf"},"destination":{"name":"München Hbf"},"departure":"2024-01-01T12:30:00+01:00","arrival":"2024-01-01T14:00:00+01:00","line":{"name":"ICE 825"}}],"price":{"amount":99.99,"currency":"EUR"}}]}`)
	out, err := JourneysPlain(data, false)
	if err != nil {
		t.Fatalf("JourneysPlain error: %v", err)
	}
	// Should have 1 transfer (2 legs - 1)
	if !strings.Contains(out, "\t1\t") {
		t.Fatalf("expected 1 transfer, got:\n%s", out)
	}
}

func TestJourneysPlainWithWalkingLeg(t *testing.T) {
	// Walking legs should not count as transfers
	data := []byte(`{"journeys":[{"legs":[{"origin":{"name":"Berlin Hbf"},"destination":{"name":"Nürnberg Hbf"},"departure":"2024-01-01T08:00:00+01:00","arrival":"2024-01-01T12:00:00+01:00","line":{"name":"ICE 905"}},{"origin":{"name":"Nürnberg Hbf"},"destination":{"name":"Nürnberg Hbf"},"departure":"2024-01-01T12:00:00+01:00","arrival":"2024-01-01T12:05:00+01:00","walking":true},{"origin":{"name":"Nürnberg Hbf"},"destination":{"name":"München Hbf"},"departure":"2024-01-01T12:30:00+01:00","arrival":"2024-01-01T14:00:00+01:00","line":{"name":"ICE 825"}}],"price":{"amount":99.99,"currency":"EUR"}}]}`)
	out, err := JourneysPlain(data, false)
	if err != nil {
		t.Fatalf("JourneysPlain error: %v", err)
	}
	// Should have 1 transfer (2 non-walking legs - 1)
	if !strings.Contains(out, "\t1\t") {
		t.Fatalf("expected 1 transfer, got:\n%s", out)
	}
}

func TestJourneysHuman(t *testing.T) {
	data := []byte(`{"journeys":[{"legs":[{"origin":{"name":"Berlin Hbf"},"destination":{"name":"München Hbf"},"departure":"2024-01-01T08:00:00+01:00","arrival":"2024-01-01T12:00:00+01:00","line":{"name":"ICE 905","product":"nationalExpress"},"direction":"München Hbf","departurePlatform":"4","arrivalPlatform":"23"}],"transfers":0,"price":{"amount":79.99,"currency":"EUR"}}]}`)
	out, err := JourneysHuman(data)
	if err != nil {
		t.Fatalf("JourneysHuman error: %v", err)
	}
	// Check that key elements are present
	if !strings.Contains(out, "Journey 1") {
		t.Fatal("expected 'Journey 1' in output")
	}
	if !strings.Contains(out, "Berlin Hbf → München Hbf") {
		t.Fatal("expected 'Berlin Hbf → München Hbf' in output")
	}
	if !strings.Contains(out, "ICE 905") {
		t.Fatal("expected 'ICE 905' in output")
	}
	if !strings.Contains(out, "79.99 EUR") {
		t.Fatal("expected '79.99 EUR' in output")
	}
	if !strings.Contains(out, "Platform 4") {
		t.Fatal("expected 'Platform 4' in output")
	}
}

func TestJourneysHumanWithTransfer(t *testing.T) {
	data := []byte(`{"journeys":[{"legs":[{"origin":{"name":"Berlin Hbf"},"destination":{"name":"Nürnberg Hbf"},"departure":"2024-01-01T08:00:00+01:00","arrival":"2024-01-01T12:00:00+01:00","line":{"name":"ICE 905","product":"nationalExpress"},"direction":"München Hbf"},{"origin":{"name":"Nürnberg Hbf"},"destination":{"name":"München Hbf"},"departure":"2024-01-01T12:30:00+01:00","arrival":"2024-01-01T14:00:00+01:00","line":{"name":"ICE 825","product":"nationalExpress"},"direction":"München Hbf"}],"transfers":1,"price":{"amount":99.99,"currency":"EUR"}}]}`)
	out, err := JourneysHuman(data)
	if err != nil {
		t.Fatalf("JourneysHuman error: %v", err)
	}
	// Check transfer info
	if !strings.Contains(out, "Transfers: 1") {
		t.Fatal("expected 'Transfers: 1' in output")
	}
	if !strings.Contains(out, "ICE 905") {
		t.Fatal("expected 'ICE 905' in output")
	}
	if !strings.Contains(out, "ICE 825") {
		t.Fatal("expected 'ICE 825' in output")
	}
}

func TestJourneysHumanWithWalkingLeg(t *testing.T) {
	data := []byte(`{"journeys":[{"legs":[{"origin":{"name":"Berlin Hbf"},"destination":{"name":"Nürnberg Hbf"},"departure":"2024-01-01T08:00:00+01:00","arrival":"2024-01-01T12:00:00+01:00","line":{"name":"ICE 905"}},{"origin":{"name":"Nürnberg Hbf"},"destination":{"name":"Nürnberg Hbf"},"departure":"2024-01-01T12:00:00+01:00","arrival":"2024-01-01T12:05:00+01:00","walking":true,"distance":200},{"origin":{"name":"Nürnberg Hbf"},"destination":{"name":"München Hbf"},"departure":"2024-01-01T12:30:00+01:00","arrival":"2024-01-01T14:00:00+01:00","line":{"name":"ICE 825"}}]}]}`)
	out, err := JourneysHuman(data)
	if err != nil {
		t.Fatalf("JourneysHuman error: %v", err)
	}
	// Check walking leg indicator
	if !strings.Contains(out, "🚶 Walk") {
		t.Fatal("expected '🚶 Walk' in output")
	}
	if !strings.Contains(out, "200m") {
		t.Fatal("expected walking distance '200m' in output")
	}
}
