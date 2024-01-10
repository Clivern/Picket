// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package api

import (
	"net/http"
)

// GetMeAction returns the authenticated session user.
func (a *API) GetMeAction(w http.ResponseWriter, r *http.Request) {
	user, _ := a.GetUser(r)

	a.WriteJSON(w, http.StatusOK, a.Me.GetBySession(user))
}
