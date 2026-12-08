package model

import "gopkg.in/guregu/null.v4"

type Favorite struct {
	ID          int32     `db:"id" json:"id"`
	UserID      int32     `db:"user_id" json:"-"`
	CreatedAt   null.Time `db:"created_at" json:"created_at,omitempty"`
	DisplayName string    `db:"display_name" json:"display_name"`
	NodePath    string    `db:"node_path" json:"node_path,omitempty"`
	NodeKind    string    `db:"node_kind" json:"node_kind,omitempty"`
}

type FavoriteCreate struct {
	ID int32 `json:"id"`
}
