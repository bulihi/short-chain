package services

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"short-chain/database"
	"short-chain/models"
)

type ShortLinkService struct{}

func NewShortLinkService() *ShortLinkService {
	return &ShortLinkService{}
}

// 创建短链
func (s *ShortLinkService) Create(_ int, req *models.ShortLinkCreate) error {
	urlsJSON, err := json.Marshal(req.OriginalURLs)
	if err != nil {
		return fmt.Errorf("failed to marshal URLs: %v", err)
	}

	// 生成随机短码（5位字母+数字）
	shortCode, err := generateShortCode(5)
	if err != nil {
		return err
	}

	query := `INSERT INTO short_links (title, short_code, original_urls, fallback_url, remark, expire_time, status)
	          VALUES (?, ?, ?, ?, ?, ?, ?)`

	_, err = database.DB.Exec(query, req.Title, shortCode, string(urlsJSON), req.FallbackURL, req.Remark, req.ExpireTime, req.Status)

	return err
}

// 获取短链列表
func (s *ShortLinkService) GetList(_ int, page, pageSize int) ([]*models.ShortLink, int, error) {
	// 获取总数
	var total int
	countQuery := `SELECT COUNT(*) FROM short_links`
	err := database.DB.QueryRow(countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// 获取列表
	offset := (page - 1) * pageSize
	query := `SELECT id, title, short_code, original_urls, fallback_url,
			  clicks, remark, expire_time, create_time, status 
			  FROM short_links ORDER BY create_time DESC LIMIT ? OFFSET ?`

	rows, err := database.DB.Query(query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var links []*models.ShortLink
	for rows.Next() {
		link := &models.ShortLink{}
		var urlsJSON string
		var expireTime sql.NullTime

		err := rows.Scan(&link.ID, &link.Title, &link.ShortCode,
			&urlsJSON, &link.FallbackURL, &link.Clicks, &link.Remark, &expireTime,
			&link.CreateTime, &link.Status)
		if err != nil {
			return nil, 0, err
		}

		// 解析URL列表
		if err := json.Unmarshal([]byte(urlsJSON), &link.OriginalURLs); err != nil {
			return nil, 0, err
		}

		if expireTime.Valid {
			link.ExpireTime = &expireTime.Time
		}

		links = append(links, link)
	}

	return links, total, nil
}

// 获取短链详情
func (s *ShortLinkService) GetByID(id int) (*models.ShortLink, error) {
	query := `SELECT id, title, short_code, original_urls, fallback_url,
			  clicks, remark, expire_time, create_time, status 
			  FROM short_links WHERE id = ?`

	link := &models.ShortLink{}
	var urlsJSON string
	var expireTime sql.NullTime

	err := database.DB.QueryRow(query, id).Scan(&link.ID, &link.Title, &link.ShortCode,
		&urlsJSON, &link.FallbackURL, &link.Clicks, &link.Remark, &expireTime,
		&link.CreateTime, &link.Status)
	if err != nil {
		return nil, err
	}

	// 解析URL列表
	if err := json.Unmarshal([]byte(urlsJSON), &link.OriginalURLs); err != nil {
		return nil, err
	}

	if expireTime.Valid {
		link.ExpireTime = &expireTime.Time
	}

	return link, nil
}

// 根据短链代码获取短链
func (s *ShortLinkService) GetByShortCode(shortCode string) (*models.ShortLink, error) {
	query := `SELECT id, title, short_code, original_urls, fallback_url,
			  clicks, remark, expire_time, create_time, status 
			  FROM short_links WHERE short_code = ? AND status = 1`

	link := &models.ShortLink{}
	var urlsJSON string
	var expireTime sql.NullTime

	err := database.DB.QueryRow(query, shortCode).Scan(&link.ID, &link.Title, &link.ShortCode,
		&urlsJSON, &link.FallbackURL, &link.Clicks, &link.Remark, &expireTime,
		&link.CreateTime, &link.Status)
	if err != nil {
		return nil, err
	}

	// 解析URL列表
	if err := json.Unmarshal([]byte(urlsJSON), &link.OriginalURLs); err != nil {
		return nil, err
	}

	if expireTime.Valid {
		link.ExpireTime = &expireTime.Time
	}

	return link, nil
}

// 更新短链
func (s *ShortLinkService) Update(id int, req *models.ShortLinkUpdate) error {
	urlsJSON, err := json.Marshal(req.OriginalURLs)
	if err != nil {
		return fmt.Errorf("failed to marshal URLs: %v", err)
	}

	query := `UPDATE short_links SET title = ?, original_urls = ?, fallback_url = ?,
	          remark = ?, expire_time = ?, status = ? WHERE id = ?`

	_, err = database.DB.Exec(query, req.Title, string(urlsJSON), req.FallbackURL,
		req.Remark, req.ExpireTime, req.Status, id)

	return err
}

// 删除短链
func (s *ShortLinkService) Delete(id int) error {
	query := `DELETE FROM short_links WHERE id = ?`
	_, err := database.DB.Exec(query, id)
	return err
}

// 获取轮询URL（简单顺序轮询）
func (s *ShortLinkService) GetRoundRobinURL(link *models.ShortLink) string {
	if len(link.OriginalURLs) == 0 {
		return link.FallbackURL
	}

	index := link.Clicks % len(link.OriginalURLs)
	return link.OriginalURLs[index]
}

// 增加点击次数
func (s *ShortLinkService) IncrementClicks(id int) error {
	query := `UPDATE short_links SET clicks = clicks + 1 WHERE id = ?`
	_, err := database.DB.Exec(query, id)
	return err
}

// 生成随机短码（长度n，字符集0-9a-z）
func generateShortCode(n int) (string, error) {
	if n < 5 {
		n = 5
	}
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	// 用hex编码获取可见字符，再映射到base36字符集
	hexStr := hex.EncodeToString(b)
	alphabet := []byte("abcdefghijklmnopqrstuvwxyz0123456789")
	out := make([]byte, 0, n)
	for i := 0; i < len(hexStr) && len(out) < n; i++ {
		out = append(out, alphabet[int(hexStr[i])%len(alphabet)])
	}
	return string(out), nil
}
