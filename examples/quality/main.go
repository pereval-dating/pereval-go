// Inspect proof and advice in the sandbox. Reading the feed may use quota.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/pereval-dating/pereval-go/v2"
)

func currentAdvice(s *pereval.MemberStatus, submitted []string) *pereval.CoverAdvice {
	h := s.CoverAdvice
	if s.Moderation != "ok" || !s.Visible || (s.Rechecking != nil && *s.Rechecking) || h == nil ||
		h.Position < 1 || h.Position > len(submitted) || submitted[h.Position-1] != h.URL {
		return nil
	}
	return h
}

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
	if caps.Mode != "sandbox" || id == "" {
		log.Fatal("Expected a sandbox key and local member ID")
	}
	if caps.AttributeAudience && caps.PhotoProof {
		a, err := c.Audience.GetPartner(ctx)
		if err != nil {
			log.Fatal(err)
		}
		for _, rule := range a.Rules {
			if rule.PhotoProof != "" {
				fmt.Println("Current proof requirement", rule.PhotoProof)
			}
		}
	}
	var photos []string
	if raw := os.Getenv("PEREVAL_SUBMITTED_PHOTOS"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &photos); err != nil {
			log.Fatal("Expected a JSON array of submitted photo URLs")
		}
	}
	status, err := c.Members.Status(ctx, id)
	if err != nil {
		log.Fatal(err)
	}
	if h := currentAdvice(status, photos); h != nil {
		fmt.Println("Owner-only advice for photo", h.Position, h.Reason)
	}
	// This example client only displays photos. Omit the declaration if unknown.
	page, err := c.Feed.List(pereval.WithProfileVideoPlayback(ctx, false), id, pereval.FeedParams{Limit: 5})
	if err != nil {
		log.Fatal(err)
	}
	for _, card := range page.Items {
		firstMatched := false
		for _, index := range card.VerifiedPhotoIndexes {
			if index == 0 && len(card.Photos) > 0 {
				firstMatched = true
			}
		}
		fmt.Printf("Verified %t, source %q, first photo matched %t\n", card.PhotoVerified, card.VerificationSource, firstMatched)
	}
}
