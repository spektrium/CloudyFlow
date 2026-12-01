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
	"errors"
	"net/http"
	"time"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	"go.woodpecker-ci.org/woodpecker/v3/server/store"
	store_types "go.woodpecker-ci.org/woodpecker/v3/server/store/types"
)

var errDeliveryRepeat = errors.New("delivery already accepted")

func forgeHookHeader(h http.Header) bool {
	return h.Get("X-Gitea-Event") != "" || h.Get("X-Forgejo-Event") != "" ||
		h.Get("X-Gitea-Delivery") != "" || h.Get("X-Forgejo-Delivery") != ""
}

// hookConnection loads the forge that owns the repo when the request carries
// a Gitea or Forgejo hook header. Other hooks keep the previous path.
func hookConnection(s store.Store, repo *model.Repo, h http.Header) (*model.Forge, error) {
	if repo == nil || repo.ForgeID == 0 || !forgeHookHeader(h) {
		return nil, nil
	}
	return s.ForgeGet(repo.ForgeID)
}

// foreignDelivery is true when the headers name the other forge.
func foreignDelivery(f *model.Forge, h http.Header) bool {
	if f == nil {
		return false
	}
	switch f.Type {
	case model.ForgeTypeGitea:
		return h.Get("X-Gitea-Event") == "" && h.Get("X-Forgejo-Event") != ""
	case model.ForgeTypeForgejo:
		return h.Get("X-Forgejo-Event") == "" && h.Get("X-Gitea-Event") != ""
	default:
		return false
	}
}

// deliveryKey is the id of this delivery for the connection. It is not a signature.
func rememberDelivery(s store.Store, f *model.Forge, repo *model.Repo, pipeline *model.Pipeline, h http.Header) error {
	key := deliveryKey(f, h)
	if key == "" || f == nil || repo == nil {
		return nil
	}
	_, err := s.DeliveryByKey(f.ID, key)
	if err == nil {
		return errDeliveryRepeat
	}
	if !errors.Is(err, store_types.ErrRecordNotExist) {
		return err
	}
	event := ""
	if pipeline != nil {
		event = string(pipeline.Event)
	}
	err = s.DeliveryCreate(&model.WebhookDelivery{
		ForgeID:  f.ID,
		RepoID:   repo.ID,
		Delivery: key,
		Event:    event,
		Status:   "accepted",
		Created:  time.Now().Unix(),
	})
	if errors.Is(err, store_types.ErrInsertDuplicateDetected) {
		return errDeliveryRepeat
	}
	return err
}

func deliveryKey(f *model.Forge, h http.Header) string {
	if f == nil {
		return ""
	}
	switch f.Type {
	case model.ForgeTypeGitea:
		return h.Get("X-Gitea-Delivery")
	case model.ForgeTypeForgejo:
		return h.Get("X-Forgejo-Delivery")
	default:
		return ""
	}
}
