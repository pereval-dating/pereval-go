package pereval

// ReactionOperation uses one stable UUID per decision, including retries.
type ReactionOperation struct {
	OperationID string `json:"operation_id"`
	LocalID     string `json:"local_id"`
	NetworkID   string `json:"network_id"`
	// Decision accepts like, pass.
	Decision string `json:"decision"`
}

// ExchangeWrite replaces the partner list. Use a non-nil empty slice to clear the list.
type ExchangeWrite struct {
	Revision int64 `json:"revision"`
	// Mode accepts all, selected.
	Mode         string   `json:"mode"`
	PartnerIDs   []string `json:"partner_ids"`
	ConfirmClose *bool    `json:"confirm_close,omitempty"`
}

// CoverAdvice is an optional owner-only suggestion, independent of moderation
// and identity. Check both URL and the one-based position in submitted photos
// before displaying it. The position excludes videos.
type CoverAdvice struct {
	Reason   string `json:"reason"`
	Position int    `json:"position"`
	URL      string `json:"url"`
}

// These codes can occur as advice or as member.rejected reasons. The code
// alone is not a rejection. Check the event type or current moderation state.
const (
	CoverNoFace        = "cover_no_face"
	CoverMultipleFaces = "cover_multiple_faces"
	CoverTooSmall      = "cover_too_small"
	CoverInvalid       = "cover_invalid"
)

// MemberRejected is the data payload of a member.rejected event, sent by
// webhook or returned by polling. Reason remains open for older and new codes.
type MemberRejected struct {
	Member    string             `json:"member"`
	Reason    string             `json:"reason"`
	Photo     string             `json:"photo,omitempty"`
	Video     string             `json:"video,omitempty"`
	Materials []ExcludedMaterial `json:"materials,omitempty"`
}

// MemberStatus represents the MemberStatus schema in the partner API.
type MemberStatus struct {
	CoverAdvice *CoverAdvice `json:"cover_advice,omitempty"`
	NetworkID   string       `json:"network_id"`
	Network     bool         `json:"network"`
	// Moderation accepts pending, ok, rejected.
	Moderation        string              `json:"moderation"`
	Reason            string              `json:"reason,omitempty"`
	Rechecking        *bool               `json:"rechecking,omitempty"`
	Visible           bool                `json:"visible"`
	Reasons           []string            `json:"reasons"`
	Photos            PhotoCounts         `json:"photos"`
	UnavailableMedia  []UnavailableMedium `json:"unavailable_media,omitempty"`
	RetryAt           string              `json:"retry_at,omitempty"`
	ExcludedMaterials []ExcludedMaterial  `json:"excluded_materials,omitempty"`
	RejectedMedia     []RejectedMedium    `json:"rejected_media"`
}

// MemberCounters represents the MemberCounters schema in the partner API.
type MemberCounters struct {
	IncomingLikes  int64  `json:"incoming_likes"`
	UnreadMessages *int64 `json:"unread_messages,omitempty"`
	UnreadChats    *int64 `json:"unread_chats,omitempty"`
}

// MemberSummaries represents the MemberSummaries schema in the partner API.
type MemberSummaries struct {
	NextCursor string          `json:"next_cursor,omitempty"`
	SyncAt     string          `json:"sync_at,omitempty"`
	Items      []MemberSummary `json:"items"`
}

// AttributeFeedPage represents the AttributeFeedPage schema in the partner API.
type AttributeFeedPage struct {
	Items          []AttributeProfile `json:"items"`
	RemainingToday int64              `json:"remaining_today"`
	NextCursor     string             `json:"next_cursor,omitempty"`
	RefreshCursor  string             `json:"refresh_cursor,omitempty"`
	Restarted      *bool              `json:"restarted,omitempty"`
}

// ReactionReceipt represents the ReactionReceipt schema in the partner API.
type ReactionReceipt struct {
	OperationID string `json:"operation_id"`
	RequestHash string `json:"request_hash"`
	// Decision accepts like, pass.
	Decision string `json:"decision"`
	// Outcome accepts confirmed, rejected.
	Outcome string `json:"outcome"`
	Matched bool   `json:"matched"`
	MatchID string `json:"match_id,omitempty"`
}

// ExchangeSettings represents the ExchangeSettings schema in the partner API.
type ExchangeSettings struct {
	PartnerID string `json:"partner_id"`
	Revision  int64  `json:"revision"`
	// Mode accepts all, selected.
	Mode       string   `json:"mode"`
	PartnerIDs []string `json:"partner_ids"`
}

// AttributeDefinitions represents the AttributeDefinitions schema in the partner API.
type AttributeDefinitions struct {
	Definitions []AttributeDefinition `json:"definitions"`
}

// MappingRef represents the MappingRef schema in the partner API.
type MappingRef struct {
	Field   string `json:"field"`
	Version int64  `json:"version"`
}

// MappingLocal represents the MappingLocal schema in the partner API.
type MappingLocal struct {
	Field   string `json:"field"`
	Version int64  `json:"version"`
	Option  string `json:"option,omitempty"`
}

// MappingSource represents the MappingSource schema in the partner API.
type MappingSource struct {
	PartnerID string `json:"partner_id"`
	Field     string `json:"field"`
	Version   int64  `json:"version"`
}

// MappingBinding represents the MappingBinding schema in the partner API.
type MappingBinding struct {
	Field      string            `json:"field"`
	Version    int64             `json:"version"`
	Definition string            `json:"definition"`
	Values     map[string]string `json:"values,omitempty"`
}

// MappingCatalogs represents the MappingCatalogs schema in the partner API.
type MappingCatalogs struct {
	PartnerID string           `json:"partner_id"`
	Fields    []CatalogField   `json:"fields"`
	Partners  []CatalogPartner `json:"partners"`
	Source    *SourceCatalog   `json:"source,omitempty"`
}

// MappingConfig represents the MappingConfig schema in the partner API.
type MappingConfig struct {
	Revision  int64            `json:"revision"`
	Published []MappingRef     `json:"published"`
	Bindings  []MappingBinding `json:"bindings"`
	Rules     []MappingRule    `json:"rules"`
}

// MappingSettings represents the MappingSettings schema in the partner API.
type MappingSettings struct {
	Config   MappingConfig    `json:"config"`
	Warnings []MappingWarning `json:"warnings"`
}

// MappingPreview simulates a comparison. Set Value to nil for an unknown answer.
type MappingPreview struct {
	Local  MappingLocal   `json:"local"`
	Source MappingSource  `json:"source"`
	Value  any            `json:"value"`
	Min    *float64       `json:"min,omitempty"`
	Max    *float64       `json:"max,omitempty"`
	Draft  *MappingConfig `json:"draft,omitempty"`
}

// MappingResult represents the MappingResult schema in the partner API.
type MappingResult struct {
	// Result accepts match, no_match, unknown.
	Result string `json:"result"`
	// Reason accepts direct, shared, missing, unmapped, units.
	Reason         string   `json:"reason"`
	ConvertedValue *float64 `json:"converted_value,omitempty"`
}

// AudienceRule combines Mode and Until with exactly one test. For Condition use unknown=exclude.
type AudienceRule struct {
	// Mode accepts strict, invite, view_only.
	Mode string `json:"mode"`
	// Until accepts match, conversation, continuous.
	Until string `json:"until"`
	// PhotoProof accepts "pereval" (current network mark plus a visible matched
	// photo) or "pereval_cover" (first visible photo matched, even if partial).
	// Use VerifiedPhoto instead to accept either source of the overall mark.
	PhotoProof      string   `json:"photo_proof,omitempty"`
	VerifiedPhoto   *bool    `json:"verified_photo,omitempty"`
	Countries       []string `json:"countries,omitempty"`
	MemberCountries []string `json:"member_countries,omitempty"`
	SameCountry     *bool    `json:"same_country,omitempty"`
	// Genders accepts male, female.
	Genders    []string            `json:"genders,omitempty"`
	OwnerFirst *bool               `json:"owner_first,omitempty"`
	Condition  *AttributeCondition `json:"condition,omitempty"`
}

// AudienceWrite replaces rules. Supply NetworkID for members and PauseSupported only for a platform.
type AudienceWrite struct {
	// Set explicitly if the old or new rules contain PhotoProof, including removal.
	ConfirmPhotoProof bool           `json:"confirm_photo_proof,omitempty"`
	NetworkID         string         `json:"network_id,omitempty"`
	Revision          int64          `json:"revision"`
	Confirm           bool           `json:"confirm"`
	PauseSupported    *bool          `json:"pause_supported,omitempty"`
	MappingToken      string         `json:"mapping_token,omitempty"`
	Rules             []AudienceRule `json:"rules"`
}

// Audience reports the current revision, rules and mapping review status.
type Audience struct {
	NetworkID      string         `json:"network_id,omitempty"`
	Revision       int64          `json:"revision"`
	Rules          []AudienceRule `json:"rules"`
	PauseSupported bool           `json:"pause_supported"`
	MappingToken   string         `json:"mapping_token"`
	NeedsReview    bool           `json:"needs_review"`
}

// AttributeCondition requires one of AnyOf, AllOf, Equals and Range. Use a bool pointer for false.
type AttributeCondition struct {
	Field   string `json:"field"`
	Version int64  `json:"version"`
	// Unknown accepts exclude, include.
	Unknown string          `json:"unknown"`
	AnyOf   []string        `json:"any_of,omitempty"`
	AllOf   []string        `json:"all_of,omitempty"`
	Equals  *bool           `json:"equals,omitempty"`
	Range   *AttributeRange `json:"range,omitempty"`
}

// AttributeCatalog represents the AttributeCatalog schema in the partner API.
type AttributeCatalog struct {
	Revision int64            `json:"revision"`
	Fields   []AttributeField `json:"fields"`
}

// AttributeAnswers represents the AttributeAnswers schema in the partner API.
type AttributeAnswers struct {
	NetworkID string            `json:"network_id"`
	Revision  int64             `json:"revision"`
	Answers   []AttributeAnswer `json:"answers"`
}

// AttributeFeedRequest holds JSON search conditions. The zero value requests the default page.
type AttributeFeedRequest struct {
	Countries []string `json:"countries,omitempty"`

	Locale string `json:"locale,omitempty"`
	Cursor string `json:"cursor,omitempty"`
	Limit  *int64 `json:"limit,omitempty"`
	// Scope accepts nearby, world.
	Scope    string   `json:"scope,omitempty"`
	RadiusKM *int64   `json:"radius_km,omitempty"`
	Lat      *float64 `json:"lat,omitempty"`
	Lon      *float64 `json:"lon,omitempty"`
	City     string   `json:"city,omitempty"`
	Country  string   `json:"country,omitempty"`
	AgeMin   *int64   `json:"age_min,omitempty"`
	AgeMax   *int64   `json:"age_max,omitempty"`
	// Gender accepts male, female.
	Gender          string               `json:"gender,omitempty"`
	Language        string               `json:"language,omitempty"`
	VerifiedOnly    *bool                `json:"verified_only,omitempty"`
	Background      *bool                `json:"background,omitempty"`
	IncludeViewOnly *bool                `json:"include_view_only,omitempty"`
	Conditions      []AttributeCondition `json:"conditions,omitempty"`
}

// ExcludedMaterial represents the ExcludedMaterial schema in the partner API.
type ExcludedMaterial struct {
	// Type accepts bio, photo, video, poster.
	Type     string `json:"type"`
	Position *int64 `json:"position,omitempty"`
	Reason   string `json:"reason"`
}

// AttributeProfile includes only displayable values. CanLike can be absent, true or false.
type AttributeProfile struct {
	Profile
	CanLike    *bool              `json:"can_like,omitempty"`
	Attributes []DisplayAttribute `json:"attributes"`
}

// MatchDetails represents the MatchDetails schema in the partner API.
type MatchDetails struct {
	MatchID   string  `json:"match_id"`
	CreatedAt string  `json:"created_at"`
	With      Profile `json:"with"`
	Frozen    bool    `json:"frozen"`
	// FreezeReason accepts account_deleting, suspended, partner_suspended.
	FreezeReason string   `json:"freeze_reason,omitempty"`
	UnreadCount  *int64   `json:"unread_count,omitempty"`
	LastMessage  *Message `json:"last_message,omitempty"`
}

// IncomingLikeResult contains either a sender and like date or an existing match ID.
type IncomingLikeResult struct {
	From    *Profile `json:"from,omitempty"`
	LikedAt string   `json:"liked_at,omitempty"`
	Super   *bool    `json:"super,omitempty"`
	MatchID string   `json:"match_id,omitempty"`
}

// MemberFilters uses a cursor within a sync and the last sync timestamp between syncs.
type MemberFilters struct {
	Limit   *int64 `json:"limit,omitempty"`
	Network *bool  `json:"network,omitempty"`
	Since   string `json:"since,omitempty"`
	Cursor  string `json:"cursor,omitempty"`
}

// CatalogField represents the CatalogField schema in the partner API.
type CatalogField struct {
	Key     string `json:"key"`
	Version int64  `json:"version"`
	// Type accepts single, multi, boolean, number, text.
	Type        string            `json:"type"`
	Label       map[string]string `json:"label"`
	AllowedUses []string          `json:"allowed_uses,omitempty"`
	Unit        string            `json:"unit,omitempty"`
	Min         *float64          `json:"min,omitempty"`
	Max         *float64          `json:"max,omitempty"`
	Options     []AttributeOption `json:"options,omitempty"`
}

// PhotoCounts represents the PhotoCounts schema in the partner API.
type PhotoCounts struct {
	Approved int64 `json:"approved"`
	Pending  int64 `json:"pending"`
	Rejected int64 `json:"rejected"`
}

// UnavailableMedium represents the UnavailableMedium schema in the partner API.
type UnavailableMedium struct {
	// Type accepts photo, video, poster.
	Type     string `json:"type"`
	Position int64  `json:"position"`
}

// RejectedMedium represents the RejectedMedium schema in the partner API.
type RejectedMedium struct {
	// Type accepts photo, video, poster.
	Type     string `json:"type"`
	Position int64  `json:"position"`
	URL      string `json:"url"`
	Reason   string `json:"reason"`
}

// AttributeDefinition represents the AttributeDefinition schema in the partner API.
type AttributeDefinition struct {
	Key string `json:"key"`
	// Type accepts boolean, number.
	Type  string            `json:"type"`
	Label map[string]string `json:"label"`
	Unit  string            `json:"unit,omitempty"`
}

// CatalogPartner represents the CatalogPartner schema in the partner API.
type CatalogPartner struct {
	PartnerID string `json:"partner_id"`
	Name      string `json:"name"`
}

// SourceCatalog represents the SourceCatalog schema in the partner API.
type SourceCatalog struct {
	PartnerID string           `json:"partner_id"`
	Name      string           `json:"name"`
	Fields    []CatalogField   `json:"fields"`
	Bindings  []MappingBinding `json:"bindings"`
}

// MappingRule represents the MappingRule schema in the partner API.
type MappingRule struct {
	Local  MappingLocal  `json:"local"`
	Source MappingSource `json:"source"`
	Accept []string      `json:"accept,omitempty"`
	Reject []string      `json:"reject,omitempty"`
	Min    *float64      `json:"min,omitempty"`
	Max    *float64      `json:"max,omitempty"`
}

// MappingWarning represents the MappingWarning schema in the partner API.
type MappingWarning struct {
	// Section accepts published, bindings, rules.
	Section string `json:"section"`
	Index   int64  `json:"index"`
}

// AttributeField represents the AttributeField schema in the partner API.
type AttributeField struct {
	Key     string `json:"key"`
	Version int64  `json:"version"`
	// Type accepts single, multi, number, boolean, text.
	Type        string            `json:"type"`
	Label       map[string]string `json:"label"`
	AllowedUses []string          `json:"allowed_uses"`
	Unit        string            `json:"unit,omitempty"`
	Min         *float64          `json:"min,omitempty"`
	Max         *float64          `json:"max,omitempty"`
	Options     []AttributeOption `json:"options,omitempty"`
}

// AttributeAnswer holds a code, text, list of codes, boolean or decimal value.
type AttributeAnswer struct {
	Field   string   `json:"field"`
	Version int64    `json:"version"`
	Uses    []string `json:"uses"`
	Value   any      `json:"value"`
}

// DisplayAttribute represents the DisplayAttribute schema in the partner API.
type DisplayAttribute struct {
	Field   string   `json:"field"`
	Version int64    `json:"version"`
	Type    string   `json:"type"`
	Locale  string   `json:"locale"`
	Label   string   `json:"label"`
	Display []string `json:"display"`
}

// AttributeRange represents the AttributeRange schema in the partner API.
type AttributeRange struct {
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
}

// AttributeOption represents the AttributeOption schema in the partner API.
type AttributeOption struct {
	Key   string            `json:"key"`
	Label map[string]string `json:"label"`
}

// MemberSummary describes a current registration or a deletion tombstone.
type MemberSummary struct {
	LocalID   string `json:"local_id"`
	NetworkID string `json:"network_id,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
	Network   *bool  `json:"network,omitempty"`
	Visible   *bool  `json:"visible,omitempty"`
	Deleted   *bool  `json:"deleted,omitempty"`
	DeletedAt string `json:"deleted_at,omitempty"`
}
