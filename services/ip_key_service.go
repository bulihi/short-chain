package services

import (
	"database/sql"
	"short-chain/database"
	"short-chain/models"
)

type IPRegKeyService struct{}

func NewIPRegKeyService() *IPRegKeyService { return &IPRegKeyService{} }

func (s *IPRegKeyService) Create(req *models.IPRegKeyCreate) error {
	_, err := database.DB.Exec("INSERT INTO sys_server_ipregkey (`key`) VALUES (?)", req.Key)
	return err
}

func (s *IPRegKeyService) GetList(page, pageSize int) ([]*models.IPRegKey, int, error) {
	var total int
	if err := database.DB.QueryRow("SELECT COUNT(*) FROM sys_server_ipregkey").Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	rows, err := database.DB.Query("SELECT id, `key`, COALESCE(status,''), COALESCE(`credits`,'') FROM sys_server_ipregkey ORDER BY id DESC LIMIT ? OFFSET ?", pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var list []*models.IPRegKey
	for rows.Next() {
		m := &models.IPRegKey{}
		if err := rows.Scan(&m.ID, &m.Key, &m.Status, &m.Credits); err != nil {
			return nil, 0, err
		}
		list = append(list, m)
	}
	return list, total, nil
}

func (s *IPRegKeyService) Update(id int, req *models.IPRegKeyUpdate) error {
	_, err := database.DB.Exec("UPDATE sys_server_ipregkey SET `key` = ? WHERE id = ?", req.Key, id)
	return err
}

func (s *IPRegKeyService) Delete(id int) error {
	_, err := database.DB.Exec("DELETE FROM sys_server_ipregkey WHERE id = ?", id)
	return err
}

// 仅供外部接口更新状态及积分
func (s *IPRegKeyService) UpdateMeta(id int, req *models.IPRegKeyMetaUpdate) error {
	_, err := database.DB.Exec("UPDATE sys_server_ipregkey SET status = ?, `credits` = ? WHERE id = ?", req.Status, req.Credits, id)
	return err
}

// 获取一个可用的 Key（status != '0' 优先有 credits 值的）
func (s *IPRegKeyService) GetUsableKey() (*models.IPRegKey, error) {
	row := database.DB.QueryRow("SELECT id, `key`, COALESCE(status,''), COALESCE(`credits`, '') FROM sys_server_ipregkey WHERE (status IS NULL OR status <> '0') ORDER BY id DESC LIMIT 1")
	m := &models.IPRegKey{}
	if err := row.Scan(&m.ID, &m.Key, &m.Status, &m.Credits); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return m, nil
}

// 更新Key的剩余积分与状态
func (s *IPRegKeyService) SaveCreditsAndMaybeDisable(id int, credits int) error {
	status := "1"
	if credits < 100 {
		status = "0"
	}
	_, err := database.DB.Exec("UPDATE sys_server_ipregkey SET `credits` = ?, status = ? WHERE id = ?", credits, status, id)
	return err
}
