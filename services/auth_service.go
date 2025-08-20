package services

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"fmt"
	"short-chain/database"
	"short-chain/models"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct{}

func NewAuthService() *AuthService {
	return &AuthService{}
}

// 管理员登录
func (s *AuthService) Login(req *models.AdminLogin) (*models.Admin, error) {
	query := `SELECT id, username, password, email, create_time, last_login, status 
			  FROM admins WHERE username = ? AND status = 1`

	admin := &models.Admin{}
	var lastLogin sql.NullTime

	err := database.DB.QueryRow(query, req.Username).Scan(&admin.ID, &admin.Username, &admin.Password,
		&admin.Email, &admin.CreateTime, &lastLogin, &admin.Status)
	if err != nil {
		return nil, err
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(req.Password)); err != nil {
		return nil, err
	}

	// 更新最后登录时间
	updateQuery := `UPDATE admins SET last_login = ? WHERE id = ?`
	_, err = database.DB.Exec(updateQuery, time.Now(), admin.ID)
	if err != nil {
		// 记录错误但不影响登录
	}

	if lastLogin.Valid {
		admin.LastLogin = &lastLogin.Time
	}

	return admin, nil
}

// 创建管理员
func (s *AuthService) CreateAdmin(req *models.AdminCreate) error {
	// 检查用户名是否已存在
	var exists int
	checkQuery := `SELECT COUNT(*) FROM admins WHERE username = ?`
	err := database.DB.QueryRow(checkQuery, req.Username).Scan(&exists)
	if err != nil {
		return err
	}
	if exists > 0 {
		return fmt.Errorf("用户名已存在")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// 插入新管理员
	query := `INSERT INTO admins (username, password, email, create_time, status) VALUES (?, ?, ?, ?, 1)`
	_, err = database.DB.Exec(query, req.Username, string(hashedPassword), req.Email, time.Now())
	return err
}

// 生成随机会话ID
func (s *AuthService) GenerateSessionID() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// 验证管理员权限
func (s *AuthService) ValidateAdmin(adminID int) (bool, error) {
	query := `SELECT COUNT(*) FROM admins WHERE id = ? AND status = 1`
	var count int
	err := database.DB.QueryRow(query, adminID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
