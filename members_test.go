package pereval

import (
	"context"
	"testing"
)

func TestMemberLifecycle(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "PUT", "/v1/members/42", 200, `{"network_id":"net42"}`, field(t, "display_name", "Alex"))
	id, err := c.Members.Upsert(ctx, "42", &Member{DisplayName: "Alex"})
	if err != nil || id.NetworkID != "net42" {
		t.Fatal(id, err)
	}
	for path, call := range map[string]func(MembersService, context.Context, string) error{
		"active": MembersService.Touch, "deactivate": MembersService.Deactivate, "restore": MembersService.Restore, "reinstate": MembersService.Reinstate,
	} {
		c := fixture(t, "POST", "/v1/members/42/"+path, 204, "", nil)
		if err := call(c.Members, ctx, "42"); err != nil {
			t.Fatal(err)
		}
	}
	c = fixture(t, "DELETE", "/v1/members/42?reason=left_network", 404, "", nil)
	if err := c.Members.Remove(ctx, "42", "left_network"); err != nil {
		t.Fatal(err)
	}
}

func TestBatchOperations(t *testing.T) {
	ctx := context.Background()
	c := fixture(t, "PUT", "/v1/members", 200, `{"items":[{"external_id":"a","network_id":"n","photo_verified":false},{"external_id":"b","error":{"code":"invalid","message":"missing photo"}}]}`, nil)
	results, err := c.Members.UpsertBatch(ctx, []BatchMember{{ExternalID: "a"}, {ExternalID: "b"}})
	if err != nil || len(results) != 2 || results[0].PhotoVerified == nil || results[0].NetworkID != "n" || results[1].Error == nil || results[1].Error.Code != "invalid" {
		t.Fatal(results, err)
	}
	c = fixture(t, "POST", "/v1/activity", 200, `{"updated":2}`, nil)
	if n, err := c.Members.TouchBatch(ctx, []string{"a", "b"}); err != nil || n != 2 {
		t.Fatal(n, err)
	}
}
