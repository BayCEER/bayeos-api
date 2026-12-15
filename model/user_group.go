package model

import "gopkg.in/guregu/null.v4"

type GroupMemberRole string

const (
	GROUP_MEMBER_ROLE_MEMBER GroupMemberRole = "member"
	GROUP_MEMBER_ROLE_ADMIN  GroupMemberRole = "admin"
)

func ValidGroupMemberRole(role GroupMemberRole) bool {
	return role == GROUP_MEMBER_ROLE_MEMBER || role == GROUP_MEMBER_ROLE_ADMIN
}

// GroupMember is a user together with the role they have in a group. It is
// assembled by the service layer; there is no dedicated database column on
// user_group.
type GroupMember struct {
	UserID int32           `json:"user_id"`
	Role   GroupMemberRole `json:"role"`
	User   User            `json:"user"`
}

// GroupMemberTarget is an input type for adding users to a group.
type GroupMemberTarget struct {
	UserID int32           `json:"user_id" binding:"required"`
	Role   GroupMemberRole `json:"role" binding:"required"`
}

type GroupMemberRoleRequest struct {
	Role GroupMemberRole `json:"role" binding:"required"`
}

// UserGroupMembership is an input type for replacing a user's memberships via
// PATCH /users/:id.
type UserGroupMembership struct {
	GroupID int32           `json:"group_id" binding:"required"`
	Role    GroupMemberRole `json:"role" binding:"required"`
}

type UserGroup struct {
	ID          int32     `db:"id" json:"id"`
	DisplayName string    `db:"display_name" json:"display_name"`
	SysGroup    bool      `db:"sys_group" json:"sys_group"`
	CreatedAt   null.Time `db:"created_at" json:"created_at"`
	// Members is populated by the service layer; members live in
	// user_group_member.
	Members []GroupMember `db:"-" json:"members,omitempty"`
}

type UserGroupAttributes struct {
	DisplayName string `db:"display_name" json:"display_name"`
}

type UserGroupCreate struct {
	DisplayName string `json:"display_name" binding:"required"`
}

type UserGroupMembersRequest struct {
	Members []GroupMemberTarget `json:"members" binding:"required"`
}
