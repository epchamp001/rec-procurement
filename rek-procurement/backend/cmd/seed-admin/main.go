// seed-admin создаёт первого пользователя (admin/admin) или добавляет админа по логину/паролю.
// Запуск: make seed-admin
// Добавить админа: go run ./cmd/seed-admin --login newadmin --password secret
package main

import (
	"context"
	"log"

	"github.com/spf13/pflag"
	"go.uber.org/zap"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/config"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/password"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/txmanager"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/repository/storage/postgres/users"
)

const defaultLogin = "admin"
const defaultPassword = "admin"

func main() {
	cfgPath := pflag.String("config", "configs", "path to config dir or config.yaml")
	envPath := pflag.String("env", ".env", "path to .env file")
	login := pflag.String("login", "", "логин нового админа (если пусто: при пустой БД создаётся admin/admin)")
	pass := pflag.String("password", "", "пароль (обязателен при --login)")
	pflag.Parse()

	if *login != "" && *pass == "" {
		log.Fatal("Для --login укажите --password")
	}

	cfg, err := config.LoadConfig(*cfgPath, *envPath)
	if err != nil {
		log.Fatal("Load config: ", err)
	}

	logger := zap.NewNop().Sugar()
	pool, err := cfg.Storage.ConnectMaster(logger)
	if err != nil {
		log.Fatal("Connect DB: ", err)
	}
	defer pool.Close()

	tx := txmanager.NewTransactor(pool)
	userRepo := users.NewUsersRepo(tx)
	hasher := password.NewBCryptHasher(cfg.Auth.BcryptCost, cfg.Auth.PasswordPepper)

	ctx := context.Background()

	useLogin := defaultLogin
	usePass := defaultPassword
	if *login != "" {
		useLogin = *login
		if *pass == "" {
			log.Fatal("Для --login нужно указать --password")
		}
		usePass = *pass
	}

	_, total, err := userRepo.List(ctx, domain.UserListFilter{Limit: 1})
	if err != nil {
		log.Fatal("List users: ", err)
	}
	if total == 0 && *login == "" {
		// Первый пользователь — создаём admin/admin
		if err := createUser(ctx, userRepo, hasher, useLogin, usePass, domain.RoleAdmin); err != nil {
			log.Fatal("Create admin: ", err)
		}
		log.Printf("Создан первый пользователь: логин %q, пароль %q. Смените пароль после входа.\n", useLogin, usePass)
		return
	}
	if total > 0 && *login == "" {
		log.Println("Пользователи уже есть. Добавить админа: go run ./cmd/seed-admin --login <логин> --password <пароль>")
		return
	}
	if err := createUser(ctx, userRepo, hasher, useLogin, usePass, domain.RoleAdmin); err != nil {
		log.Fatal("Create admin: ", err)
	}
	log.Printf("Создан админ: логин %q.\n", useLogin)
}

func createUser(ctx context.Context, repo *users.UsersPostgresRepo, hasher password.PasswordHasher, login, pass string, role domain.Role) error {
	hash, err := hasher.Hash(pass)
	if err != nil {
		return err
	}
	u := &domain.User{Login: login, PasswordHash: hash, Role: role}
	return repo.Create(ctx, u)
}
