// Command attributes reads a catalog and a sandbox feed without changing the catalog.
package main

import (
	"context"
	"fmt"
	"github.com/pereval-dating/pereval-go/v2"
	"log"
	"os"
)

func main() {
	ctx := context.Background()
	client, err := pereval.New(os.Getenv("PEREVAL_ORIGIN"), os.Getenv("PEREVAL_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}
	id := os.Getenv("PEREVAL_LOCAL_ID")
	caps, err := client.Capabilities.Get(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if caps.Mode != "sandbox" || !caps.ProfileAttributes || id == "" {
		log.Fatal("sandbox / profile_attributes / PEREVAL_LOCAL_ID")
	}
	catalog, err := client.Attributes.GetCatalog(ctx)
	if err != nil {
		log.Fatal(err)
	}
	page, err := client.Attributes.Feed(ctx, id, pereval.AttributeFeedRequest{Locale: "en"}, "")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(catalog.Revision, len(page.Items))
}
