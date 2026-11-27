package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gopkg.in/guregu/null.v4"
)

const ROOT_ID = 1
const HOME_ID = 2

const KindFolder = "Folder"
const KindTimeseries = "Timeseries"

type NodePathIDs []int32

func (p *NodePathIDs) Scan(src any) error {
	return pq.Array((*[]int32)(p)).Scan(src)
}

type Node struct {
	ID          int32       `db:"id" json:"id"`
	DisplayName string      `db:"display_name" json:"display_name"`
	Kind        string      `db:"kind" json:"kind"`
	ParentID    int32       `db:"parent_id" json:"parent_id"`
	Permission  uint8       `db:"permission" json:"permission"`
	NodePath    string      `db:"node_path" json:"node_path"`
	NodePathIDs NodePathIDs `db:"node_path_ids" json:"node_path_ids"`
	CreatedAt   null.Time   `db:"created_at" json:"created_at"`
	Metadata    Metadata    `db:"metadata" json:"metadata"`
}

type NodePrivilege struct {
	ID             int32    `db:"id" json:"id"`
	NodeID         int32    `db:"node_id" json:"node_id"`
	GrantorID      int32    `db:"grantor_id" json:"grantor_id"`
	GranteeID      null.Int `db:"grantee_id" json:"grantee_id"`
	GranteeGroupID null.Int `db:"grantee_group_id" json:"grantee_group_id"`
	Permission     uint8    `db:"permission" json:"permission"`
}

type NodePrivilegeView struct {
	ID                 int32  `db:"id" json:"id"`
	NodeID             int32  `db:"node_id" json:"node_id"`
	NodePath           string `db:"node_path" json:"node_path"`
	GrantorID          int32  `db:"grantor_id" json:"grantor_id"`
	GrantorDisplayName string `db:"grantor_display_name" json:"grantor_display_name"`
	GranteeID          int32  `db:"grantee_id" json:"grantee_id"`
	GranteeDisplayName string `db:"grantee_display_name" json:"grantee_display_name"`
	GranteeIsGroup     bool   `db:"grantee_is_group" json:"grantee_is_group"`
	Permission         uint8  `db:"permission" json:"permission"`
}

type NodeToken struct {
	ID          int32     `db:"id" json:"id"`
	NodeID      int32     `db:"node_id" json:"node_id"`
	DisplayName string    `db:"display_name" json:"display_name"`
	Active      bool      `db:"active" json:"active"`
	Token       uuid.UUID `db:"token" json:"token"`
	Permission  uint8     `db:"permission" json:"permission"`
}

type NodeSearch struct {
	Total int32  `json:"total"`
	Hits  []Node `json:"hits"`
}

type NodeTimeSpan struct {
	ID        int32
	ParentID  int32
	ParentIdx int32 // Direct index in the array for O(1) access without map lookup

	LocalFirst time.Time
	LocalLast  time.Time

	AggFirst time.Time
	AggLast  time.Time
}

func NewNodePrivilege(nodeID int32, grantorID int32, granteeID int32) NodePrivilege {
	return NodePrivilege{NodeID: nodeID, GrantorID: grantorID, GranteeID: null.IntFrom(int64(granteeID)), Permission: FULL_PERMISSION}
}

// NewNodeToken creates a token for nodeID carrying the given permission bits
// (0-7). Callers that do not vary the permission should pass FULL_PERMISSION.
func NewNodeToken(nodeID int32, permission uint8) NodeToken {
	uu, _ := uuid.NewRandom()
	if permission > FULL_PERMISSION {
		permission = FULL_PERMISSION
	}
	return NodeToken{NodeID: nodeID, Token: uu, Permission: permission}
}
