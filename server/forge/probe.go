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

package forge

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
)

// Probe asks the Gitea or Forgejo version endpoint on the connection URL.
// It uses the connection's TLS setting and does not send the OAuth secret.
func Probe(ctx context.Context, f *model.Forge) error {
	if f == nil || (f.Type != model.ForgeTypeGitea && f.Type != model.ForgeTypeForgejo) {
		return fmt.Errorf("test connection is available for gitea and forgejo")
	}
	endpoint, err := versionEndpoint(f.URL)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 10 * time.Second}
	if f.SkipVerify {
		// The administrator turned verification off for this connection.
		// The default remains verification on.
		client.Transport = &http.Transport{ //nolint:gosec // explicit per-connection setting
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // explicit per-connection setting
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("version endpoint returned %d", resp.StatusCode)
	}
	return nil
}

func versionEndpoint(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return "", fmt.Errorf("forge url must be an http or https address")
	}
	if parsed.User != nil {
		return "", fmt.Errorf("forge url must not contain credentials")
	}
	parsed.RawQuery = ""
	parsed.Fragment = ""
	parsed.Path = strings.TrimRight(parsed.Path, "/") + "/api/v1/version"
	return parsed.String(), nil
}
