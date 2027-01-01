# Working on the SDK

Keep each service and its tests together in the root package. Document exported
identifiers in English. Include a request fixture that checks the method, escaped
path, headers, body and response fields relevant to the change. Use synthetic data.

Support every stable Go minor release from the version declared in `go.mod` onward.
Add each new stable release to the test matrix and run formatting checks on the newest version.
Raise the minimum only when a required feature or dependency needs it, and document the reason in the changelog.

Run these checks from the module root before submitting a change.

```sh
gofmt -l .
go vet ./...
go test -race -cover ./...
for example in quickstart messaging polling webhook extensions; do
    go run "./examples/$example" || exit 1
done
```

For an optional route audit, install PyYAML and run
`python3 tools/check_routes.py /path/to/specs` with a directory containing
`openapi.yaml` and `commerce-pilot.openapi.json` for the same protocol version.
This compares observed method/path pairs. The anonymous playground uses a separate MCP client. Payload validation belongs in service tests.

Document API changes in the changelog. Keep runnable examples offline by default.
