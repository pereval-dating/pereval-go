package pereval

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"
)

func TestProfilePlaybackHeaders(t *testing.T) {
	const card = `{"photo_verified":true,"verification_source":"pereval","verified_photo_indexes":[0]}`
	const page = `{"items":[` + card + `]}`
	const key = "X-Profile-Video-Playback"
	base := context.Background()
	for _, tc := range []struct {
		name, want string
		ctx        context.Context
	}{
		{"default", "", base},
		{"enabled", "true", WithProfileVideoPlayback(base, true)},
		{"disabled", "false", WithProfileVideoPlayback(WithProfileVideoPlayback(base, true), false)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check := func(ref string) func(*http.Request) {
				return func(r *http.Request) {
					if vals := r.Header.Values(key); r.Header.Get(key) != tc.want || (tc.want == "" && len(vals) != 0) || len(vals) > 1 {
						t.Fatal(vals)
					}
					if r.Header.Get("X-Feed-Request-Ref") != ref {
						t.Fatal("wrong feed ref")
					}
				}
			}
			assertCard := func(p Profile) {
				if p.VerificationSource != "pereval" || p.VerifiedBy != "" || !p.PhotoVerified || len(p.VerifiedPhotoIndexes) != 1 || p.VerifiedPhotoIndexes[0] != 0 {
					t.Fatal(p)
				}
			}
			c := fixture(t, "GET", "/v2/members/a/feed?scope=world", 200, page, check("page"))
			f, err := c.Feed.List(tc.ctx, "a", FeedParams{Scope: "world", RequestRef: "page"})
			if err != nil || len(f.Items) != 1 {
				t.Fatal(f, err)
			}
			assertCard(f.Items[0])
			c = fixture(t, "POST", "/v2/members/a/attribute-feed", 200, page, check("advanced"))
			af, err := c.Attributes.Feed(tc.ctx, "a", AttributeFeedRequest{}, "advanced")
			if err != nil || len(af.Items) != 1 {
				t.Fatal(af, err)
			}
			assertCard(af.Items[0].Profile)
			c = fixture(t, "GET", "/v2/members/a/likes", 200, `{"items":[{"from":`+card+`}]}`, check(""))
			likes, err := c.Likes.List(tc.ctx, "a", 0)
			if err != nil || len(likes) != 1 {
				t.Fatal(likes, err)
			}
			assertCard(likes[0].From)
			c = fixture(t, "GET", "/v2/members/a/likes?direction=incoming", 200, `{"items":[]}`, check(""))
			if _, err = c.Likes.IncomingPage(tc.ctx, "a", 0, ""); err != nil {
				t.Fatal(err)
			}
			c = fixture(t, "GET", "/v2/members/a/likes?count_only=true", 200, `{"total":2}`, check(""))
			if _, err = c.Likes.Page(tc.ctx, "a", url.Values{"count_only": {"true"}}); err != nil {
				t.Fatal(err)
			}
			c = fixture(t, "GET", "/v2/members/a/likes/b", 200, `{"from":`+card+`}`, check(""))
			sender, err := c.Likes.Incoming(tc.ctx, "a", "b")
			if err != nil || sender.From == nil {
				t.Fatal(sender, err)
			}
			assertCard(*sender.From)
			noHeader := func(r *http.Request) {
				if r.Header.Values(key) != nil {
					t.Fatal("playback leaked")
				}
			}
			c = fixture(t, "GET", "/v2/capabilities", 200, `{"mode":"sandbox","photo_proof":true}`, noHeader)
			caps, err := c.Capabilities.Get(tc.ctx)
			if err != nil || !caps.PhotoProof {
				t.Fatal(caps, err)
			}
			c = fixture(t, "POST", "/v2/likes", 200, `{"matched":false}`, noHeader)
			if _, err = c.Likes.Create(tc.ctx, LikeRequest{From: "a", To: "b"}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestPhotoProofRules(t *testing.T) {
	ctx := context.Background()
	rule := AudienceRule{PhotoProof: "pereval_cover", Mode: "strict", Until: "match"}
	c := fixture(t, "GET", "/v2/integration/audience", 200, `{"revision":7,"rules":[{"photo_proof":"pereval_cover","mode":"strict","until":"match"}]}`, nil)
	p, err := c.Audience.GetPartner(ctx)
	if err != nil || len(p.Rules) != 1 || p.Rules[0].PhotoProof != rule.PhotoProof {
		t.Fatal(p, err)
	}
	write := AudienceWrite{Revision: p.Revision, Confirm: true, Rules: p.Rules}
	c = fixture(t, "PUT", "/v2/integration/audience", 422, `{"error":"invalid"}`, actionBody(t, `{"revision":7,"confirm":true,"rules":[{"mode":"strict","until":"match","photo_proof":"pereval_cover"}]}`))
	if _, err = c.Audience.SetPartner(ctx, write); err == nil {
		t.Fatal("missing confirmation was silently accepted")
	}
	write.ConfirmPhotoProof = true
	write.NetworkID = "id"
	write.Rules[0].PhotoProof = "pereval"
	c = fixture(t, "PUT", "/v2/members/a/audience", 200, `{"revision":8}`, actionBody(t, `{"revision":7,"confirm":true,"network_id":"id","confirm_photo_proof":true,"rules":[{"mode":"strict","until":"match","photo_proof":"pereval"}]}`))
	if _, err = c.Audience.SetMember(ctx, "a", write); err != nil {
		t.Fatal(err)
	}
	write.Rules = []AudienceRule{}
	write.NetworkID = ""
	c = fixture(t, "PUT", "/v2/integration/audience", 200, `{"revision":8}`, actionBody(t, `{"revision":7,"confirm":true,"confirm_photo_proof":true,"rules":[]}`))
	if _, err = c.Audience.SetPartner(ctx, write); err != nil {
		t.Fatal(err)
	}
}

func TestOwnerAdviceAndActualRejection(t *testing.T) {
	ctx := context.Background()
	for _, reason := range []string{CoverNoFace, CoverMultipleFaces, CoverTooSmall, CoverInvalid} {
		c := fixture(t, "GET", "/v2/members/a/status", 200, fmt.Sprintf(`{"visible":true,"moderation":"ok","cover_advice":{"reason":%q,"position":2,"url":"https://photo.test/b.jpg"}}`, reason), nil)
		status, err := c.Members.Status(ctx, "a")
		if err != nil || !status.Visible || status.Reason != "" || status.CoverAdvice == nil || *status.CoverAdvice != (CoverAdvice{Reason: reason, Position: 2, URL: "https://photo.test/b.jpg"}) {
			t.Fatal(status, err)
		}
		c.WebhookSecret = "test"
		body := []byte(fmt.Sprintf(`{"id":"evt_a","type":"member.rejected","created_at":"2026-12-01T01:02:03Z","data":{"member":"a","reason":%q,"photo":"https://photo.test/b.jpg"}}`, reason))
		mac := hmac.New(sha256.New, []byte(c.WebhookSecret))
		mac.Write(body)
		event, err := c.Webhooks.Parse(body, "sha256="+hex.EncodeToString(mac.Sum(nil)))
		var data MemberRejected
		if err != nil || json.Unmarshal(event.Data, &data) != nil || data.Member != "a" || data.Reason != reason || data.Photo != "https://photo.test/b.jpg" {
			t.Fatal(data, err)
		}
	}
	for _, raw := range []string{"null", `"broken"`, `{}`, `{"reason":"other","position":1,"url":"x"}`, `{"reason":"cover_invalid","position":0,"url":"x"}`, `{"reason":"cover_invalid","position":true,"url":"x"}`} {
		c := fixture(t, "GET", "/v2/members/a/status", 200, `{"moderation":"rejected","reason":"contact_info","cover_advice":`+raw+`}`, nil)
		s, err := c.Members.Status(ctx, "a")
		if err != nil || s.CoverAdvice != nil || s.Reason != "contact_info" {
			t.Fatal(s, err)
		}
	}
	c := fixture(t, "GET", "/v2/members/a/status", 200, `{"moderation":1,"cover_advice":"bad"}`, nil)
	if _, err := c.Members.Status(ctx, "a"); err == nil {
		t.Fatal("invalid moderation was ignored")
	}
}
