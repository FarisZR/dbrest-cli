package cli

import (
	"bytes"
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/timkrase/deutsche-bahn-skill/internal/api"
)

type fakeClient struct {
	lastPath   string
	lastParams url.Values
	response   []byte
}

func (f *fakeClient) Get(ctx context.Context, path string, params url.Values) ([]byte, error) {
	f.lastPath = path
	f.lastParams = params
	return f.response, nil
}

func (f *fakeClient) URL(path string, params url.Values) (string, error) {
	return "http://example.test" + path + "?" + params.Encode(), nil
}

func TestRunLocationsJSON(t *testing.T) {
	client := &fakeClient{response: []byte(`[]`)}
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}

	exit := Run([]string{"--json", "locations", "--query", "berlin"}, Runner{
		Out: out,
		Err: errOut,
		Getenv: func(string) string {
			return ""
		},
		NewClient: func(cfg api.Config) (api.Clienter, error) {
			return client, nil
		},
		Version: "dev",
	})

	if exit != exitOK {
		t.Fatalf("expected exit 0, got %d", exit)
	}
	if client.lastPath != "/locations" {
		t.Fatalf("expected path /locations, got %q", client.lastPath)
	}
	if client.lastParams.Get("query") != "berlin" {
		t.Fatalf("expected query=berlin, got %q", client.lastParams.Get("query"))
	}
	if out.String() != "[]\n" {
		t.Fatalf("unexpected output: %q", out.String())
	}
	if errOut.Len() != 0 {
		t.Fatalf("expected no stderr output, got: %q", errOut.String())
	}
}

func TestRunMissingCommand(t *testing.T) {
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}

	exit := Run([]string{}, Runner{
		Out: out,
		Err: errOut,
		Getenv: func(string) string {
			return ""
		},
		NewClient: func(cfg api.Config) (api.Clienter, error) {
			return &fakeClient{response: []byte(`[]`)}, nil
		},
		Version: "dev",
	})

	if exit != exitUsage {
		t.Fatalf("expected exit %d, got %d", exitUsage, exit)
	}
	if errOut.Len() == 0 {
		t.Fatal("expected usage output on stderr")
	}
}

func TestRunJourneysWithTickets(t *testing.T) {
	client := &fakeClient{response: []byte(`{"journeys":[]}`)}
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}

	exit := Run([]string{"--json", "journeys", "--from", "Berlin", "--to", "Hamburg", "--tickets"}, Runner{
		Out: out,
		Err: errOut,
		Getenv: func(string) string {
			return ""
		},
		NewClient: func(cfg api.Config) (api.Clienter, error) {
			return client, nil
		},
		Version: "dev",
	})

	if exit != exitOK {
		t.Fatalf("expected exit 0, got %d", exit)
	}
	if client.lastPath != "/journeys" {
		t.Fatalf("expected path /journeys, got %q", client.lastPath)
	}
	if client.lastParams.Get("tickets") != "true" {
		t.Fatalf("expected tickets=true, got %q", client.lastParams.Get("tickets"))
	}
}

func TestRunJourneysWithDirect(t *testing.T) {
	client := &fakeClient{response: []byte(`{"journeys":[]}`)}
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}

	exit := Run([]string{"--json", "journeys", "--from", "Berlin", "--to", "Hamburg", "--direct"}, Runner{
		Out: out,
		Err: errOut,
		Getenv: func(string) string {
			return ""
		},
		NewClient: func(cfg api.Config) (api.Clienter, error) {
			return client, nil
		},
		Version: "dev",
	})

	if exit != exitOK {
		t.Fatalf("expected exit 0, got %d", exit)
	}
	if client.lastParams.Get("transfers") != "0" {
		t.Fatalf("expected transfers=0 for --direct, got %q", client.lastParams.Get("transfers"))
	}
}

func TestRunJourneysWithLoyaltyCard(t *testing.T) {
	client := &fakeClient{response: []byte(`{"journeys":[]}`)}
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}

	exit := Run([]string{"--json", "journeys", "--from", "Berlin", "--to", "Hamburg", "--loyalty-card", "bahncard-2nd-50"}, Runner{
		Out: out,
		Err: errOut,
		Getenv: func(string) string {
			return ""
		},
		NewClient: func(cfg api.Config) (api.Clienter, error) {
			return client, nil
		},
		Version: "dev",
	})

	if exit != exitOK {
		t.Fatalf("expected exit 0, got %d", exit)
	}
	if client.lastParams.Get("loyaltyCard") != "bahncard-2nd-50" {
		t.Fatalf("expected loyaltyCard=bahncard-2nd-50, got %q", client.lastParams.Get("loyaltyCard"))
	}
}

func TestRunJourneysWithAge(t *testing.T) {
	client := &fakeClient{response: []byte(`{"journeys":[]}`)}
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}

	exit := Run([]string{"--json", "journeys", "--from", "Berlin", "--to", "Hamburg", "--age", "25"}, Runner{
		Out: out,
		Err: errOut,
		Getenv: func(string) string {
			return ""
		},
		NewClient: func(cfg api.Config) (api.Clienter, error) {
			return client, nil
		},
		Version: "dev",
	})

	if exit != exitOK {
		t.Fatalf("expected exit 0, got %d", exit)
	}
	if client.lastParams.Get("age") != "25" {
		t.Fatalf("expected age=25, got %q", client.lastParams.Get("age"))
	}
}

func TestRunJourneysWithDeutschlandticket(t *testing.T) {
	client := &fakeClient{response: []byte(`{"journeys":[]}`)}
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}

	exit := Run([]string{"--json", "journeys", "--from", "Berlin", "--to", "Hamburg", "--deutschlandticket"}, Runner{
		Out: out,
		Err: errOut,
		Getenv: func(string) string {
			return ""
		},
		NewClient: func(cfg api.Config) (api.Clienter, error) {
			return client, nil
		},
		Version: "dev",
	})

	if exit != exitOK {
		t.Fatalf("expected exit 0, got %d", exit)
	}
	if client.lastParams.Get("deutschlandTicketDiscount") != "true" {
		t.Fatalf("expected deutschlandTicketDiscount=true, got %q", client.lastParams.Get("deutschlandTicketDiscount"))
	}
}

func TestRunJourneysWithDeutschlandticketOnly(t *testing.T) {
	client := &fakeClient{response: []byte(`{"journeys":[]}`)}
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}

	exit := Run([]string{"--json", "journeys", "--from", "Berlin", "--to", "Hamburg", "--deutschlandticket-only"}, Runner{
		Out: out,
		Err: errOut,
		Getenv: func(string) string {
			return ""
		},
		NewClient: func(cfg api.Config) (api.Clienter, error) {
			return client, nil
		},
		Version: "dev",
	})

	if exit != exitOK {
		t.Fatalf("expected exit 0, got %d", exit)
	}
	if client.lastParams.Get("deutschlandTicketConnectionsOnly") != "true" {
		t.Fatalf("expected deutschlandTicketConnectionsOnly=true, got %q", client.lastParams.Get("deutschlandTicketConnectionsOnly"))
	}
}

func TestRunJourneysWithTransportFilters(t *testing.T) {
	client := &fakeClient{response: []byte(`{"journeys":[]}`)}
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}

	exit := Run([]string{"--json", "journeys", "--from", "Berlin", "--to", "Hamburg", "--no-national-express", "--no-bus"}, Runner{
		Out: out,
		Err: errOut,
		Getenv: func(string) string {
			return ""
		},
		NewClient: func(cfg api.Config) (api.Clienter, error) {
			return client, nil
		},
		Version: "dev",
	})

	if exit != exitOK {
		t.Fatalf("expected exit 0, got %d", exit)
	}
	if client.lastParams.Get("nationalExpress") != "false" {
		t.Fatalf("expected nationalExpress=false, got %q", client.lastParams.Get("nationalExpress"))
	}
	if client.lastParams.Get("bus") != "false" {
		t.Fatalf("expected bus=false, got %q", client.lastParams.Get("bus"))
	}
}

func TestRunJourneysDirectAndTransfersMutuallyExclusive(t *testing.T) {
	client := &fakeClient{response: []byte(`{"journeys":[]}`)}
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}

	exit := Run([]string{"journeys", "--from", "Berlin", "--to", "Hamburg", "--direct", "--transfers", "2"}, Runner{
		Out: out,
		Err: errOut,
		Getenv: func(string) string {
			return ""
		},
		NewClient: func(cfg api.Config) (api.Clienter, error) {
			return client, nil
		},
		Version: "dev",
	})

	if exit != exitUsage {
		t.Fatalf("expected exit %d for mutually exclusive flags, got %d", exitUsage, exit)
	}
	if !strings.Contains(errOut.String(), "mutually exclusive") {
		t.Fatalf("expected error about mutually exclusive flags, got: %q", errOut.String())
	}
}

func TestRunJourneysHumanOutput(t *testing.T) {
	// Test response with a journey containing legs
	response := `{"journeys":[{"legs":[{"origin":{"name":"Berlin Hbf"},"destination":{"name":"Hamburg Hbf"},"departure":"2024-01-01T08:00:00+01:00","arrival":"2024-01-01T10:00:00+01:00","line":{"name":"ICE 905","product":"nationalExpress"},"direction":"Hamburg Hbf","departurePlatform":"4","arrivalPlatform":"6"}],"transfers":0,"price":{"amount":59.99,"currency":"EUR"}}]}`
	client := &fakeClient{response: []byte(response)}
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}

	exit := Run([]string{"journeys", "--from", "Berlin", "--to", "Hamburg"}, Runner{
		Out: out,
		Err: errOut,
		Getenv: func(string) string {
			return ""
		},
		NewClient: func(cfg api.Config) (api.Clienter, error) {
			return client, nil
		},
		Version: "dev",
	})

	if exit != exitOK {
		t.Fatalf("expected exit 0, got %d. stderr: %s", exit, errOut.String())
	}
	output := out.String()
	// Check for human-readable elements
	if !strings.Contains(output, "Journey 1") {
		t.Fatalf("expected 'Journey 1' in human output, got:\n%s", output)
	}
	if !strings.Contains(output, "Berlin Hbf") {
		t.Fatalf("expected 'Berlin Hbf' in human output, got:\n%s", output)
	}
	if !strings.Contains(output, "ICE 905") {
		t.Fatalf("expected 'ICE 905' in human output, got:\n%s", output)
	}
}
