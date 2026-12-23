// Command quickstart reads the partner's protocol version and key mode.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/pereval-dating/pereval-go/v2"
	"github.com/pereval-dating/pereval-go/v2/examples/internal/demo"
)

func main() {
	sandbox := flag.Bool("sandbox", false, "check PEREVAL_API_KEY against the partner API")
	flag.Parse()
	client := demo.Client()
	if *sandbox {
		var err error
		client, err = pereval.New("https://api.pereval.dating", os.Getenv("PEREVAL_API_KEY"))
		if err != nil {
			log.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	caps, err := client.Capabilities.Get(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if caps.Mode != "sandbox" {
		log.Fatal("expected a sandbox key")
	}
	fmt.Println(caps.ProtocolVersion, caps.Mode)
}
