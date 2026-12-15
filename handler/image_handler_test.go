package handler

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/BayCEER/bayeos/bayeos-api/model"
	"github.com/stretchr/testify/require"
)

func TestGetAllImages(t *testing.T) {
	_, err := SignUp("image-owner", "secretpassword")
	require.NoError(t, err)
	readerToken, err := SignUp("image-reader", "secretpassword")
	require.NoError(t, err)

	owner, err := sqlRepo.FindUserBySignInName(ctx, "image-owner")
	require.NoError(t, err)

	userImage := []byte{0xff, 0xd8, 0xff, 0x00, 0x01, 0x02}
	require.NoError(t, sqlRepo.CreateUserImage(ctx, owner.ID, userImage, "image/jpeg"))

	group := model.UserGroup{DisplayName: "Image Group"}
	require.NoError(t, sqlRepo.CreateUserGroup(ctx, &group))

	groupImage := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	conn, err := sqlRepo.Conn(ctx)
	require.NoError(t, err)
	defer conn.Close()
	_, err = conn.ExecContext(ctx,
		`INSERT INTO user_group_images (group_id, image_data, mime_type) VALUES ($1,$2,$3)`,
		group.ID, groupImage, "image/png")
	require.NoError(t, err)

	// Every authenticated user can read the combined image response.
	req, err := NewJWTRequest("GET", "/bayeos-api/images", nil, readerToken)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "private, max-age=86400", w.Header().Get("Cache-Control"))

	var images model.AllImages
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &images))

	require.Contains(t, images.Users, owner.ID)
	userEntry := images.Users[owner.ID]
	require.Equal(t, "image/jpeg", userEntry.MimeType)
	decodedUserImage, err := base64.StdEncoding.DecodeString(userEntry.Data)
	require.NoError(t, err)
	require.Equal(t, userImage, decodedUserImage)

	require.Contains(t, images.Groups, group.ID)
	groupEntry := images.Groups[group.ID]
	require.Equal(t, "image/png", groupEntry.MimeType)
	decodedGroupImage, err := base64.StdEncoding.DecodeString(groupEntry.Data)
	require.NoError(t, err)
	require.Equal(t, groupImage, decodedGroupImage)

	// Individual image reads are authenticated-only, not owner/member-restricted.
	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/users/%d/image", owner.ID), nil, readerToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, userImage, w.Body.Bytes())

	req, err = NewJWTRequest("GET", fmt.Sprintf("/bayeos-api/usergroups/%d/image", group.ID), nil, readerToken)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, groupImage, w.Body.Bytes())

	// Unauthenticated requests are rejected.
	req, err = NewRequest("GET", "/bayeos-api/images", nil)
	require.NoError(t, err)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusUnauthorized, w.Code)
}
