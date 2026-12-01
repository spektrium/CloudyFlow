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
	"encoding/base32"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"github.com/tink-crypto/tink-go/v2/subtle/random"

	"go.woodpecker-ci.org/woodpecker/v3/server"
	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/router/middleware/session"
	"go.woodpecker-ci.org/woodpecker/v3/server/services/identity"
	"go.woodpecker-ci.org/woodpecker/v3/server/store"
	"go.woodpecker-ci.org/woodpecker/v3/server/store/types"
	"go.woodpecker-ci.org/woodpecker/v3/shared/httputil"
	"go.woodpecker-ci.org/woodpecker/v3/shared/token"
)

type setupBody struct {
	Token    string `json:"token"`
	Login    string `json:"login"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginBody struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type passwordBody struct {
	Current string `json:"current"`
	Next    string `json:"next"`
}

type personalTokenBody struct {
	Name    string `json:"name"`
	Expires int64  `json:"expires"`
}

type personalTokenCreated struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Expires int64  `json:"expires,omitempty"`
	Token   string `json:"token"`
}

// GetSetup reports whether the first administrator can still be created.
// The bootstrap secret is never included.
func GetSetup(c *gin.Context) {
	count, err := store.FromContext(c).CountAdmins()
	if err != nil {
		c.String(http.StatusInternalServerError, "Error reading administrators. %s", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"bootstrap": count == 0 && server.Config.Server.BootstrapToken != "",
	})
}

// PostSetup creates the first local administrator when the bootstrap secret matches.
func PostSetup(c *gin.Context) {
	var body setupBody
	if err := c.BindJSON(&body); err != nil {
		c.String(http.StatusBadRequest, "invalid request")
		return
	}
	_store := store.FromContext(c)
	if server.Config.Server.BootstrapToken == "" {
		c.String(http.StatusNotFound, "setup is not available")
		return
	}
	count, err := _store.CountAdmins()
	if err != nil {
		c.String(http.StatusInternalServerError, "Error reading administrators. %s", err)
		return
	}
	if count > 0 {
		c.String(http.StatusConflict, "an administrator already exists")
		return
	}
	if !identity.SameSecret(body.Token, server.Config.Server.BootstrapToken) {
		c.String(http.StatusForbidden, "setup secret was rejected")
		return
	}
	user, err := newLocalAdmin(_store, body.Login, body.Email, body.Password)
	if err != nil {
		writeIdentityErr(c, err)
		return
	}
	writeIdentityAudit(_store, user.ID, "bootstrap")
	if err := issueSession(c, user); err != nil {
		c.String(http.StatusInternalServerError, "Error creating session. %s", err)
		return
	}
	c.JSON(http.StatusOK, user)
}

// PostRecover sets a new password on an existing administrator.
// It does not create an account and does not look the administrator up by email.
func PostRecover(c *gin.Context) {
	var body setupBody
	if err := c.BindJSON(&body); err != nil {
		c.String(http.StatusBadRequest, "invalid request")
		return
	}
	if server.Config.Server.BootstrapToken == "" {
		c.String(http.StatusNotFound, "setup is not available")
		return
	}
	if !identity.SameSecret(body.Token, server.Config.Server.BootstrapToken) {
		c.String(http.StatusForbidden, "setup secret was rejected")
		return
	}
	_store := store.FromContext(c)
	user, err := _store.GetUserByLogin(model.LocalForgeID, strings.TrimSpace(body.Login))
	if errors.Is(err, types.ErrRecordNotExist) {
		user = nil
	} else if err != nil {
		c.String(http.StatusInternalServerError, "Error reading user. %s", err)
		return
	}
	if user == nil || !user.Admin {
		c.String(http.StatusNotFound, "administrator was not found")
		return
	}
	hash, err := identity.HashPassword(body.Password)
	if err != nil {
		writeIdentityErr(c, err)
		return
	}
	user.PasswordHash = hash
	identity.NoteSuccess(user)
	if err := _store.UpdateUser(user); err != nil {
		c.String(http.StatusInternalServerError, "Error updating user. %s", err)
		return
	}
	writeIdentityAudit(_store, user.ID, "recover")
	noContent(c)
}

// PostLocalLogin starts a session for a name or, for a local account, an email.
func PostLocalLogin(c *gin.Context) {
	var body loginBody
	if err := c.BindJSON(&body); err != nil {
		c.String(http.StatusBadRequest, "invalid request")
		return
	}
	_store := store.FromContext(c)
	users, err := _store.ListPasswordUsers()
	if err != nil {
		c.String(http.StatusInternalServerError, "Error reading users. %s", err)
		return
	}
	user, err := identity.FindPasswordUser(users, body.Login)
	if err != nil {
		c.String(http.StatusConflict, "login matches more than one account")
		return
	}
	now := time.Now()
	if user == nil || !identity.CheckPassword(user.PasswordHash, body.Password) {
		if user != nil && !identity.Locked(user, now) {
			identity.NoteFailure(user, now)
			if err := _store.UpdateUser(user); err != nil {
				log.Error().Err(err).Msg("cannot record a failed login")
			}
		}
		c.String(http.StatusUnauthorized, "invalid login")
		return
	}
	if identity.Locked(user, now) {
		c.String(http.StatusTooManyRequests, "account is temporarily locked")
		return
	}
	if user.Disabled {
		c.String(http.StatusForbidden, "account is disabled")
		return
	}
	identity.NoteSuccess(user)
	if err := _store.UpdateUser(user); err != nil {
		c.String(http.StatusInternalServerError, "Error updating user. %s", err)
		return
	}
	if err := issueSession(c, user); err != nil {
		c.String(http.StatusInternalServerError, "Error creating session. %s", err)
		return
	}
	c.JSON(http.StatusOK, user)
}

// PostPassword changes the password of the signed-in user.
// OAuth fields are left as they are.
func PostPassword(c *gin.Context) {
	var body passwordBody
	if err := c.BindJSON(&body); err != nil {
		c.String(http.StatusBadRequest, "invalid request")
		return
	}
	user := session.User(c)
	if user.PasswordHash != "" && !identity.CheckPassword(user.PasswordHash, body.Current) {
		c.String(http.StatusUnauthorized, "invalid login")
		return
	}
	hash, err := identity.HashPassword(body.Next)
	if err != nil {
		writeIdentityErr(c, err)
		return
	}
	user.PasswordHash = hash
	identity.NoteSuccess(user)
	if err := store.FromContext(c).UpdateUser(user); err != nil {
		c.String(http.StatusInternalServerError, "Error updating user. %s", err)
		return
	}
	writeIdentityAudit(store.FromContext(c), user.ID, "password")
	noContent(c)
}

// GetPersonalTokens lists the signed-in user's tokens. Values are not included.
func GetPersonalTokens(c *gin.Context) {
	user := session.User(c)
	tokens, err := store.FromContext(c).PersonalTokenList(user.ID)
	if err != nil {
		c.String(http.StatusInternalServerError, "Error reading tokens. %s", err)
		return
	}
	c.JSON(http.StatusOK, tokens)
}

// PostPersonalToken creates a token and returns its value once.
func PostPersonalToken(c *gin.Context) {
	var body personalTokenBody
	if err := c.BindJSON(&body); err != nil {
		c.String(http.StatusBadRequest, "invalid request")
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" || len(name) > 100 {
		c.String(http.StatusBadRequest, "token name is required")
		return
	}
	plain := "cf_" + base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(random.GetRandomBytes(24))
	user := session.User(c)
	row := &model.PersonalToken{
		UserID:    user.ID,
		Name:      name,
		TokenHash: tokenHash(plain),
		Expires:   body.Expires,
		Created:   time.Now().Unix(),
	}
	if err := store.FromContext(c).PersonalTokenCreate(row); err != nil {
		c.String(http.StatusInternalServerError, "Error creating token. %s", err)
		return
	}
	writeIdentityAudit(store.FromContext(c), user.ID, "token")
	c.JSON(http.StatusOK, personalTokenCreated{ID: row.ID, Name: row.Name, Expires: row.Expires, Token: plain})
}

// DeletePersonalToken revokes one token of the signed-in user.
func DeletePersonalToken(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("token_id"), 10, 64)
	if err != nil {
		c.String(http.StatusBadRequest, "invalid token")
		return
	}
	user := session.User(c)
	tokens, err := store.FromContext(c).PersonalTokenList(user.ID)
	if err != nil {
		c.String(http.StatusInternalServerError, "Error reading tokens. %s", err)
		return
	}
	for _, row := range tokens {
		if row.ID != id {
			continue
		}
		row.Revoked = true
		if err := store.FromContext(c).PersonalTokenUpdate(row); err != nil {
			c.String(http.StatusInternalServerError, "Error revoking token. %s", err)
			return
		}
		writeIdentityAudit(store.FromContext(c), user.ID, "token_revoke")
		noContent(c)
		return
	}
	c.String(http.StatusNotFound, "token was not found")
}

func newLocalAdmin(s store.Store, login, email, password string) (*model.User, error) {
	login = strings.TrimSpace(login)
	email = strings.TrimSpace(email)
	if !strings.Contains(email, "@") || strings.Contains(email, " ") {
		return nil, errIdentityStatus{http.StatusBadRequest, "email is invalid"}
	}
	hash, err := identity.HashPassword(password)
	if err != nil {
		return nil, err
	}
	user := &model.User{
		ForgeID:       model.LocalForgeID,
		ForgeRemoteID: model.ForgeRemoteID("local:" + login),
		Login:         login,
		Email:         email,
		Admin:         true,
		AuthMethod:    model.AuthMethodLocal,
		PasswordHash:  hash,
		Hash:          base32.StdEncoding.EncodeToString(random.GetRandomBytes(32)),
	}
	if err := user.Validate(); err != nil {
		return nil, errIdentityStatus{http.StatusBadRequest, "login is invalid"}
	}
	if err := s.CreateUser(user); err != nil {
		return nil, err
	}
	return user, nil
}

func issueSession(c *gin.Context, user *model.User) error {
	exp := time.Now().Add(server.Config.Server.SessionExpires).Unix()
	if server.Config.Server.SessionExpires == 0 {
		exp = time.Now().Add(72 * time.Hour).Unix()
	}
	sess := token.New(token.SessToken)
	sess.Set("user-id", strconv.FormatInt(user.ID, 10))
	signed, err := sess.SignExpires(user.Hash, exp)
	if err != nil {
		return err
	}
	httputil.SetCookie(c.Writer, c.Request, "user_sess", signed)
	return nil
}

func writeIdentityErr(c *gin.Context, err error) {
	var status errIdentityStatus
	if errors.As(err, &status) {
		c.String(status.code, status.message)
		return
	}
	if errors.Is(err, identity.ErrPasswordRejected) {
		c.String(http.StatusBadRequest, "password must be 12 to 200 characters")
		return
	}
	log.Error().Err(err).Msg("local identity request failed")
	c.String(http.StatusInternalServerError, "Error completing the request")
}

func writeIdentityAudit(s store.Store, userID int64, action string) {
	if err := s.AuditCreate(&model.AuditEvent{
		Created:     time.Now().Unix(),
		ActorUserID: userID,
		Action:      action,
		ObjectType:  "user",
		ObjectID:    userID,
		Result:      "success",
	}); err != nil {
		log.Error().Err(err).Str("action", action).Msg("cannot write identity audit")
	}
}

func noContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
	c.Writer.WriteHeaderNow()
}

func tokenHash(plain string) string {
	return model.HashAgentToken(plain)
}

type errIdentityStatus struct {
	code    int
	message string
}

func (e errIdentityStatus) Error() string { return e.message }
