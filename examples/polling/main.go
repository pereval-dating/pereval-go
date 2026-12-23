// Command polling drains a finite stream of example events.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/pereval-dating/pereval-go/v2/examples/internal/demo"
)

func main() {
	client := demo.Client()
	seen := make(map[string]bool)
	var after int64
	for {
		page, err := client.Events.List(context.Background(), after, 100)
		if err != nil {
			log.Fatal(err)
		}
		if len(page.Items) == 0 {
			return
		}
		// In production, commit event IDs, effects and the cursor in one transaction.
		for _, event := range page.Items {
			if seen[event.ID] {
				continue
			}
			fmt.Println(event.ID, event.Type)
			seen[event.ID] = true
		}
		after = page.NextAfter
	}
}
