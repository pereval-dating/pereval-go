package pereval

import (
	"context"
	"net/http"
	"net/url"
)

// PhotoMessageRequest holds a JPEG attachment and optional caption.
type PhotoMessageRequest struct {
	LocalID         string `json:"local_id,omitempty"`
	From            string `json:"from,omitempty"`
	ClientMessageID string `json:"client_message_id"`
	JPEG            []byte `json:"photo_jpeg"`
	Text            string `json:"text,omitempty"`
	ReplyTo         string `json:"reply_to,omitempty"`
}

// VoiceMessageRequest holds a WebM, Ogg or MP4 recording.
type VoiceMessageRequest struct {
	LocalID         string `json:"local_id,omitempty"`
	From            string `json:"from,omitempty"`
	ClientMessageID string `json:"client_message_id"`
	Audio           []byte `json:"audio"`
	ReplyTo         string `json:"reply_to,omitempty"`
}

// VideoNoteRequest holds a WebM or MP4 video with audio.
type VideoNoteRequest struct {
	LocalID         string `json:"local_id,omitempty"`
	From            string `json:"from,omitempty"`
	ClientMessageID string `json:"client_message_id"`
	Video           []byte `json:"video"`
	ReplyTo         string `json:"reply_to,omitempty"`
}

func (s MessagesService) SendPhoto(ctx context.Context, match string, input PhotoMessageRequest) (*Message, error) {
	return s.sendMedia(ctx, match, "photos", input)
}

func (s MessagesService) SendVoice(ctx context.Context, match string, input VoiceMessageRequest) (*Message, error) {
	return s.sendMedia(ctx, match, "voice", input)
}

func (s MessagesService) SendVideoNote(ctx context.Context, match string, input VideoNoteRequest) (*Message, error) {
	return s.sendMedia(ctx, match, "video-note", input)
}

func (s MessagesService) sendMedia(ctx context.Context, match, resource string, input any) (*Message, error) {
	var out Message
	err := s.client.do(ctx, http.MethodPost, "/v2/matches/"+url.PathEscape(match)+"/"+resource, input, &out)
	return &out, err
}

func (s MessagesService) GetPhoto(ctx context.Context, match, message, viewer string) (*MediaResponse, error) {
	return s.getMedia(ctx, match, message, viewer, "photo", "", "image/jpeg")
}

func (s MessagesService) GetVoice(ctx context.Context, match, message, viewer, byteRange string) (*MediaResponse, error) {
	return s.getMedia(ctx, match, message, viewer, "voice", byteRange, "audio/mp4")
}

func (s MessagesService) GetVideoNote(ctx context.Context, match, message, viewer, byteRange string) (*MediaResponse, error) {
	return s.getMedia(ctx, match, message, viewer, "video-note", byteRange, "video/mp4")
}

func (s MessagesService) getMedia(ctx context.Context, match, message, viewer, part, byteRange, contentType string) (*MediaResponse, error) {
	path := messagePath(match, message) + "/" + part + "?" + url.Values{"as": {viewer}}.Encode()
	return s.client.fetchMedia(ctx, http.MethodGet, path, byteRange, contentType)
}

func (s MessagesService) SetLike(ctx context.Context, match, message, viewer string, liked bool) error {
	return s.client.do(ctx, http.MethodPut, messagePath(match, message)+"/like", map[string]any{"as": viewer, "liked": liked}, nil)
}

func messagePath(match, message string) string {
	return "/v2/matches/" + url.PathEscape(match) + "/messages/" + url.PathEscape(message)
}
