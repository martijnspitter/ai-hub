package client

import (
	"encoding/json"
	"testing"
)

// Clients must tolerate what a newer hub adds to a response (packages/api/AGENTS.md, "API version"): a card type they don't
// know and an enum value they don't know decode without error; the card keeps its server-rendered text.
func TestUnknownCardTypeAndEnumValueDecode(t *testing.T) {
	var card Card
	body := `{"type":"gauge","version":4,"text":"Load 80%","data":{"value":80}}`
	if err := json.Unmarshal([]byte(body), &card); err != nil {
		t.Fatalf("unknown card type: %v", err)
	}
	if card.Type != "gauge" || card.Text != "Load 80%" {
		t.Fatalf("got %+v", card)
	}
	var link LinkCardV1
	if err := json.Unmarshal([]byte(`{"kind":"pull_request","title":"t","url":"https://acme.test","state":"on_hold"}`), &link); err != nil {
		t.Fatalf("unknown enum value: %v", err)
	}
}
