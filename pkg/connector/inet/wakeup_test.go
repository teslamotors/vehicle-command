package inet

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// The Fleet API accepts wake_up before the vehicle is actually online and answers with the state it
// is in. Reporting success for that leaves the caller to discover the vehicle is still asleep when
// the next command fails.
func TestWakeupDoesNotReportSuccessForAVehicleThatIsNotOnline(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"response":{"state":"asleep"}}`))
	}))
	defer server.Close()
	domain, _ := strings.CutPrefix(server.URL, "https://")
	conn := NewConnection("VIN123", "", domain, "")
	conn.client = server.Client()

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if err := conn.Wakeup(ctx); err == nil {
		t.Fatal("Wakeup returned nil while the vehicle reported state \"asleep\"")
	}
}

// An online vehicle is still a success.
func TestWakeupReturnsNilWhenTheVehicleIsOnline(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"response":{"state":"online"}}`))
	}))
	defer server.Close()
	domain, _ := strings.CutPrefix(server.URL, "https://")
	conn := NewConnection("VIN123", "", domain, "")
	conn.client = server.Client()

	if err := conn.Wakeup(context.Background()); err != nil {
		t.Fatalf("Wakeup returned %v for an online vehicle", err)
	}
}
