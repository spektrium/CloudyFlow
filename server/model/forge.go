// Copyright 2024 Woodpecker Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package model

const (
	// ID of the primary forge.
	// This forge is set up via environment variables.
	PrimaryForgeID = 1
)

type ForgeType string

const (
	ForgeTypeGithub              ForgeType = "github"
	ForgeTypeGitlab              ForgeType = "gitlab"
	ForgeTypeGitea               ForgeType = "gitea"
	ForgeTypeForgejo             ForgeType = "forgejo"
	ForgeTypeBitbucket           ForgeType = "bitbucket"
	ForgeTypeBitbucketDatacenter ForgeType = "bitbucket-dc"
	ForgeTypeAddon               ForgeType = "addon"
)

type Forge struct {
	ID                int64          `json:"id"                           xorm:"pk autoincr 'id'"`
	Type              ForgeType      `json:"type"                         xorm:"VARCHAR(250)"`
	Name              string         `json:"name,omitempty"               xorm:"VARCHAR(250) 'name'"`
	URL               string         `json:"url"                          xorm:"VARCHAR(500) 'url'"`
	OAuthClientID     string         `json:"client,omitempty"             xorm:"VARCHAR(250) 'oauth_client_id'"`
	OAuthClientSecret string         `json:"-"                            xorm:"VARCHAR(250) 'oauth_client_secret'"` // do not expose client secret
	SkipVerify        bool           `json:"skip_verify,omitempty"        xorm:"bool"`
	OAuthHost         string         `json:"oauth_host,omitempty"         xorm:"VARCHAR(250) 'oauth_host'"` // public url for oauth if different from url
	Orgs              []string       `json:"orgs,omitempty"               xorm:"json 'orgs'"`               // members of those orgs may log in using this forge, in addition to the globally allowed ones
	AdditionalOptions map[string]any `json:"additional_options,omitempty" xorm:"json"`
	// Access is the method this connection already supports. Gitea and Forgejo use oauth.
	Access string `json:"access,omitempty" xorm:"VARCHAR(32) 'access'"`
	// Status is the last connection test: empty, ok, or error.
	Status string `json:"status,omitempty" xorm:"VARCHAR(32) 'status'"`
	// LastError is the last test failure. It must not contain a secret.
	LastError string `json:"last_error,omitempty" xorm:"TEXT 'last_error'"`
	// Capabilities is computed for the response. It is not a column.
	Capabilities []string `json:"capabilities,omitempty" xorm:"-"`
} //	@name	Forge

// TableName returns the database table name for xorm.
func (Forge) TableName() string {
	return "forges"
}

// PublicCopy returns a copy of the forge without sensitive information and technical details.
func (f *Forge) PublicCopy() *Forge {
	forge := &Forge{
		ID:           f.ID,
		Type:         f.Type,
		Name:         f.Name,
		URL:          f.URL,
		Access:       f.ListedAccess(),
		Status:       f.Status,
		Capabilities: ForgeCapabilities(f.Type),
	}

	return forge
}

// ListedAccess is the access method a response may show. Gitea and Forgejo
// already sign in with OAuth, so an empty column still means oauth.
func (f *Forge) ListedAccess() string {
	if f.Access != "" {
		return f.Access
	}
	return ForgeAccess(f.Type)
}

// ForgeAccess is the access method this package can offer for a type.
func ForgeAccess(t ForgeType) string {
	switch t {
	case ForgeTypeGitea, ForgeTypeForgejo:
		return "oauth"
	default:
		return ""
	}
}

// ForgeCapabilities lists what this package actually wires for a type.
// GitHub, GitLab, Bitbucket and addon stay available as they already were.
func ForgeCapabilities(t ForgeType) []string {
	switch t {
	case ForgeTypeGitea, ForgeTypeForgejo:
		return []string{"oauth", "webhook"}
	default:
		return nil
	}
}

// ForgeWithOAuthClientSecret allows to update the client secret.
type ForgeWithOAuthClientSecret struct {
	Forge
	OAuthClientSecret string `json:"oauth_client_secret"`
} //	@name	ForgeWithOAuthClientSecret
