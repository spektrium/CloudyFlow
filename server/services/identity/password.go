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

// Package identity checks local passwords and decides which account a
// password login may use. It does not link a forge account by email.
package identity

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
)

const (
	minPasswordLen = 12
	maxPasswordLen = 200
	// FailureLimit locks the account after this many wrong passwords.
	FailureLimit = 5
	// LockDuration is how long a locked account stays closed.
	LockDuration = 15 * time.Minute
)

var (
	// ErrPasswordRejected means the password is too short or too long.
	ErrPasswordRejected = errors.New("password must be 12 to 200 characters")
	// ErrAmbiguousLogin means more than one account matches the name.
	ErrAmbiguousLogin = errors.New("login matches more than one account")
)

func init() {
	hash, err := bcrypt.GenerateFromPassword([]byte("not-a-user-password"), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	dummyHash = hash
}

var dummyHash []byte

// HashPassword returns a verifier. The password is not returned.
func HashPassword(password string) (string, error) {
	if len(password) < minPasswordLen || len(password) > maxPasswordLen {
		return "", ErrPasswordRejected
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword reports whether the password matches the stored verifier.
func CheckPassword(hash, password string) bool {
	if hash == "" {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// SameSecret compares two operator secrets without stopping at the first difference.
func SameSecret(got, want string) bool {
	if got == "" || want == "" {
		return false
	}
	sumGot := sha256.Sum256([]byte(got))
	sumWant := sha256.Sum256([]byte(want))
	return subtle.ConstantTimeCompare(sumGot[:], sumWant[:]) == 1
}

// NoteFailure records a wrong password and locks the account at the limit.
func NoteFailure(user *model.User, now time.Time) {
	if user == nil {
		return
	}
	user.FailedLogins++
	if user.FailedLogins >= FailureLimit {
		user.FailedLogins = 0
		user.LockedUntil = now.Add(LockDuration).Unix()
	}
}

// NoteSuccess clears the failure counter after a correct password.
func NoteSuccess(user *model.User) {
	if user == nil {
		return
	}
	user.FailedLogins = 0
	user.LockedUntil = 0
}

// Locked reports whether a login attempt must wait.
func Locked(user *model.User, now time.Time) bool {
	return user != nil && user.LockedUntil > now.Unix()
}

// FindPasswordUser selects the single account that may accept this password.
// Email matches only a local account. A forge account with the same email is left alone.
func FindPasswordUser(users []*model.User, name string) (*model.User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}
	var byLogin []*model.User
	for _, user := range users {
		if user == nil || user.PasswordHash == "" || user.Login != name {
			continue
		}
		byLogin = append(byLogin, user)
	}
	if len(byLogin) > 1 {
		return nil, ErrAmbiguousLogin
	}
	if len(byLogin) == 1 {
		return byLogin[0], nil
	}
	email := strings.ToLower(name)
	var byEmail []*model.User
	for _, user := range users {
		if user == nil || user.PasswordHash == "" || user.AuthMethod != model.AuthMethodLocal {
			continue
		}
		if strings.ToLower(strings.TrimSpace(user.Email)) == email {
			byEmail = append(byEmail, user)
		}
	}
	if len(byEmail) > 1 {
		return nil, ErrAmbiguousLogin
	}
	if len(byEmail) == 1 {
		return byEmail[0], nil
	}
	return nil, nil
}
