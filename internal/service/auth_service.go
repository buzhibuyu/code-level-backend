package service

import (
	"errors"

	"github.com/buzhibuyu/code-level-backend/internal/model"
	"github.com/buzhibuyu/code-level-backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(userRepo *repository.UserRepository) *AuthService {
	return &AuthService{
		userRepo: userRepo,
	}
}

func (s *AuthService) Register(user *model.User) error {

	if user.Account == "" || user.Email == "" || user.Password == "" {
		return errors.New("用户名、邮箱、密码不能为空")
	}
	if len(user.Password) < 6 {
		return errors.New("密码长度不能小于6位")
	}
	_, err := s.userRepo.FindByAccount(user.Account)
	if err == nil {
		return errors.New("账号已存在")
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	_, err = s.userRepo.FindByEmail(user.Email)
	if err == nil {
		return errors.New("邮箱已注册")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	// bcrypt 加密密码，绝对不能存明文
	hashPwd, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashPwd)

	err = s.userRepo.Create(user)
	if err != nil {
		return err

	}

	return nil
}
