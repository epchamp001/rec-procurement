package users

import (
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/txmanager"
)

type UsersPostgresRepo struct {
	tx txmanager.TxManager
}

func NewUsersRepo(tx txmanager.TxManager) *UsersPostgresRepo {
	return &UsersPostgresRepo{tx: tx}
}
