//go:build e2e

package e2e

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type organization struct {
	ID                 uint   `json:"id"`
	Name               string `json:"name"`
	Description        string `json:"description"`
	UserID             uint   `json:"user_id"`
	OrganizationPlanID uint   `json:"organization_plan_id"`
}

// C11: organization CRUD (research R9: organization path chosen, not the token fallback).
//
// Prerequisites created through the API: the admin creates an organization plan
// (POST /organizationPlan). The org owner is a fresh non-admin user with an org quota of 1.
// The organization endpoints act on the organization id embedded in the JWT, so create
// returns a new org-scoped token that the remaining steps use.
func TestC11_OrganizationCRUD(t *testing.T) {
	suffix := randomHex(t, 4)

	// Plan (admin-only).
	r := call(t, http.MethodPost, "/organizationPlan", map[string]interface{}{
		"name": "e2e plan " + suffix, "cluster": 1, "memory": 1024, "cores": 1000,
		"no_of_user": 5, "price": 0, "active": true,
	}, withToken(adminToken(t)))
	require.Equalf(t, http.StatusCreated, r.Status, "create plan: %s", r.Body)
	var plan struct {
		ID uint `json:"id"`
	}
	r.data(t, &plan)
	require.NotZero(t, plan.ID)

	u := newTestUser(t)
	userTok := login(t, u.Email, u.Password)
	name := "e2e org " + suffix

	// Create -> 201 with data.organization and an org-scoped data.token.
	r = call(t, http.MethodPost, "/organization",
		map[string]interface{}{"name": name, "organization_plan_id": plan.ID}, withToken(userTok))
	require.Equalf(t, http.StatusCreated, r.Status, "create org: %s", r.Body)
	var created struct {
		Organization organization `json:"organization"`
		Token        string       `json:"token"`
	}
	r.data(t, &created)
	require.NotZero(t, created.Organization.ID)
	require.NotEmpty(t, created.Token)
	assert.Equal(t, name, created.Organization.Name)
	assert.Equal(t, uint(u.ID), created.Organization.UserID)
	orgTok := created.Token

	// Read reflects create.
	r = call(t, http.MethodGet, "/organization", nil, withToken(orgTok))
	require.Equalf(t, http.StatusOK, r.Status, "get org: %s", r.Body)
	var got organization
	r.data(t, &got)
	assert.Equal(t, created.Organization.ID, got.ID)
	assert.Equal(t, name, got.Name)
	assert.Equal(t, plan.ID, got.OrganizationPlanID)

	// Update -> 200, then read reflects the change.
	newName := name + " renamed"
	r = call(t, http.MethodPut, "/organization",
		map[string]string{"name": newName, "description": "updated by e2e"}, withToken(orgTok))
	require.Equalf(t, http.StatusOK, r.Status, "update org: %s", r.Body)
	r = call(t, http.MethodGet, "/organization", nil, withToken(orgTok))
	require.Equalf(t, http.StatusOK, r.Status, "get org after update: %s", r.Body)
	got = organization{}
	r.data(t, &got)
	assert.Equal(t, newName, got.Name)
	assert.Equal(t, "updated by e2e", got.Description)

	// Delete -> 200 (v2 envelope, success 1).
	r = call(t, http.MethodDelete, "/organization", nil, withToken(orgTok))
	require.Equalf(t, http.StatusOK, r.Status, "delete org: %s", r.Body)
	assert.Equal(t, 1, r.envelope(t).Success)

	// Read-after-delete -> 404, and the owner's list no longer has it.
	r = call(t, http.MethodGet, "/organization", nil, withToken(orgTok))
	require.Equalf(t, http.StatusNotFound, r.Status, "get org after delete: %s", r.Body)
	requireErrorShape(t, r)

	r = call(t, http.MethodGet, "/organizations", nil, withToken(userTok))
	require.Equalf(t, http.StatusOK, r.Status, "list orgs: %s", r.Body)
	var list []organization
	r.data(t, &list)
	for _, o := range list {
		assert.NotEqual(t, created.Organization.ID, o.ID, fmt.Sprintf("deleted org still listed: %+v", o))
	}
}
