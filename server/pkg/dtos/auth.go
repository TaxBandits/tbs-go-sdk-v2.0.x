package dtos

// AuthTokenRequest is the request payload for obtaining an access token. Forms holds the token
// categories, which are required for every scope except FullAccess.
type AuthTokenRequest struct {
	Scope string   `json:"scope" binding:"required"`
	Forms []string `json:"forms"`
}
