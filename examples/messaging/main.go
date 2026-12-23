// Command messaging sends a greeting when a like creates a match.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/pereval-dating/pereval-go/v2"
	"github.com/pereval-dating/pereval-go/v2/examples/internal/demo"
)

func main() {
	client := demo.Client()
	ctx := context.Background()
	// From is your local member ID. To is the network ID from the feed.
	like, err := client.Likes.Create(ctx, pereval.LikeRequest{From: "alice", To: "network-bob", ActionRef: "like-1"})
	if err != nil {
		log.Fatal(err)
	}
	if !like.Matched {
		return
	}
	// Persist a unique ID per outgoing message and reuse it for retries.
	msg, err := client.Messages.Send(ctx, pereval.SendRequest{MatchID: like.MatchID, From: "alice", Text: "Hello!", ClientMessageID: "greeting-1"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(msg.ID)
}
