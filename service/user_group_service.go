package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/BayCEER/bayeos/bayeos-api/model"
	"github.com/BayCEER/bayeos/bayeos-api/repository"
)

var ErrGroupMemberSelfChange = errors.New("group admins cannot change their own membership")
var ErrGroupLastAdmin = errors.New("a group must keep at least one admin")
var ErrSystemGroupProtected = errors.New("system groups cannot be modified")

type UserGroupService interface {
	GetUserGroup(ctx context.Context, id int32) (model.UserGroup, error)
	GetUserGroups(ctx context.Context, ids []int32, memberUserID *int32) ([]model.UserGroup, error)
	GetUserGroupsPage(ctx context.Context, pattern string, skip, limit int, memberUserID *int32) ([]model.UserGroup, int, error)
	CreateUserGroup(ctx context.Context, u *model.UserGroup, creatorID int32) error
	UpdateUserGroup(ctx context.Context, id int32, fields *map[string]interface{}) error
	DeleteUserGroup(ctx context.Context, id int32) error

	GetUserGroupMembers(ctx context.Context, groupID int32) ([]model.GroupMember, error)
	AddUserGroupMembers(ctx context.Context, groupID int32, members []model.GroupMemberTarget) error
	UpdateUserGroupMemberRole(ctx context.Context, groupID int32, userID int32, role model.GroupMemberRole, actorID int32, actorSuper bool) error
	RemoveUserGroupMember(ctx context.Context, groupID int32, userID int32, actorID int32, actorSuper bool) error
	SetUserMemberships(ctx context.Context, userID int32, memberships []model.UserGroupMembership) error
	GetGroupMemberRole(ctx context.Context, groupID int32, userID int32) (model.GroupMemberRole, error)

	GetUserGroupImage(ctx context.Context, id int32) ([]byte, string, error)

	GetUserGroupPrivileges(ctx context.Context, groupID int32) ([]model.NodePrivilege, error)
}

type userGroupService struct {
	sqlRepo repository.SqlRepo
}

func NewUserGroupService(sqlRepo repository.SqlRepo) UserGroupService {
	return &userGroupService{
		sqlRepo: sqlRepo,
	}
}

func (s *userGroupService) GetUserGroup(ctx context.Context, id int32) (g model.UserGroup, err error) {
	ctx, span := withServiceSpan(ctx, "user_groups.get")
	defer func() { endServiceSpan(span, err) }()
	setNodeID(span, id)

	g, err = s.sqlRepo.FindUserGroupByID(ctx, id)
	if err != nil {
		return g, fmt.Errorf("user group with id %d not found: %w", id, err)
	}

	if err = s.fillMembers(ctx, &g); err != nil {
		return g, fmt.Errorf("failed to load members of user group %d: %w", id, err)
	}
	return g, nil
}

func (s *userGroupService) GetUserGroups(ctx context.Context, ids []int32, memberUserID *int32) (groups []model.UserGroup, err error) {
	ctx, span := withServiceSpan(ctx, "user_groups.list")
	defer func() { endServiceSpan(span, err) }()

	if len(ids) != 0 {
		groups, err = s.sqlRepo.FindUserGroupsByIDs(ctx, ids, memberUserID)
	} else {
		groups, err = s.sqlRepo.FindAllUserGroups(ctx, memberUserID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user groups: %w", err)
	}
	for i := range groups {
		if err = s.fillMembers(ctx, &groups[i]); err != nil {
			return nil, err
		}
	}
	return groups, nil
}

func (s *userGroupService) GetUserGroupsPage(ctx context.Context, pattern string, skip, limit int, memberUserID *int32) (groups []model.UserGroup, total int, err error) {
	ctx, span := withServiceSpan(ctx, "user_groups.page")
	defer func() { endServiceSpan(span, err) }()

	groups, err = s.sqlRepo.FindUserGroupsPage(ctx, pattern, skip, limit, memberUserID)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get user groups: %w", err)
	}
	for i := range groups {
		if err = s.fillMembers(ctx, &groups[i]); err != nil {
			return nil, 0, err
		}
	}
	total, err = s.sqlRepo.CountUserGroups(ctx, pattern, memberUserID)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count user groups: %w", err)
	}
	return groups, total, nil
}

func (s *userGroupService) CreateUserGroup(ctx context.Context, ug *model.UserGroup, creatorID int32) (err error) {
	ctx, span := withServiceSpan(ctx, "user_groups.create")
	defer func() { endServiceSpan(span, err) }()

	// Group creation and the creator's admin membership must succeed together;
	// otherwise a group could be left with nobody able to manage it.
	if err = s.sqlRepo.Do(ctx, func(tx repository.SqlRepo) error {
		if err := tx.CreateUserGroup(ctx, ug); err != nil {
			return err
		}
		return tx.CreateUserGroupMembers(ctx, ug.ID, []model.GroupMemberTarget{{
			UserID: creatorID,
			Role:   model.GROUP_MEMBER_ROLE_ADMIN,
		}})
	}); err != nil {
		return fmt.Errorf("failed to create user group: %w", err)
	}
	return nil
}

func (s *userGroupService) UpdateUserGroup(ctx context.Context, id int32, fields *map[string]interface{}) (err error) {
	ctx, span := withServiceSpan(ctx, "user_groups.update")
	defer func() { endServiceSpan(span, err) }()
	setNodeID(span, id)

	g, err := s.sqlRepo.FindUserGroupByID(ctx, id)
	if err != nil {
		return fmt.Errorf("user group with id %d not found: %w", id, err)
	}
	if g.SysGroup {
		return ErrSystemGroupProtected
	}

	if err = s.sqlRepo.Do(ctx, func(repo repository.SqlRepo) error {
		for k, v := range *fields {
			if err := repo.UpdateUserGroupFieldByID(ctx, id, k, v); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return fmt.Errorf("failed to update user group: %w", err)
	}
	return nil
}

func (s *userGroupService) DeleteUserGroup(ctx context.Context, id int32) (err error) {
	ctx, span := withServiceSpan(ctx, "user_groups.delete")
	defer func() { endServiceSpan(span, err) }()
	setNodeID(span, id)

	g, err := s.sqlRepo.FindUserGroupByID(ctx, id)
	if err != nil {
		return fmt.Errorf("user group with id %d not found: %w", id, err)
	}
	if g.SysGroup {
		return ErrSystemGroupProtected
	}

	if err = s.sqlRepo.DeleteUserGroupByID(ctx, id); err != nil {
		return fmt.Errorf("failed to delete user group: %w", err)
	}
	return nil
}

func (s *userGroupService) GetUserGroupMembers(ctx context.Context, groupID int32) (members []model.GroupMember, err error) {
	ctx, span := withServiceSpan(ctx, "user_groups.members")
	defer func() { endServiceSpan(span, err) }()
	setNodeID(span, groupID)

	members, err = s.sqlRepo.FindGroupMembers(ctx, groupID)
	if err != nil {
		return nil, fmt.Errorf("members of user group %d not found: %w", groupID, err)
	}
	return members, nil
}

func (s *userGroupService) AddUserGroupMembers(ctx context.Context, groupID int32, members []model.GroupMemberTarget) (err error) {
	ctx, span := withServiceSpan(ctx, "user_groups.add_members")
	defer func() { endServiceSpan(span, err) }()
	setNodeID(span, groupID)

	if len(members) == 0 {
		return nil
	}
	for _, member := range members {
		if !model.ValidGroupMemberRole(member.Role) {
			return fmt.Errorf("invalid group member role %q", member.Role)
		}
	}
	if err = s.sqlRepo.Do(ctx, func(repo repository.SqlRepo) error {
		return repo.CreateUserGroupMembers(ctx, groupID, members)
	}); err != nil {
		return fmt.Errorf("failed to add members to user group %d: %w", groupID, err)
	}
	return nil
}

func (s *userGroupService) UpdateUserGroupMemberRole(ctx context.Context, groupID int32, userID int32, role model.GroupMemberRole, actorID int32, actorSuper bool) (err error) {
	ctx, span := withServiceSpan(ctx, "user_groups.update_member")
	defer func() { endServiceSpan(span, err) }()
	setNodeID(span, groupID)

	if !model.ValidGroupMemberRole(role) {
		return fmt.Errorf("invalid group member role %q", role)
	}
	if !actorSuper && actorID == userID {
		return ErrGroupMemberSelfChange
	}

	if !actorSuper && role == model.GROUP_MEMBER_ROLE_MEMBER {
		currentRole, err := s.sqlRepo.GetGroupMemberRole(ctx, groupID, userID)
		if err != nil {
			return fmt.Errorf("membership of user %d in group %d not found: %w", userID, groupID, err)
		}
		if currentRole == model.GROUP_MEMBER_ROLE_ADMIN {
			n, err := s.sqlRepo.CountGroupAdmins(ctx, groupID)
			if err != nil {
				return fmt.Errorf("failed to count admins of group %d: %w", groupID, err)
			}
			if n <= 1 {
				return ErrGroupLastAdmin
			}
		}
	}

	if err = s.sqlRepo.UpdateUserGroupMemberRole(ctx, groupID, userID, role); err != nil {
		return fmt.Errorf("failed to update member %d of group %d: %w", userID, groupID, err)
	}
	return nil
}

func (s *userGroupService) RemoveUserGroupMember(ctx context.Context, groupID int32, userID int32, actorID int32, actorSuper bool) (err error) {
	ctx, span := withServiceSpan(ctx, "user_groups.remove_member")
	defer func() { endServiceSpan(span, err) }()
	setNodeID(span, groupID)

	if !actorSuper && actorID == userID {
		return ErrGroupMemberSelfChange
	}
	if !actorSuper {
		role, err := s.sqlRepo.GetGroupMemberRole(ctx, groupID, userID)
		if err != nil {
			return fmt.Errorf("membership of user %d in group %d not found: %w", userID, groupID, err)
		}
		if role == model.GROUP_MEMBER_ROLE_ADMIN {
			n, err := s.sqlRepo.CountGroupAdmins(ctx, groupID)
			if err != nil {
				return fmt.Errorf("failed to count admins of group %d: %w", groupID, err)
			}
			if n <= 1 {
				return ErrGroupLastAdmin
			}
		}
	}

	if err = s.sqlRepo.DeleteUserGroupMember(ctx, groupID, userID); err != nil {
		return fmt.Errorf("failed to remove member %d from user group %d: %w", userID, groupID, err)
	}
	return nil
}

func (s *userGroupService) SetUserMemberships(ctx context.Context, userID int32, memberships []model.UserGroupMembership) (err error) {
	ctx, span := withServiceSpan(ctx, "user_groups.set_memberships")
	defer func() { endServiceSpan(span, err) }()
	setUserID(span, userID)

	wanted := make(map[int32]model.GroupMemberRole, len(memberships))
	for _, membership := range memberships {
		if !model.ValidGroupMemberRole(membership.Role) {
			return fmt.Errorf("invalid group member role %q", membership.Role)
		}
		wanted[membership.GroupID] = membership.Role
	}

	if err = s.sqlRepo.Do(ctx, func(repo repository.SqlRepo) error {
		current, err := repo.FindUserGroupIDsByUserID(ctx, userID)
		if err != nil {
			return err
		}
		currentSet := make(map[int32]bool, len(current))
		for _, gid := range current {
			currentSet[gid] = true
		}
		for gid, role := range wanted {
			if !currentSet[gid] {
				if err := repo.CreateUserGroupMembers(ctx, gid, []model.GroupMemberTarget{{UserID: userID, Role: role}}); err != nil {
					return err
				}
			}
		}
		for gid := range currentSet {
			if _, ok := wanted[gid]; !ok {
				if err := repo.DeleteUserGroupMember(ctx, gid, userID); err != nil {
					return err
				}
			}
		}
		return nil
	}); err != nil {
		return fmt.Errorf("failed to set user %d memberships: %w", userID, err)
	}
	return nil
}

func (s *userGroupService) GetGroupMemberRole(ctx context.Context, groupID int32, userID int32) (role model.GroupMemberRole, err error) {
	ctx, span := withServiceSpan(ctx, "user_groups.member_role")
	defer func() { endServiceSpan(span, err) }()
	setNodeID(span, groupID)

	role, err = s.sqlRepo.GetGroupMemberRole(ctx, groupID, userID)
	if err != nil {
		return role, fmt.Errorf("membership of user %d in group %d not found: %w", userID, groupID, err)
	}
	return role, nil
}

func (s *userGroupService) GetUserGroupImage(ctx context.Context, id int32) (data []byte, mimeType string, err error) {
	ctx, span := withServiceSpan(ctx, "user_groups.get_image")
	defer func() { endServiceSpan(span, err) }()
	setNodeID(span, id)

	return s.sqlRepo.FindUserGroupImageByID(ctx, id)
}

func (s *userGroupService) GetUserGroupPrivileges(ctx context.Context, groupID int32) (privs []model.NodePrivilege, err error) {
	ctx, span := withServiceSpan(ctx, "user_groups.privileges")
	defer func() { endServiceSpan(span, err) }()
	setNodeID(span, groupID)

	privs, err = s.sqlRepo.FindNodePrivsByGroupID(ctx, groupID)
	if err != nil {
		return nil, fmt.Errorf("privileges of user group %d not found: %w", groupID, err)
	}
	return privs, nil
}

func (s *userGroupService) fillMembers(ctx context.Context, g *model.UserGroup) error {
	members, err := s.sqlRepo.FindGroupMembers(ctx, g.ID)
	if err != nil {
		return err
	}
	g.Members = members
	return nil
}
