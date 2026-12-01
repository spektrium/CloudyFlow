// Copyright 2021 Woodpecker Authors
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

import (
	"crypto/sha256"
	"encoding/base32"
	"fmt"
	"maps"

	"github.com/tink-crypto/tink-go/v2/subtle/random"

	"go.woodpecker-ci.org/woodpecker/v3/pipeline"
)

type Agent struct {
	ID      int64  `json:"id"            xorm:"pk autoincr 'id'"`
	Created int64  `json:"created"       xorm:"created"`
	Updated int64  `json:"updated"       xorm:"updated"`
	Name    string `json:"name"          xorm:"name"`
	OwnerID int64  `json:"owner_id"      xorm:"'owner_id'"`
	// Token is the agent's own secret. A response never includes it.
	Token        string            `json:"-"              xorm:"token"`
	TokenHash    string            `json:"-"             xorm:"VARCHAR(64) INDEX 'token_hash'"`
	LastContact  int64             `json:"last_contact"  xorm:"last_contact"`
	LastWork     int64             `json:"last_work"     xorm:"last_work"` // last time the agent did something, this value is used to determine if the agent is still doing work used by the autoscaler
	Platform     string            `json:"platform"      xorm:"VARCHAR(100) 'platform'"`
	Backend      string            `json:"backend"       xorm:"VARCHAR(100) 'backend'"`
	Capacity     int32             `json:"capacity"      xorm:"capacity"`
	Version      string            `json:"version"       xorm:"'version'"`
	NoSchedule   bool              `json:"no_schedule"   xorm:"no_schedule"`
	CustomLabels map[string]string `json:"custom_labels" xorm:"JSON 'custom_labels'"`
	// OrgID is counted as unset if set to -1, this is done to ensure a new(Agent) still enforce the OrgID check by default
	OrgID int64 `json:"org_id" xorm:"INDEX 'org_id'"`
	// Server side enforced agent filters
	Filters map[string]string `json:"filters" xorm:"'filters' json"`
	// State is pending until the first connection, then active, paused, draining or revoked.
	// An empty state is an agent created before enrollment and keeps the old behavior.
	State string `json:"state,omitempty" xorm:"VARCHAR(32) 'state'"`
	// EnrollmentExpires is the unix time after which a pending enrollment is refused.
	EnrollmentExpires int64 `json:"-" xorm:"enrollment_expires"`
	// EnrollmentUsed is set on the first connection so the same enrollment cannot register another agent.
	EnrollmentUsed bool `json:"-" xorm:"enrollment_used"`
	// RepoID limits the agent to one project. Zero means no project scope.
	RepoID int64 `json:"repo_id,omitempty" xorm:"INDEX 'repo_id'"`
} //	@name	Agent

const (
	AgentPending  = "pending"
	AgentActive   = "active"
	AgentPaused   = "paused"
	AgentDraining = "draining"
	AgentRevoked  = "revoked"
)

const (
	IDNotSet = -1
)

// TableName return database table name for xorm.
func (Agent) TableName() string {
	return "agents"
}

func (a *Agent) IsSystemAgent() bool {
	return a.OwnerID == IDNotSet &&
		a.OrgID == IDNotSet
}

func GenerateNewAgentToken() string {
	return base32.StdEncoding.EncodeToString(random.GetRandomBytes(32))
}

// HashAgentToken returns the key agents are looked up by in SQL.
// SQL string compares are not constant time, so the database must never compare the token itself.
func HashAgentToken(token string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(token)))
}

func (a *Agent) GetServerLabels() (map[string]string, error) {
	// clone, the returned map is amended below and must not leak back into the agent
	filters := maps.Clone(a.Filters)
	if filters == nil {
		filters = make(map[string]string)
	}

	// enforce filters for user and organization agents
	if a.OrgID != IDNotSet {
		filters[pipeline.LabelFilterOrg] = fmt.Sprintf("%d", a.OrgID)
	} else {
		filters[pipeline.LabelFilterOrg] = "*"
	}

	return filters, nil
}

func (a *Agent) CanAccessRepo(repo *Repo) bool {
	if repo == nil {
		return false
	}
	// a project scope is tighter than the organization scope
	if a.RepoID > 0 && a.RepoID != repo.ID {
		return false
	}

	// global agent, including one limited only by project
	if a.OrgID == IDNotSet {
		return true
	}

	// agent has access to the organization
	if a.OrgID == repo.OrgID {
		return true
	}

	return false
}
