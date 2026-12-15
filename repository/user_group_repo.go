package repository

import (
	"context"
	"fmt"

	"github.com/BayCEER/bayeos/bayeos-api/model"
	"gopkg.in/guregu/null.v4"
)

func (r *SqlRepo) FindUserGroupByID(ctx context.Context, ID int32) (model.UserGroup, error) {
	var g model.UserGroup
	stmt := `SELECT id, display_name, sys_group, created_at FROM user_group WHERE id=$1`
	c, span := withQuerySpan(ctx, stmt)
	err := r.trans.GetContext(c, &g, stmt, ID)
	endQuerySpan(span, err)
	if err != nil {
		return g, err
	}
	return g, nil
}

func (r *SqlRepo) FindUserGroupsByIDs(ctx context.Context, ids []int32, memberUserID *int32) ([]model.UserGroup, error) {
	g := []model.UserGroup{}
	stmt := `SELECT id, display_name, sys_group, created_at FROM user_group ug
	WHERE ($2::int[] IS NULL OR id = ANY($2::int[]))
	AND ($3::int IS NULL OR EXISTS (
		SELECT 1 FROM user_group_member m WHERE m.group_id = ug.id AND m.user_id = $3
	))
	ORDER BY display_name`
	c, span := withQuerySpan(ctx, stmt)
	err := r.trans.SelectContext(c, &g, stmt, ids, memberUserID)
	endQuerySpan(span, err)
	if err != nil {
		return nil, err
	}
	return g, nil
}

func (r *SqlRepo) FindAllUserGroups(ctx context.Context, memberUserID *int32) ([]model.UserGroup, error) {
	g := []model.UserGroup{}
	stmt := `SELECT id, display_name, sys_group, created_at FROM user_group ug
	WHERE $1::int IS NULL OR EXISTS (
		SELECT 1 FROM user_group_member m WHERE m.group_id = ug.id AND m.user_id = $1
	)
	ORDER BY display_name`
	c, span := withQuerySpan(ctx, stmt)
	err := r.trans.SelectContext(c, &g, stmt, memberUserID)
	endQuerySpan(span, err)
	if err != nil {
		return nil, err
	}
	return g, nil
}

func (r *SqlRepo) FindUserGroupsPage(ctx context.Context, pattern string, skip, limit int, memberUserID *int32) ([]model.UserGroup, error) {
	g := []model.UserGroup{}
	stmt := `SELECT id, display_name, sys_group, created_at FROM user_group ug
	WHERE ($1 = '' OR display_name ILIKE '%' || $1 || '%')
	AND ($4::int IS NULL OR EXISTS (
		SELECT 1 FROM user_group_member m WHERE m.group_id = ug.id AND m.user_id = $4
	))
	ORDER BY display_name LIMIT NULLIF($2,0) OFFSET $3`
	c, span := withQuerySpan(ctx, stmt)
	err := r.trans.SelectContext(c, &g, stmt, pattern, limit, skip, memberUserID)
	endQuerySpan(span, err)
	if err != nil {
		return nil, err
	}
	return g, nil
}

func (r *SqlRepo) CountUserGroups(ctx context.Context, pattern string, memberUserID *int32) (int, error) {
	var n int
	stmt := `SELECT count(*) FROM user_group ug
	WHERE ($1 = '' OR display_name ILIKE '%' || $1 || '%')
	AND ($2::int IS NULL OR EXISTS (
		SELECT 1 FROM user_group_member m WHERE m.group_id = ug.id AND m.user_id = $2
	))`
	c, span := withQuerySpan(ctx, stmt)
	err := r.trans.GetContext(c, &n, stmt, pattern, memberUserID)
	endQuerySpan(span, err)
	if err != nil {
		return 0, err
	}
	return n, nil
}

func (r *SqlRepo) CreateUserGroup(ctx context.Context, g *model.UserGroup) error {
	stmt := `INSERT INTO user_group (display_name, sys_group) VALUES ($1,$2) RETURNING id, display_name, sys_group, created_at`
	c, span := withQuerySpan(ctx, stmt)
	err := r.trans.GetContext(c, g, stmt, g.DisplayName, g.SysGroup)
	endQuerySpan(span, err)
	return err
}

func (r *SqlRepo) UpdateUserGroupFieldByID(ctx context.Context, ID int32, k string, v interface{}) error {
	stmt := fmt.Sprintf("UPDATE user_group set %v=$1 where ID=$2", k)
	c, span := withQuerySpan(ctx, stmt)
	if e := r.CheckFieldName(model.UserGroup{}, k); e != nil {
		endQuerySpan(span, e)
		return e
	}
	_, err := r.trans.ExecContext(c, stmt, v, ID)
	endQuerySpan(span, err)
	return err
}

func (r *SqlRepo) DeleteUserGroupByID(ctx context.Context, ID int32) error {
	stmt := `DELETE FROM user_group where id = $1`
	c, span := withQuerySpan(ctx, stmt)
	err := execDeleteContext(c, r.trans, stmt, ID)
	endQuerySpan(span, err)
	return err
}

type groupMemberRow struct {
	MemberUserID   int32                 `db:"member_user_id"`
	Role           model.GroupMemberRole `db:"role"`
	ID             int32                 `db:"id"`
	DisplayName    string                `db:"display_name"`
	SysUser        bool                  `db:"sys_user"`
	SignInName     string                `db:"sign_in_name"`
	EmailAddress   string                `db:"email_address"`
	SuperUser      bool                  `db:"super_user"`
	HomeNodeID     int32                 `db:"home_node_id"`
	PasswordHash   string                `db:"password_hash"`
	CreatedAt      null.Time             `db:"created_at"`
	LastSignInTime null.Time             `db:"last_sign_in_time"`
}

func (r *SqlRepo) FindGroupMembers(ctx context.Context, groupID int32) ([]model.GroupMember, error) {
	rows := []groupMemberRow{}
	stmt := `SELECT m.user_id AS member_user_id, m.role,
		u.id, u.display_name, u.sys_user, u.sign_in_name, u.email_address,
		u.super_user, u.home_node_id, u.password_hash, u.created_at, u.last_sign_in_time
	FROM user_group_member m JOIN "users" u ON m.user_id = u.id
	WHERE m.group_id=$1 ORDER BY u.display_name`
	c, span := withQuerySpan(ctx, stmt)
	err := r.trans.SelectContext(c, &rows, stmt, groupID)
	endQuerySpan(span, err)
	if err != nil {
		return nil, err
	}

	members := make([]model.GroupMember, 0, len(rows))
	for _, row := range rows {
		members = append(members, model.GroupMember{
			UserID: row.MemberUserID,
			Role:   row.Role,
			User: model.User{
				ID:             row.ID,
				DisplayName:    row.DisplayName,
				SysUser:        row.SysUser,
				SignInName:     row.SignInName,
				EmailAddress:   row.EmailAddress,
				SuperUser:      row.SuperUser,
				HomeNodeID:     row.HomeNodeID,
				PasswordHash:   row.PasswordHash,
				CreatedAt:      row.CreatedAt,
				LastSignInTime: row.LastSignInTime,
			},
		})
	}
	return members, nil
}

func (r *SqlRepo) FindUserGroupIDsByUserID(ctx context.Context, userID int32) ([]int32, error) {
	ids := []int32{}
	stmt := `SELECT group_id FROM user_group_member WHERE user_id=$1 ORDER BY group_id`
	c, span := withQuerySpan(ctx, stmt)
	err := r.trans.SelectContext(c, &ids, stmt, userID)
	endQuerySpan(span, err)
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *SqlRepo) CreateUserGroupMembers(ctx context.Context, groupID int32, members []model.GroupMemberTarget) error {
	if len(members) == 0 {
		return nil
	}
	userIDs := make([]int32, 0, len(members))
	roles := make([]string, 0, len(members))
	for _, member := range members {
		userIDs = append(userIDs, member.UserID)
		roles = append(roles, string(member.Role))
	}
	stmt := `INSERT INTO user_group_member (group_id, user_id, role)
	SELECT $1, u.user_id, u.role FROM unnest($2::int[], $3::text[]) AS u(user_id, role)
	ON CONFLICT (group_id, user_id) DO NOTHING`
	c, span := withQuerySpan(ctx, stmt)
	_, err := r.trans.ExecContext(c, stmt, groupID, userIDs, roles)
	endQuerySpan(span, err)
	return err
}

func (r *SqlRepo) GetGroupMemberRole(ctx context.Context, groupID int32, userID int32) (model.GroupMemberRole, error) {
	var role model.GroupMemberRole
	stmt := `SELECT role FROM user_group_member WHERE group_id=$1 AND user_id=$2`
	c, span := withQuerySpan(ctx, stmt)
	err := r.trans.GetContext(c, &role, stmt, groupID, userID)
	endQuerySpan(span, err)
	return role, err
}

func (r *SqlRepo) CountGroupAdmins(ctx context.Context, groupID int32) (int, error) {
	var n int
	stmt := `SELECT count(*) FROM user_group_member WHERE group_id=$1 AND role='admin'`
	c, span := withQuerySpan(ctx, stmt)
	err := r.trans.GetContext(c, &n, stmt, groupID)
	endQuerySpan(span, err)
	return n, err
}

func (r *SqlRepo) UpdateUserGroupMemberRole(ctx context.Context, groupID int32, userID int32, role model.GroupMemberRole) error {
	stmt := `UPDATE user_group_member SET role=$3 WHERE group_id=$1 AND user_id=$2`
	c, span := withQuerySpan(ctx, stmt)
	err := execDeleteContext(c, r.trans, stmt, groupID, userID, string(role))
	endQuerySpan(span, err)
	return err
}

func (r *SqlRepo) DeleteUserGroupMember(ctx context.Context, groupID int32, userID int32) error {
	stmt := `DELETE FROM user_group_member WHERE group_id=$1 AND user_id=$2`
	c, span := withQuerySpan(ctx, stmt)
	err := execDeleteContext(c, r.trans, stmt, groupID, userID)
	endQuerySpan(span, err)
	return err
}

func (r *SqlRepo) FindUserGroupImageByID(ctx context.Context, ID int32) ([]byte, string, error) {
	var imageData []byte
	var mimeType string
	stmt := `SELECT image_data, mime_type FROM user_group_images WHERE group_id = $1`
	c, span := withQuerySpan(ctx, stmt)
	err := r.db.QueryRowContext(c, stmt, ID).Scan(&imageData, &mimeType)
	endQuerySpan(span, err)
	if err != nil {
		return nil, "", err
	}
	return imageData, mimeType, nil
}

type UserGroupImageRow struct {
	GroupID   int32  `db:"group_id"`
	ImageData []byte `db:"image_data"`
	MimeType  string `db:"mime_type"`
}

func (r *SqlRepo) FindAllUserGroupImages(ctx context.Context) ([]UserGroupImageRow, error) {
	rows := []UserGroupImageRow{}
	stmt := `SELECT group_id, image_data, mime_type FROM user_group_images ORDER BY group_id`
	c, span := withQuerySpan(ctx, stmt)
	err := r.db.SelectContext(c, &rows, stmt)
	endQuerySpan(span, err)
	if err != nil {
		return nil, err
	}
	return rows, nil
}
