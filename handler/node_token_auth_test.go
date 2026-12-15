package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/BayCEER/bayeos/bayeos-api/model"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
)

// newNodeTokenRequest is NewRequest with a Node-Token header instead of a JWT.
func newNodeTokenRequest(method, url string, body any, nodeToken string) (*http.Request, error) {
	return newRequest(method, url, body, map[string]string{"Node-Token": nodeToken})
}

func createChildNode(t *testing.T, jwt string, parentID int32, name string) model.Node {
	t.Helper()
	req, err := NewJWTRequest("POST", "/bayeos-api/nodes", model.Node{DisplayName: name, ParentID: parentID}, jwt)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	var n model.Node
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &n))
	return n
}

func createNodeToken(t *testing.T, jwt string, nodeID int32, body any) model.NodeToken {
	t.Helper()
	req, err := NewJWTRequest("POST", fmt.Sprintf("/bayeos-api/nodes/%d/tokens", nodeID), body, jwt)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	var nt model.NodeToken
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &nt))
	return nt
}

// TestNodeTokenAuthenticatesNodeRoutes exercises the whole node-token path
// through the real router: a token acts on its subtree, is bound by its
// read/write permission bits, cannot reach token management, and stops working
// when deactivated.
func TestNodeTokenAuthenticatesNodeRoutes(t *testing.T) {
	jwt, err := SignUp("wiggum", "springfield1")
	require.NoError(t, err)
	user, err := CurrentUser(jwt)
	require.NoError(t, err)

	child := createChildNode(t, jwt, user.HomeNodeID, "Server")

	// A default token carries read+write permission.
	full := createNodeToken(t, jwt, child.ID, nil)
	require.EqualValues(t, model.NODE_TOKEN_PERMISSION, full.Permission)

	badReq, err := NewJWTRequest("POST", fmt.Sprintf("/bayeos-api/nodes/%d/tokens", child.ID), map[string]any{"permission": model.FULL_PERMISSION}, jwt)
	require.NoError(t, err)
	badW := httptest.NewRecorder()
	router.ServeHTTP(badW, badReq)
	require.Equal(t, http.StatusBadRequest, badW.Code)

	badReq, err = NewJWTRequest("PATCH", fmt.Sprintf("/bayeos-api/nodes/%d/tokens/%d", child.ID, full.ID), map[string]any{"permission": model.FULL_PERMISSION}, jwt)
	require.NoError(t, err)
	badW = httptest.NewRecorder()
	router.ServeHTTP(badW, badReq)
	require.Equal(t, http.StatusBadRequest, badW.Code)

	// It can read the node it was minted on.
	req, err := newNodeTokenRequest("GET", fmt.Sprintf("/bayeos-api/nodes/%d", child.ID), nil, full.Token.String())
	require.NoError(t, err)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	// It cannot read the parent, which is outside its subtree.
	req, err = newNodeTokenRequest("GET", fmt.Sprintf("/bayeos-api/nodes/%d", user.HomeNodeID), nil, full.Token.String())
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusForbidden, w.Code)

	// Token management stays JWT-only.
	req, err = newNodeTokenRequest("POST", fmt.Sprintf("/bayeos-api/nodes/%d/tokens", child.ID), nil, full.Token.String())
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusUnauthorized, w.Code)

	// A read-only token may read but not write.
	readOnly := createNodeToken(t, jwt, child.ID, map[string]any{"permission": model.READ_PERMISSION})
	require.EqualValues(t, model.READ_PERMISSION, readOnly.Permission)

	req, err = newNodeTokenRequest("GET", fmt.Sprintf("/bayeos-api/nodes/%d", child.ID), nil, readOnly.Token.String())
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, err = newNodeTokenRequest("PATCH", fmt.Sprintf("/bayeos-api/nodes/%d", child.ID), map[string]any{"display_name": "nope"}, readOnly.Token.String())
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusForbidden, w.Code)

	writeOnly := createNodeToken(t, jwt, child.ID, map[string]any{"permission": model.WRITE_PERMISSION})
	require.EqualValues(t, model.WRITE_PERMISSION, writeOnly.Permission)

	req, err = newNodeTokenRequest("GET", fmt.Sprintf("/bayeos-api/nodes/%d", child.ID), nil, writeOnly.Token.String())
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusForbidden, w.Code)

	req, err = newNodeTokenRequest("PATCH", fmt.Sprintf("/bayeos-api/nodes/%d", child.ID), map[string]any{"display_name": "write-only"}, writeOnly.Token.String())
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	// Deactivating a token makes it unusable.
	req, err = NewJWTRequest("PATCH", fmt.Sprintf("/bayeos-api/nodes/%d/tokens/%d", child.ID, full.ID), map[string]any{"active": false}, jwt)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, err = newNodeTokenRequest("GET", fmt.Sprintf("/bayeos-api/nodes/%d", child.ID), nil, full.Token.String())
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusUnauthorized, w.Code)
}
func TestNodeTokenManagementRequiresFullPermission(t *testing.T) {
	ownerToken, err := SignUp("token-mgr-owner", "springfield1")
	require.NoError(t, err)
	owner, err := CurrentUser(ownerToken)
	require.NoError(t, err)

	child := createChildNode(t, ownerToken, owner.HomeNodeID, "Managed Server")
	token := createNodeToken(t, ownerToken, child.ID, nil)

	granteeToken, err := SignUp("token-mgr-rw", "springfield1")
	require.NoError(t, err)
	grantee, err := CurrentUser(granteeToken)
	require.NoError(t, err)

	priv := model.NodePrivilege{GranteeID: null.IntFrom(int64(grantee.ID)), Permission: model.NODE_TOKEN_PERMISSION}
	req, err := NewJWTRequest("POST", fmt.Sprintf("/bayeos-api/nodes/%d/privileges", child.ID), priv, ownerToken)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/nodes/%d", child.ID), nil, granteeToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	tests := []struct {
		name   string
		method string
		url    string
		body   any
	}{
		{"list", "GET", fmt.Sprintf("/bayeos-api/nodes/%d/tokens", child.ID), nil},
		{"create", "POST", fmt.Sprintf("/bayeos-api/nodes/%d/tokens", child.ID), nil},
		{"get", "GET", fmt.Sprintf("/bayeos-api/nodes/%d/tokens/%d", child.ID, token.ID), nil},
		{"patch", "PATCH", fmt.Sprintf("/bayeos-api/nodes/%d/tokens/%d", child.ID, token.ID), map[string]any{"active": false}},
		{"delete", "DELETE", fmt.Sprintf("/bayeos-api/nodes/%d/tokens/%d", child.ID, token.ID), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := NewJWTRequest(tt.method, tt.url, tt.body, granteeToken)
			require.NoError(t, err)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			require.Equal(t, http.StatusForbidden, w.Code)
		})
	}
}
