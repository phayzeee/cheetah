package httpapi

import (
	"net/http"

	"github.com/phayzeee/cheetah/internal/account"
)

type createAccountRequest struct {
	Owner    string `json:"owner"`
	Currency string `json:"currency"`
}

type accountResponse struct {
	ID       string `json:"id"`
	Owner    string `json:"owner"`
	Currency string `json:"currency"`
}

func (a *api) createAccount(w http.ResponseWriter, r *http.Request) {
	var req createAccountRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, a.logger, err)
		return
	}

	acc, err := account.New(req.Owner, req.Currency)
	if err != nil {
		writeError(w, r, a.logger, err)
		return
	}

	if err := a.accounts.Create(r.Context(), acc); err != nil {
		writeError(w, r, a.logger, err)
		return
	}

	w.Header().Set("Location", "/v1/accounts/"+acc.ID)
	writeJSON(w, r, a.logger, http.StatusCreated, accountResponse(acc))
}

func (a *api) getAccount(w http.ResponseWriter, r *http.Request) {
	acc, err := a.accounts.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, r, a.logger, err)
		return
	}
	writeJSON(w, r, a.logger, http.StatusOK, accountResponse(acc))
}
