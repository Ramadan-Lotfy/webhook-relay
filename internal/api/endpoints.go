package api

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"

	"github.com/Ramadan-Lotfy/webhook-relay/internal/signing"
	"github.com/Ramadan-Lotfy/webhook-relay/internal/store"
)

type createEndpointRequest struct {
	URL        string   `json:"url"`
	EventTypes []string `json:"event_types"`
}

func validateCreateEndpoint(req *createEndpointRequest) error {
	req.URL = strings.TrimSpace(req.URL)
	u, err := url.Parse(req.URL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return errors.New("url must be a valid http or https URL")
	}

	if len(req.EventTypes) == 0 {
		return errors.New("event_types must contain at least one event type")
	}
	seen := make(map[string]bool, len(req.EventTypes))
	cleaned := make([]string, 0, len(req.EventTypes))
	for _, t := range req.EventTypes {
		t = strings.TrimSpace(t)
		if t == "" {
			return errors.New("event_types must not contain empty values")
		}
		if !seen[t] {
			seen[t] = true
			cleaned = append(cleaned, t)
		}
	}
	req.EventTypes = cleaned
	return nil
}

func (a *API) handleCreateEndpoint(w http.ResponseWriter, r *http.Request) {
	var req createEndpointRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if err := validateCreateEndpoint(&req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	secret, err := signing.GenerateSecret()
	if err != nil {
		a.logger.Error("generate secret", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	ep, err := a.store.CreateEndpoint(r.Context(), req.URL, secret, req.EventTypes)
	if err != nil {
		a.logger.Error("create endpoint", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	// Secret is included here, and only here.
	writeJSON(w, http.StatusCreated, ep)
}

func (a *API) handleListEndpoints(w http.ResponseWriter, r *http.Request) {
	endpoints, err := a.store.ListEndpoints(r.Context())
	if err != nil {
		a.logger.Error("list endpoints", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	for i := range endpoints {
		endpoints[i].Secret = ""
	}
	writeJSON(w, http.StatusOK, endpoints)
}

func (a *API) handleGetEndpoint(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusBadRequest, "id must be a valid UUID")
		return
	}

	ep, err := a.store.GetEndpoint(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "endpoint not found")
		return
	}
	if err != nil {
		a.logger.Error("get endpoint", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	ep.Secret = ""
	writeJSON(w, http.StatusOK, ep)
}