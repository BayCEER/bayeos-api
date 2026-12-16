package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/BayCEER/bayeos/bayeos-api/model"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
)

func groupMemberIDs(members []model.GroupMember) []int32 {
	ids := make([]int32, 0, len(members))
	for _, member := range members {
		ids = append(ids, member.UserID)
	}
	return ids
}

func groupMemberRole(members []model.GroupMember, userID int32) model.GroupMemberRole {
	for _, member := range members {
		if member.UserID == userID {
			return member.Role
		}
	}
	return ""
}

func containsGroupID(groups []model.UserGroup, id int32) bool {
	for _, group := range groups {
		if group.ID == id {
			return true
		}
	}
	return false
}

func TestUserGroupCRUD(t *testing.T) {
	rootToken, err := SignIn("root", "bayeos")
	require.NoError(t, err)
	root, err := CurrentUser(rootToken)
	require.NoError(t, err)

	req, err := NewJWTRequest("POST", "/bayeos-api/usergroups", model.UserGroupCreate{DisplayName: "TestGroup"}, rootToken)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	var created model.UserGroup
	err = json.Unmarshal(w.Body.Bytes(), &created)
	require.NoError(t, err)
	require.NotEqual(t, int32(0), created.ID)
	require.Equal(t, "TestGroup", created.DisplayName)

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/usergroups/%d", created.ID), nil, rootToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var got model.UserGroup
	err = json.Unmarshal(w.Body.Bytes(), &got)
	require.NoError(t, err)
	require.Equal(t, created.ID, got.ID)
	require.Equal(t, "TestGroup", got.DisplayName)
	require.Len(t, got.Members, 1)
	require.Equal(t, model.GROUP_MEMBER_ROLE_ADMIN, groupMemberRole(got.Members, root.ID))

	req, err = NewJWTReaderRequest("PATCH", fmt.Sprintf("/bayeos-api/usergroups/%d", created.ID),
		bytes.NewBuffer([]byte(`{"display_name":"RenamedGroup"}`)), rootToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/usergroups/%d", created.ID), nil, rootToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	err = json.Unmarshal(w.Body.Bytes(), &got)
	require.NoError(t, err)
	require.Equal(t, "RenamedGroup", got.DisplayName)

	req, err = NewJWTRequest("GET", "/bayeos-api/usergroups", nil, rootToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var page model.Page[model.UserGroup]
	err = json.Unmarshal(w.Body.Bytes(), &page)
	require.NoError(t, err)
	require.Equal(t, len(page.Hits), page.Total)
	require.Contains(t, page.Hits, got)

	u1Token, err := SignUp("ned", "secretpassword")
	require.NoError(t, err)
	u1, err := CurrentUser(u1Token)
	require.NoError(t, err)
	u2Token, err := SignUp("flanders", "secretpassword")
	require.NoError(t, err)
	u2, err := CurrentUser(u2Token)
	require.NoError(t, err)

	req, err = NewJWTRequest("POST", fmt.Sprintf("/bayeos-api/usergroups/%d/members", created.ID),
		model.UserGroupMembersRequest{Members: []model.GroupMemberTarget{
			{UserID: u1.ID, Role: model.GROUP_MEMBER_ROLE_MEMBER},
			{UserID: u2.ID, Role: model.GROUP_MEMBER_ROLE_ADMIN},
		}}, rootToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/usergroups/%d/members", created.ID), nil, rootToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var members []model.GroupMember
	err = json.Unmarshal(w.Body.Bytes(), &members)
	require.NoError(t, err)
	require.ElementsMatch(t, []int32{root.ID, u1.ID, u2.ID}, groupMemberIDs(members))
	require.Equal(t, model.GROUP_MEMBER_ROLE_ADMIN, groupMemberRole(members, root.ID))
	require.Equal(t, model.GROUP_MEMBER_ROLE_MEMBER, groupMemberRole(members, u1.ID))
	require.Equal(t, model.GROUP_MEMBER_ROLE_ADMIN, groupMemberRole(members, u2.ID))

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/usergroups/%d", created.ID), nil, rootToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	err = json.Unmarshal(w.Body.Bytes(), &got)
	require.NoError(t, err)
	require.Len(t, got.Members, 3)

	req, err = NewJWTRequest("DELETE", fmt.Sprintf("/bayeos-api/usergroups/%d/members/%d", created.ID, u1.ID), nil, rootToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/usergroups/%d/members", created.ID), nil, rootToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var membersAfter []model.GroupMember
	err = json.Unmarshal(w.Body.Bytes(), &membersAfter)
	require.NoError(t, err)
	require.NotContains(t, groupMemberIDs(membersAfter), u1.ID)
	require.Contains(t, groupMemberIDs(membersAfter), u2.ID)

	req, err = NewJWTRequest("DELETE", fmt.Sprintf("/bayeos-api/usergroups/%d", created.ID), nil, rootToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/usergroups/%d", created.ID), nil, rootToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestUserGroupsListForNonSuper(t *testing.T) {
	rootToken, err := SignIn("root", "bayeos")
	require.NoError(t, err)

	req, err := NewJWTRequest("POST", "/bayeos-api/usergroups", model.UserGroupCreate{DisplayName: "VisibleToAllGroup"}, rootToken)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)
	var group model.UserGroup
	err = json.Unmarshal(w.Body.Bytes(), &group)
	require.NoError(t, err)

	userToken, err := SignUp("nonadmin", "secretpassword")
	require.NoError(t, err)

	req, err = NewJWTRequest("GET", "/bayeos-api/usergroups", nil, userToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var page model.Page[model.UserGroup]
	err = json.Unmarshal(w.Body.Bytes(), &page)
	require.NoError(t, err)
	require.True(t, containsGroupID(page.Hits, group.ID))
}

func TestUserGroupCreateByNonSuperAndAdminManageGroup(t *testing.T) {
	creatorToken, err := SignUp("creator", "secretpassword")
	require.NoError(t, err)
	creator, err := CurrentUser(creatorToken)
	require.NoError(t, err)
	memberToken, err := SignUp("groupmember", "secretpassword")
	require.NoError(t, err)
	member, err := CurrentUser(memberToken)
	require.NoError(t, err)
	outsiderToken, err := SignUp("groupoutsider", "secretpassword")
	require.NoError(t, err)

	req, err := NewJWTRequest("POST", "/bayeos-api/usergroups", model.UserGroupCreate{DisplayName: "CreatorGroup"}, creatorToken)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)
	var group model.UserGroup
	err = json.Unmarshal(w.Body.Bytes(), &group)
	require.NoError(t, err)

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/usergroups/%d/members", group.ID), nil, creatorToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var members []model.GroupMember
	err = json.Unmarshal(w.Body.Bytes(), &members)
	require.NoError(t, err)
	require.ElementsMatch(t, []int32{creator.ID}, groupMemberIDs(members))
	require.Equal(t, model.GROUP_MEMBER_ROLE_ADMIN, groupMemberRole(members, creator.ID))

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/usergroups/%d", group.ID), nil, outsiderToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/usergroups/%d/members", group.ID), nil, outsiderToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, err = NewJWTRequest("GET", "/bayeos-api/usergroups", nil, creatorToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var page model.Page[model.UserGroup]
	err = json.Unmarshal(w.Body.Bytes(), &page)
	require.NoError(t, err)
	require.True(t, containsGroupID(page.Hits, group.ID))

	req, err = NewJWTRequest("POST", fmt.Sprintf("/bayeos-api/usergroups/%d/members", group.ID),
		model.UserGroupMembersRequest{Members: []model.GroupMemberTarget{
			{UserID: member.ID, Role: model.GROUP_MEMBER_ROLE_MEMBER},
		}}, creatorToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	req, err = NewJWTReaderRequest("PATCH", fmt.Sprintf("/bayeos-api/usergroups/%d", group.ID),
		bytes.NewBuffer([]byte(`{"display_name":"RenamedByMember"}`)), memberToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusForbidden, w.Code)

	req, err = NewJWTRequest("DELETE", fmt.Sprintf("/bayeos-api/usergroups/%d", group.ID), nil, memberToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusForbidden, w.Code)

	req, err = NewJWTReaderRequest("PATCH", fmt.Sprintf("/bayeos-api/usergroups/%d", group.ID),
		bytes.NewBuffer([]byte(`{"display_name":"RenamedByCreator"}`)), creatorToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/usergroups/%d", group.ID), nil, creatorToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var got model.UserGroup
	err = json.Unmarshal(w.Body.Bytes(), &got)
	require.NoError(t, err)
	require.Equal(t, "RenamedByCreator", got.DisplayName)

	for _, token := range []string{outsiderToken, memberToken} {
		req, err = NewJWTRequest("DELETE", fmt.Sprintf("/bayeos-api/usergroups/%d", group.ID), nil, token)
		require.NoError(t, err)
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)
		require.Equal(t, http.StatusForbidden, w.Code)
	}

	req, err = NewJWTRequest("DELETE", fmt.Sprintf("/bayeos-api/usergroups/%d", group.ID), nil, creatorToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/usergroups/%d", group.ID), nil, creatorToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestSystemGroupCannotBeModified(t *testing.T) {
	rootToken, err := SignIn("root", "bayeos")
	require.NoError(t, err)

	g := model.UserGroup{DisplayName: "ProtectedSystemGroup", SysGroup: true}
	require.NoError(t, sqlRepo.CreateUserGroup(context.Background(), &g))
	require.NotZero(t, g.ID)

	req, err := NewJWTReaderRequest("PATCH", fmt.Sprintf("/bayeos-api/usergroups/%d", g.ID),
		bytes.NewBuffer([]byte(`{"display_name":"Changed"}`)), rootToken)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusForbidden, w.Code)

	req, err = NewJWTRequest("DELETE", fmt.Sprintf("/bayeos-api/usergroups/%d", g.ID), nil, rootToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusForbidden, w.Code)
}

func TestUserGroupAdminRoles(t *testing.T) {
	rootToken, err := SignIn("root", "bayeos")
	require.NoError(t, err)

	adminToken, err := SignUp("gadmin", "secretpassword")
	require.NoError(t, err)
	admin, err := CurrentUser(adminToken)
	require.NoError(t, err)
	memberToken, err := SignUp("gmember", "secretpassword")
	require.NoError(t, err)
	member, err := CurrentUser(memberToken)
	require.NoError(t, err)
	extraToken, err := SignUp("gextra", "secretpassword")
	require.NoError(t, err)
	extra, err := CurrentUser(extraToken)
	require.NoError(t, err)
	outsiderToken, err := SignUp("goutsider", "secretpassword")
	require.NoError(t, err)

	req, err := NewJWTRequest("POST", "/bayeos-api/usergroups", model.UserGroupCreate{DisplayName: "RoleManagedGroup"}, rootToken)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)
	var group model.UserGroup
	err = json.Unmarshal(w.Body.Bytes(), &group)
	require.NoError(t, err)

	req, err = NewJWTRequest("POST", fmt.Sprintf("/bayeos-api/usergroups/%d/members", group.ID),
		model.UserGroupMembersRequest{Members: []model.GroupMemberTarget{
			{UserID: admin.ID, Role: model.GROUP_MEMBER_ROLE_ADMIN},
			{UserID: member.ID, Role: model.GROUP_MEMBER_ROLE_MEMBER},
			{UserID: extra.ID, Role: model.GROUP_MEMBER_ROLE_ADMIN},
		}}, rootToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/usergroups/%d/members", group.ID), nil, adminToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/usergroups/%d/members", group.ID), nil, memberToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/usergroups/%d", group.ID), nil, outsiderToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, err = NewJWTRequest("GET", "/bayeos-api/usergroups", nil, adminToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var adminPage model.Page[model.UserGroup]
	err = json.Unmarshal(w.Body.Bytes(), &adminPage)
	require.NoError(t, err)
	require.True(t, containsGroupID(adminPage.Hits, group.ID))

	req, err = NewJWTRequest("GET", "/bayeos-api/usergroups", nil, outsiderToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var outsiderPage model.Page[model.UserGroup]
	err = json.Unmarshal(w.Body.Bytes(), &outsiderPage)
	require.NoError(t, err)
	require.True(t, containsGroupID(outsiderPage.Hits, group.ID))

	req, err = NewJWTRequest("POST", fmt.Sprintf("/bayeos-api/usergroups/%d/members", group.ID),
		model.UserGroupMembersRequest{Members: []model.GroupMemberTarget{{UserID: member.ID, Role: model.GROUP_MEMBER_ROLE_MEMBER}}}, memberToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusForbidden, w.Code)

	req, err = NewJWTReaderRequest("PATCH", fmt.Sprintf("/bayeos-api/usergroups/%d/members/%d", group.ID, extra.ID),
		bytes.NewBuffer([]byte(`{"role":"member"}`)), adminToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, err = NewJWTRequest("DELETE", fmt.Sprintf("/bayeos-api/usergroups/%d/members/%d", group.ID, extra.ID), nil, adminToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, err = NewJWTReaderRequest("PATCH", fmt.Sprintf("/bayeos-api/usergroups/%d/members/%d", group.ID, member.ID),
		bytes.NewBuffer([]byte(`{"role":"admin"}`)), adminToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, err = NewJWTRequest("DELETE", fmt.Sprintf("/bayeos-api/usergroups/%d/members/%d", group.ID, member.ID), nil, adminToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, err = NewJWTReaderRequest("PATCH", fmt.Sprintf("/bayeos-api/usergroups/%d/members/%d", group.ID, admin.ID),
		bytes.NewBuffer([]byte(`{"role":"member"}`)), adminToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusForbidden, w.Code)

	req, err = NewJWTRequest("DELETE", fmt.Sprintf("/bayeos-api/usergroups/%d/members/%d", group.ID, admin.ID), nil, adminToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusForbidden, w.Code)

	req, err = NewJWTRequest("DELETE", fmt.Sprintf("/bayeos-api/usergroups/%d/members/%d", group.ID, admin.ID), nil, rootToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
}

func TestUserGroupPrivilegeGrant(t *testing.T) {
	rootToken, err := SignIn("root", "bayeos")
	require.NoError(t, err)

	memberToken, err := SignUp("otto", "secretpassword")
	require.NoError(t, err)
	member, err := CurrentUser(memberToken)
	require.NoError(t, err)

	ownerToken, err := SignUp("skinner", "secretpassword")
	require.NoError(t, err)
	owner, err := CurrentUser(ownerToken)
	require.NoError(t, err)

	req, err := NewJWTRequest("POST", "/bayeos-api/usergroups", model.UserGroupCreate{DisplayName: "Viewers"}, rootToken)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)
	var group model.UserGroup
	err = json.Unmarshal(w.Body.Bytes(), &group)
	require.NoError(t, err)

	req, err = NewJWTRequest("POST", fmt.Sprintf("/bayeos-api/usergroups/%d/members", group.ID),
		model.UserGroupMembersRequest{Members: []model.GroupMemberTarget{{UserID: member.ID, Role: model.GROUP_MEMBER_ROLE_MEMBER}}}, rootToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/nodes/%d", owner.HomeNodeID), nil, memberToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusForbidden, w.Code)

	req, err = NewJWTRequest("POST", fmt.Sprintf("/bayeos-api/nodes/%d/privileges", owner.HomeNodeID),
		model.NodePrivilege{GranteeGroupID: null.IntFrom(int64(group.ID)), Permission: model.READ_PERMISSION}, rootToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/usergroups/%d/privileges", group.ID), nil, rootToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var privs []model.NodePrivilege
	err = json.Unmarshal(w.Body.Bytes(), &privs)
	require.NoError(t, err)
	require.Len(t, privs, 1)
	require.Equal(t, owner.HomeNodeID, privs[0].NodeID)
	require.Equal(t, group.ID, int32(privs[0].GranteeGroupID.ValueOrZero()))
	require.Equal(t, model.READ_PERMISSION, privs[0].Permission)

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/nodes/%d", owner.HomeNodeID), nil, memberToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, err = NewJWTReaderRequest("PATCH", fmt.Sprintf("/bayeos-api/nodes/%d", owner.HomeNodeID),
		bytes.NewBuffer([]byte(`{"display_name":"hacked"}`)), memberToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusForbidden, w.Code)
}
