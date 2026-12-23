package pereval

import (
	"context"
	"testing"
)

func TestMessage(t *testing.T) {
	c := fixture(t, "POST", "/v2/matches/m/messages", 200, `{"id":"mid","translated":true,"text":"Hello","text_original":"Привет"}`, field(t, "client_message_id", "cid"))
	m, err := c.Messages.Send(context.Background(), SendRequest{MatchID: "m", From: "42", Text: "Привет", ClientMessageID: "cid"})
	if err != nil || m.ID != "mid" || !m.Translated || m.TextOriginal != "Привет" {
		t.Fatal(m, err)
	}
}

func TestMessagesList(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "GET", "/v2/matches/m/messages?as=a%2Bb&before=mid&limit=4", 200, `{"items":[{"from":"me","read_at":"2026-12-01T01:02:03Z","flags":["link"]}]}`, nil)
	msgs, err := c.Messages.List(ctx, "m", "a+b", "mid", 4)
	if err != nil || len(msgs) != 1 || msgs[0].ReadAt == nil || msgs[0].From != "me" || len(msgs[0].Flags) != 1 {
		t.Fatal(msgs, err)
	}
}

func TestMessagesActions(t *testing.T) {
	ctx := context.Background()
	{
		c := fixture(t, "POST", "/v2/matches/m1/read", 204, "", nil)
		if err := c.Messages.MarkRead(ctx, "m1", "42", "msg"); err != nil {
			t.Fatal(err)
		}
	}
}
