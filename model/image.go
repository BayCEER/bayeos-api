package model

// Image is a base64-encoded image returned by the bulk image endpoint. The
// data field intentionally excludes the "data:<mime>;base64," prefix so the
// client can build the data URL it needs.
type Image struct {
	ID       int32  `json:"id"`
	MimeType string `json:"mime_type"`
	Data     string `json:"data"`
}

// AllImages contains every image readable by an authenticated user, keyed by
// the owning user or user group id.
type AllImages struct {
	Users  map[int32]Image `json:"users"`
	Groups map[int32]Image `json:"groups"`
}
