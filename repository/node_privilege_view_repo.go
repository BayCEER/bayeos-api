package repository

import (
	"context"

	"github.com/BayCEER/bayeos/bayeos-api/model"
)

func (r *SqlRepo) FindNodePrivsViewByUserID(ctx context.Context, ID int32) ([]model.NodePrivilegeView, error) {
	p := []model.NodePrivilegeView{}
	stmt := `SELECT np.id as id, n.id as node_id, (n."path").path as node_path, np.grantor_id, 
		gu.display_name as grantor_display_name,
		coalesce(np.grantee_group_id,np.grantee_id ) as grantee_id, 
		coalesce(ug.display_name,us.display_name) as grantee_display_name,
		np.grantee_group_id is not null as grantee_is_group, 
		np."permission" 
		FROM node_privilege np join node n on n.id = np.node_id 
		left outer join user_group ug on np.grantee_group_id = ug.id
		left outer join users us on np.grantee_id = us.id
		join users gu on np.grantor_id = gu.id 
		WHERE np.grantee_id=$1 OR np.grantor_id=$1 ORDER BY n.id`
	c, span := withQuerySpan(ctx, stmt)
	err := r.trans.SelectContext(c, &p, stmt, ID)
	endQuerySpan(span, err)
	if err != nil {
		return p, err
	}
	return p, nil
}
