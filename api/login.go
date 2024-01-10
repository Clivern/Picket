// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package api

import (
	"net/http"

	"github.com/clivern/picket/locale"
	"github.com/clivern/picket/module"
	"github.com/clivern/picket/pkg/util"

	"github.com/rs/zerolog/log"
)

// LoginAction signs the user in with email and password and starts a session.
func (a *API) LoginAction(w http.ResponseWriter, r *http.Request) {
	var req module.LoginRequest
	err := a.DecodeAndValidate(r, &req)
	if err != nil {
		a.WriteValidationError(w, err)
		return
	}

	log.Info().
		Str("email", req.Email).
		Msg("New login request")

	result, err := a.Auth.LoginWithPassword(r.Context(), req.Email, req.Password)
	if err != nil {
		if a.WriteError(w, err, []ErrorMapping{
			{module.ErrInvalidCredentials, http.StatusUnauthorized, locale.TR(r, "invalid_credentials")},
			{module.ErrAccountNotActive, http.StatusForbidden, locale.TR(r, "account_not_active")},
			{module.ErrMaintenanceModeEnabled, http.StatusServiceUnavailable, locale.TR(r, "maintenance_mode_enabled")},
		}) {
			return
		}

		log.Error().
			Err(err).
			Str("email", req.Email).
			Msg("Login failed")
		a.WriteJSON(w, http.StatusInternalServerError, map[string]any{
			"errorMessage": locale.TR(r, "failed_login"),
		})

		return
	}

	util.SetCookie(w, "_picket_session", result.Session.Token, result.CookieOptions)

	err = a.Invite.AttachPending(result.User)
	if err != nil {
		log.Error().
			Err(err).
			Str("userId", result.User.Id.String()).
			Msg("Failed to attach pending workspace invites")
	}

	a.WriteJSON(w, http.StatusOK, map[string]any{
		"successMessage": locale.TR(r, "login_successful"),
	})
}
