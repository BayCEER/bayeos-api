package repository

import (
	"context"
	"database/sql"

	"github.com/BayCEER/bayeos/bayeos-api/model"
)

func (r *SqlRepo) FindFavoritesByUserID(ctx context.Context, userID int32) ([]model.Favorite, error) {
	favorites := []model.Favorite{}
	stmt := `SELECT
		f.node_id AS id,
		f.user_id,
		f.created_at,
		COALESCE(n.display_name, '') AS display_name,
		COALESCE((n.path).path, '') AS node_path,
		COALESCE(n.kind, '') AS node_kind
	FROM user_favorite f
	LEFT JOIN node n ON n.id = f.node_id
	WHERE f.user_id = $1
	ORDER BY f.created_at DESC, f.id DESC`
	cx, span := withQuerySpan(ctx, stmt)
	err := r.trans.SelectContext(cx, &favorites, stmt, userID)
	endQuerySpan(span, err)
	if err != nil {
		return nil, err
	}
	return favorites, nil
}

func (r *SqlRepo) FindFavoriteByUserAndID(ctx context.Context, userID int32, id int32) (model.Favorite, error) {
	var f model.Favorite
	stmt := `SELECT
		f.node_id AS id,
		f.user_id,
		f.created_at,
		COALESCE(n.display_name, '') AS display_name,
		COALESCE((n.path).path, '') AS node_path,
		COALESCE(n.kind, '') AS node_kind
	FROM user_favorite f
	LEFT JOIN node n ON n.id = f.node_id
	WHERE f.user_id = $1 AND f.node_id = $2`
	cx, span := withQuerySpan(ctx, stmt)
	err := r.trans.GetContext(cx, &f, stmt, userID, id)
	endQuerySpan(span, err)
	return f, err
}

func (r *SqlRepo) CreateFavorite(ctx context.Context, userID int32, nodeID int32) (model.Favorite, error) {
	stmt := `INSERT INTO user_favorite (user_id, node_id) VALUES ($1, $2)`
	cx, span := withQuerySpan(ctx, stmt)
	_, err := r.trans.ExecContext(cx, stmt, userID, nodeID)
	endQuerySpan(span, err)
	if err != nil {
		return model.Favorite{}, err
	}
	return r.FindFavoriteByUserAndID(ctx, userID, nodeID)
}

func (r *SqlRepo) DeleteFavorite(ctx context.Context, userID int32, nodeID int32) error {
	stmt := `DELETE FROM user_favorite WHERE user_id = $1 AND node_id = $2`
	cx, span := withQuerySpan(ctx, stmt)
	res, err := r.trans.ExecContext(cx, stmt, userID, nodeID)
	endQuerySpan(span, err)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
