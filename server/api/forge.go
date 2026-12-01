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

package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"go.woodpecker-ci.org/woodpecker/v3/server"
	"go.woodpecker-ci.org/woodpecker/v3/server/forge"
	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/router/middleware/session"
	"go.woodpecker-ci.org/woodpecker/v3/server/store"
)

// GetForges
//
//	@Summary	List forges
//	@Router		/forges [get]
//	@Produce	json
//	@Success	200	{array}	Forge
//	@Tags		Forges
//	@Param		Authorization	header	string	false	"Insert your personal access token"				default(Bearer <personal access token>)
//	@Param		page			query	int		false	"for response pagination, page offset number"	default(1)
//	@Param		perPage			query	int		false	"for response pagination, max items per page"	default(50)
func GetForges(c *gin.Context) {
	forges, err := store.FromContext(c).ForgeList(session.Pagination(c).All())
	if err != nil {
		c.String(http.StatusInternalServerError, "Error getting forge list. %s", err)
		return
	}

	admin := false
	if user := session.User(c); user != nil && user.Admin {
		admin = true
	}
	for i, row := range forges {
		forges[i] = presentForge(row, admin)
	}

	c.JSON(http.StatusOK, forges)
}

// GetForge
//
//	@Summary	Get a forge
//	@Router		/forges/{forge_id} [get]
//	@Produce	json
//	@Success	200	{object}	Forge
//	@Tags		Forges
//	@Param		Authorization	header	string	false	"Insert your personal access token"	default(Bearer <personal access token>)
//	@Param		forge_id		path	int		true	"the forge's id"
func GetForge(c *gin.Context) {
	forgeID, err := strconv.ParseInt(c.Param("forge_id"), 10, 64)
	if err != nil {
		_ = c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	forge, err := store.FromContext(c).ForgeGet(forgeID)
	if err != nil {
		handleDBError(c, err)
		return
	}

	admin := false
	if user := session.User(c); user != nil && user.Admin {
		admin = true
	}
	c.JSON(http.StatusOK, presentForge(forge, admin))
}

// PatchForge
//
//	@Summary	Update a forge
//	@Router		/forges/{forge_id} [patch]
//	@Produce	json
//	@Success	200	{object}	Forge
//	@Tags		Forges
//	@Param		Authorization	header	string						true	"Insert your personal access token"	default(Bearer <personal access token>)
//	@Param		forge_id		path	int							true	"the forge's id"
//	@Param		forgeData		body	ForgeWithOAuthClientSecret	true	"the forge's data"
func PatchForge(c *gin.Context) {
	_store := store.FromContext(c)

	in := &model.ForgeWithOAuthClientSecret{}
	err := c.Bind(in)
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	forgeID, err := strconv.ParseInt(c.Param("forge_id"), 10, 64)
	if err != nil {
		_ = c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	forge, err := _store.ForgeGet(forgeID)
	if err != nil {
		handleDBError(c, err)
		return
	}
	forge.URL = in.URL
	forge.Type = in.Type
	forge.Name = in.Name
	forge.OAuthClientID = in.OAuthClientID
	forge.OAuthHost = in.OAuthHost
	forge.SkipVerify = in.SkipVerify
	forge.Orgs = in.Orgs
	forge.AdditionalOptions = in.AdditionalOptions
	if in.OAuthClientSecret != "" {
		forge.OAuthClientSecret = in.OAuthClientSecret
	}
	if in.Access != "" {
		forge.Access = in.Access
	} else if forge.Access == "" {
		forge.Access = model.ForgeAccess(forge.Type)
	}

	if !allowedAccess(forge.Type, forge.Access) {
		c.String(http.StatusBadRequest, "this forge does not support that access method")
		return
	}
	err = _store.ForgeUpdate(forge)
	if err != nil {
		c.AbortWithStatus(http.StatusConflict)
		return
	}
	// drop the cached forge, so the next use sets it up with the new config
	if server.Config.Services.Manager != nil {
		server.Config.Services.Manager.RemoveForge(forgeID)
	}

	c.JSON(http.StatusOK, presentForge(forge, true))
}

// PostForge
//
//	@Summary		Create a new forge
//	@Description	Creates a new forge with a random token
//	@Router			/forges [post]
//	@Produce		json
//	@Success		200	{object}	Forge
//	@Tags			Forges
//	@Param			Authorization	header	string						true	"Insert your personal access token"	default(Bearer <personal access token>)
//	@Param			forge			body	ForgeWithOAuthClientSecret	true	"the forge's data (only 'name' and 'no_schedule' are read)"
func PostForge(c *gin.Context) {
	in := &model.ForgeWithOAuthClientSecret{}
	err := c.Bind(in)
	if err != nil {
		c.String(http.StatusBadRequest, err.Error())
		return
	}

	access := in.Access
	if access == "" {
		access = model.ForgeAccess(in.Type)
	}
	if !allowedAccess(in.Type, access) {
		c.String(http.StatusBadRequest, "this forge does not support that access method")
		return
	}
	forge := &model.Forge{
		URL:               in.URL,
		Type:              in.Type,
		Name:              in.Name,
		OAuthClientID:     in.OAuthClientID,
		OAuthClientSecret: in.OAuthClientSecret,
		OAuthHost:         in.OAuthHost,
		SkipVerify:        in.SkipVerify,
		Orgs:              in.Orgs,
		AdditionalOptions: in.AdditionalOptions,
		Access:            access,
	}
	_store := store.FromContext(c)
	if err = _store.ForgeCreate(forge); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	actor := int64(0)
	if user := session.User(c); user != nil {
		actor = user.ID
	}
	writeObjectAudit(_store, actor, "forge_create", "forge", forge.ID)
	c.JSON(http.StatusOK, presentForge(forge, true))
}

// DeleteForge
//
//	@Summary	Delete a forge
//	@Router		/forges/{forge_id} [delete]
//	@Produce	plain
//	@Success	200
//	@Tags		Forges
//	@Param		Authorization	header	string	true	"Insert your personal access token"	default(Bearer <personal access token>)
//	@Param		forge_id		path	int		true	"the forge's id"
func DeleteForge(c *gin.Context) {
	_store := store.FromContext(c)

	forgeID, err := strconv.ParseInt(c.Param("forge_id"), 10, 64)
	if err != nil {
		_ = c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	forge, err := _store.ForgeGet(forgeID)
	if err != nil {
		handleDBError(c, err)
		return
	}

	if err = _store.ForgeDelete(forge); err != nil {
		c.String(http.StatusInternalServerError, "Error deleting user. %s", err)
		return
	}
	if server.Config.Services.Manager != nil {
		server.Config.Services.Manager.RemoveForge(forgeID)
	}
	c.Status(http.StatusNoContent)
}

func allowedAccess(kind model.ForgeType, access string) bool {
	switch kind {
	case model.ForgeTypeGitea, model.ForgeTypeForgejo:
		return access == "" || access == "oauth"
	default:
		return access == "" || access == model.ForgeAccess(kind)
	}
}

func presentForge(f *model.Forge, admin bool) *model.Forge {
	if f == nil {
		return nil
	}
	if !admin {
		return f.PublicCopy()
	}
	out := *f
	out.Capabilities = model.ForgeCapabilities(f.Type)
	out.Access = f.ListedAccess()
	return &out
}

// PostForgeTest checks the Gitea or Forgejo version endpoint and stores the result.
func PostForgeTest(c *gin.Context) {
	_store := store.FromContext(c)
	forgeID, err := strconv.ParseInt(c.Param("forge_id"), 10, 64)
	if err != nil {
		_ = c.AbortWithError(http.StatusBadRequest, err)
		return
	}
	row, err := _store.ForgeGet(forgeID)
	if err != nil {
		handleDBError(c, err)
		return
	}
	if err = forge.Probe(c, row); err != nil {
		row.Status = "error"
		row.LastError = err.Error()
	} else {
		row.Status = "ok"
		row.LastError = ""
	}
	if err = _store.ForgeUpdate(row); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	if server.Config.Services.Manager != nil {
		server.Config.Services.Manager.RemoveForge(forgeID)
	}
	actor := int64(0)
	if user := session.User(c); user != nil {
		actor = user.ID
	}
	writeObjectAudit(_store, actor, "forge_test", "forge", row.ID)
	c.JSON(http.StatusOK, presentForge(row, true))
}

// GetForgeDeliveries lists recent webhook deliveries. The rows have no secret and no signature.
func GetForgeDeliveries(c *gin.Context) {
	forgeID, err := strconv.ParseInt(c.Param("forge_id"), 10, 64)
	if err != nil {
		_ = c.AbortWithError(http.StatusBadRequest, err)
		return
	}
	_store := store.FromContext(c)
	if _, err = _store.ForgeGet(forgeID); err != nil {
		handleDBError(c, err)
		return
	}
	rows, err := _store.DeliveryList(forgeID)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, rows)
}
