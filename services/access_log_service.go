package services

import (
	"short-chain/database"
	"time"
)

type AccessLogService struct{}

func NewAccessLogService() *AccessLogService {
	return &AccessLogService{}
}

// 记录访问日志（兼容旧签名）
func (s *AccessLogService) LogAccess(shortLinkID int, clientIP, userAgent, referer, redirectURL, status string) error {
	return s.LogAccessWithRemark(shortLinkID, clientIP, userAgent, referer, redirectURL, status, "")
}

// 记录访问日志（含remark）
func (s *AccessLogService) LogAccessWithRemark(shortLinkID int, clientIP, userAgent, referer, redirectURL, status, remark string) error {
	query := `INSERT INTO access_logs (short_link_id, ip, user_agent, referer, redirect_url, status, remark, create_time)
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := database.DB.Exec(query, shortLinkID, clientIP, userAgent, referer, redirectURL, status, remark, time.Now())
	return err
}

// 获取访问日志列表
func (s *AccessLogService) GetList(shortLinkID int, page, pageSize int) ([]map[string]interface{}, int, error) {
	// 获取总数
	var total int
	countQuery := `SELECT COUNT(*) FROM access_logs WHERE short_link_id = ?`
	err := database.DB.QueryRow(countQuery, shortLinkID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// 获取列表
	offset := (page - 1) * pageSize
	query := `SELECT id, short_link_id, ip, user_agent, referer, redirect_url, status, remark, create_time
			  FROM access_logs WHERE short_link_id = ? ORDER BY create_time DESC LIMIT ? OFFSET ?`
	rows, err := database.DB.Query(query, shortLinkID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []map[string]interface{}
	for rows.Next() {
		var id, sid int
		var ip, userAgent, referer, redirectURL, status, remark string
		var createTime time.Time
		if err := rows.Scan(&id, &sid, &ip, &userAgent, &referer, &redirectURL, &status, &remark, &createTime); err != nil {
			return nil, 0, err
		}
		log := map[string]interface{}{
			"id":            id,
			"short_link_id": sid,
			"ip":            ip,
			"user_agent":    userAgent,
			"referer":       referer,
			"redirect_url":  redirectURL,
			"status":        status,
			"remark":        remark,
			"create_time":   createTime,
		}
		logs = append(logs, log)
	}
	return logs, total, nil
}

// 获取访问统计（不变）
func (s *AccessLogService) GetStats(shortLinkID int) (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	var totalVisits int
	if err := database.DB.QueryRow(`SELECT COUNT(*) FROM access_logs WHERE short_link_id = ?`, shortLinkID).Scan(&totalVisits); err != nil {
		return nil, err
	}
	stats["total_visits"] = totalVisits
	var successVisits int
	if err := database.DB.QueryRow(`SELECT COUNT(*) FROM access_logs WHERE short_link_id = ? AND status = 'success'`, shortLinkID).Scan(&successVisits); err != nil {
		return nil, err
	}
	stats["success_visits"] = successVisits
	var blockedVisits int
	if err := database.DB.QueryRow(`SELECT COUNT(*) FROM access_logs WHERE short_link_id = ? AND status = 'blocked'`, shortLinkID).Scan(&blockedVisits); err != nil {
		return nil, err
	}
	stats["blocked_visits"] = blockedVisits
	var botVisits int
	if err := database.DB.QueryRow(`SELECT COUNT(*) FROM access_logs WHERE short_link_id = ? AND status = 'bot'`, shortLinkID).Scan(&botVisits); err != nil {
		return nil, err
	}
	stats["bot_visits"] = botVisits
	recentQuery := `SELECT DATE(create_time) as date, COUNT(*) as count 
					FROM access_logs 
					WHERE short_link_id = ? AND create_time >= DATE_SUB(NOW(), INTERVAL 7 DAY)
					GROUP BY DATE(create_time) 
					ORDER BY date`
	recentRows, err := database.DB.Query(recentQuery, shortLinkID)
	if err != nil {
		return nil, err
	}
	defer recentRows.Close()
	var recentTrend []map[string]interface{}
	for recentRows.Next() {
		var date string
		var count int
		if err := recentRows.Scan(&date, &count); err != nil {
			continue
		}
		recentTrend = append(recentTrend, map[string]interface{}{"date": date, "count": count})
	}
	stats["recent_trend"] = recentTrend
	return stats, nil
}
