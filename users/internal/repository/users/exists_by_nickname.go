package users

import "context"

func (r *Repository) ExistsByNickname(_ context.Context, _ string) (bool, error) {
	return true, nil
}
