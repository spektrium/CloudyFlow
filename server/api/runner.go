// Copyright 2026 Woodpecker Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package api

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"

	"go.woodpecker-ci.org/woodpecker/v3/server"
	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/router/middleware/session"
	"go.woodpecker-ci.org/woodpecker/v3/server/store"
)

const enrollmentTTL = 15 * time.Minute

// agentCreated is the one response that shows the enrollment. Later reads omit it.
type agentCreated struct {
	model.Agent
	Enrollment string `json:"enrollment"`
	Command    string `json:"command"`
	Note       string `json:"note"`
}

func applyAgentSchedule(agent, in *model.Agent) bool {
	if agent.State == model.AgentRevoked {
		return false
	}
	agent.NoSchedule = in.NoSchedule
	if !in.NoSchedule && (agent.State == model.AgentPaused || agent.State == model.AgentDraining) {
		agent.State = model.AgentActive
	}
	return true
}

func newPendingAgent(name string, ownerID, orgID, repoID int64, noSchedule bool, filters map[string]string) (*model.Agent, string) {
	secret := model.GenerateNewAgentToken()
	if orgID == 0 {
		orgID = model.IDNotSet
	}
	return &model.Agent{
		Name:              name,
		OwnerID:           ownerID,
		OrgID:             orgID,
		RepoID:            repoID,
		NoSchedule:        noSchedule,
		Token:             secret,
		Filters:           filters,
		State:             model.AgentPending,
		EnrollmentExpires: time.Now().Add(enrollmentTTL).Unix(),
	}, secret
}

func writeAgentSetup(c *gin.Context, agent *model.Agent, secret, backend string) {
	command, note := runnerCommand(server.Config.Server.Host, server.Config.Server.GrpcAddr, backend, secret)
	c.JSON(http.StatusOK, agentCreated{
		Agent:      *agent,
		Enrollment: secret,
		Command:    command,
		Note:       note,
	})
}

// runnerCommand uses the public host, the server grpc address, and the real
// agent binary. There is no published image, so the note points at the Dockerfile.
func runnerCommand(publicHost, grpcAddr, backend, secret string) (string, string) {
	parts := []string{
		"WOODPECKER_SERVER=" + agentServerAddress(publicHost, grpcAddr),
		"WOODPECKER_AGENT_SECRET=" + secret,
	}
	switch backend {
	case "docker", "local", "kubernetes":
		parts = append(parts, "WOODPECKER_BACKEND="+backend)
	}
	parts = append(parts, "woodpecker-agent")
	note := "No image is published. Build the agent locally with docker build -f docker/Dockerfile.agent.multiarch -t cloudyflow-agent ."
	return strings.Join(parts, " "), note
}

func agentServerAddress(publicHost, grpcAddr string) string {
	if strings.HasPrefix(grpcAddr, "unix://") {
		return grpcAddr
	}
	port := "9000"
	if i := strings.LastIndex(grpcAddr, ":"); i >= 0 && i < len(grpcAddr)-1 {
		port = grpcAddr[i+1:]
	}
	host := strings.TrimSpace(publicHost)
	host = strings.TrimPrefix(host, "https://")
	host = strings.TrimPrefix(host, "http://")
	host = strings.TrimRight(host, "/")
	if host == "" {
		return ":" + port
	}
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	return host + ":" + port
}

func PostAgentPause(c *gin.Context)  { setAgentRunState(c, model.AgentPaused) }
func PostAgentDrain(c *gin.Context)  { setAgentRunState(c, model.AgentDraining) }
func PostAgentRevoke(c *gin.Context) { setAgentRunState(c, model.AgentRevoked) }

// setAgentRunState changes whether an agent may take new work.
// Pause and drain both stop new tasks. Neither cancels a task the agent already took.
// Revoke rejects the next heartbeat by clearing the agent token.
func setAgentRunState(c *gin.Context, state string) {
	_store := store.FromContext(c)
	agentID, err := strconv.ParseInt(c.Param("agent_id"), 10, 64)
	if err != nil {
		_ = c.AbortWithError(http.StatusBadRequest, err)
		return
	}
	agent, err := _store.AgentFind(agentID)
	if err != nil {
		handleDBError(c, err)
		return
	}
	if agent.State == model.AgentRevoked {
		c.String(http.StatusConflict, "agent is revoked")
		return
	}
	agent.State = state
	agent.NoSchedule = true
	if state == model.AgentRevoked {
		agent.Token = ""
	}
	if err = _store.AgentUpdate(agent); err != nil {
		c.String(http.StatusInternalServerError, "Error updating agent. %s", err)
		return
	}
	if server.Config.Services.Scheduler != nil {
		server.Config.Services.Scheduler.KickAgentWorkers(agent.ID)
	}
	actor := int64(0)
	if user := session.User(c); user != nil {
		actor = user.ID
	}
	writeObjectAudit(_store, actor, "agent_"+state, "agent", agent.ID)
	c.JSON(http.StatusOK, agent)
}

func writeObjectAudit(s store.Store, actor int64, action, object string, objectID int64) {
	if err := s.AuditCreate(&model.AuditEvent{
		Created:     time.Now().Unix(),
		ActorUserID: actor,
		Action:      action,
		ObjectType:  object,
		ObjectID:    objectID,
		Result:      "success",
	}); err != nil {
		log.Error().Err(err).Str("action", action).Msg("cannot write audit")
	}
}
