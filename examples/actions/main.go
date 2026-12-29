// Display sandbox availability without sending a reaction or changing settings.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/pereval-dating/pereval-go/v2"
)

func main() {
	ctx := context.Background()
	c, err := pereval.New(os.Getenv("PEREVAL_ORIGIN"), os.Getenv("PEREVAL_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}
	id := os.Getenv("PEREVAL_LOCAL_ID")
	caps, err := c.Capabilities.Get(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if caps.Mode != "sandbox" || !caps.PairActions || !caps.WorldCountries || id == "" {
		log.Fatal("Expected a sandbox with pair_actions, world_countries and a member ID")
	}
	settings, err := c.Actions.GetMember(ctx, id)
	if err != nil {
		log.Fatal(err)
	}
	page, err := c.Feed.List(ctx, id, pereval.FeedParams{Scope: "world", Countries: []string{"DE", "FR"}, Limit: 10})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Settings revision", settings.Revision)
	for _, card := range page.Items {
		if a := card.Actions; a != nil {
			fmt.Println("Like", a.Like.Enabled, "Superlike", a.Superlike.Enabled, "Note visibility", a.Superlike.MessageVisibility)
		}
	}
}

// Only call after a member chooses to disable sending superlikes.
func disableSending(ctx context.Context, c *pereval.Client, id string) error {
	caps, err := c.Capabilities.Get(ctx)
	if err != nil {
		return err
	}
	if !caps.PairActions {
		return fmt.Errorf("missing reaction support")
	}
	current, err := c.Actions.GetMember(ctx, id)
	if err != nil {
		return err
	}
	if current.Actions.Superlikes == nil {
		current.Actions.Superlikes = &pereval.ReactionSetting{}
	}
	off := false
	current.Actions.Superlikes.SendEnabled = &off
	_, err = c.Actions.SetMember(ctx, id, *current)
	return err
}
