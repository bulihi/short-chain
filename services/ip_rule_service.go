package services

import (
	"net"
	"short-chain/database"
	"short-chain/models"
)

type IPRuleService struct{}

func NewIPRuleService() *IPRuleService {
	return &IPRuleService{}
}

// 创建IP规则
func (s *IPRuleService) Create(req *models.IPRuleCreate) error {
	query := `INSERT INTO ip_rules (ip, ip_range, type, remark, status) VALUES (?, ?, ?, ?, ?)`
	_, err := database.DB.Exec(query, req.IP, req.IPRange, req.Type, req.Remark, req.Status)
	return err
}

// 获取IP规则列表
func (s *IPRuleService) GetList(ruleType string, page, pageSize int) ([]*models.IPRule, int, error) {
	// 获取总数
	var total int
	var countQuery string
	var countArgs []interface{}

	if ruleType != "" {
		countQuery = `SELECT COUNT(*) FROM ip_rules WHERE type = ?`
		countArgs = append(countArgs, ruleType)
	} else {
		countQuery = `SELECT COUNT(*) FROM ip_rules`
	}

	err := database.DB.QueryRow(countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// 获取列表
	offset := (page - 1) * pageSize
	var query string
	var args []interface{}

	if ruleType != "" {
		query = `SELECT id, ip, ip_range, type, remark, create_time, status 
				 FROM ip_rules WHERE type = ? ORDER BY create_time DESC LIMIT ? OFFSET ?`
		args = append(args, ruleType, pageSize, offset)
	} else {
		query = `SELECT id, ip, ip_range, type, remark, create_time, status 
				 FROM ip_rules ORDER BY create_time DESC LIMIT ? OFFSET ?`
		args = append(args, pageSize, offset)
	}

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var rules []*models.IPRule
	for rows.Next() {
		rule := &models.IPRule{}
		err := rows.Scan(&rule.ID, &rule.IP, &rule.IPRange, &rule.Type, &rule.Remark, &rule.CreateTime, &rule.Status)
		if err != nil {
			return nil, 0, err
		}
		rules = append(rules, rule)
	}

	return rules, total, nil
}

// 更新IP规则
func (s *IPRuleService) Update(id int, req *models.IPRuleUpdate) error {
	query := `UPDATE ip_rules SET ip = ?, ip_range = ?, type = ?, remark = ?, status = ? WHERE id = ?`
	_, err := database.DB.Exec(query, req.IP, req.IPRange, req.Type, req.Remark, req.Status, id)
	return err
}

// 删除IP规则
func (s *IPRuleService) Delete(id int) error {
	query := `DELETE FROM ip_rules WHERE id = ?`
	_, err := database.DB.Exec(query, id)
	return err
}

// 检查IP是否被允许访问
func (s *IPRuleService) IsIPAllowed(clientIP string) (bool, string) {
	// 放行本地与内网IP
	if s.isLocalOrPrivateIP(clientIP) {
		return true, "ipwhite"
	}
	// 先检查白名单
	whitelistQuery := `SELECT ip, ip_range FROM ip_rules WHERE type = 'whitelist' AND status = 1`
	whitelistRows, err := database.DB.Query(whitelistQuery)
	if err != nil {
		return false, "白名单有问题"
	}
	defer whitelistRows.Close()

	// 如果在白名单中，直接允许
	for whitelistRows.Next() {
		var ip, ipRange string
		err := whitelistRows.Scan(&ip, &ipRange)
		if err != nil {
			continue
		}

		if s.isIPMatch(clientIP, ip, ipRange) {
			return true, "ipwhite"
		}
	}

	// 检查黑名单
	blacklistQuery := `SELECT ip, ip_range FROM ip_rules WHERE type = 'blacklist' AND status = 1`
	blacklistRows, err := database.DB.Query(blacklistQuery)
	if err != nil {
		return false, "blacklist"
	}
	defer blacklistRows.Close()

	// 如果在黑名单中，拒绝访问
	for blacklistRows.Next() {
		var ip, ipRange string
		err := blacklistRows.Scan(&ip, &ipRange)
		if err != nil {
			continue
		}

		if s.isIPMatch(clientIP, ip, ipRange) {
			return false, "notallow"
		}
	}

	// 默认允许访问
	return true, "allow"
}

// 检查IP是否匹配规则
func (s *IPRuleService) isIPMatch(clientIP, ruleIP, ruleIPRange string) bool {
	// 检查单个IP
	if ruleIP != "" && ruleIP == clientIP {
		return true
	}

	// 检查IP段
	if ruleIPRange != "" {
		if s.isIPInRange(clientIP, ruleIPRange) {
			return true
		}
	}

	return false
}

// 检查IP是否在指定范围内
func (s *IPRuleService) isIPInRange(clientIP, ipRange string) bool {
	// 支持CIDR格式 (如: 192.168.1.0/24)
	if _, ipNet, err := net.ParseCIDR(ipRange); err == nil {
		clientIPParsed := net.ParseIP(clientIP)
		if clientIPParsed != nil {
			return ipNet.Contains(clientIPParsed)
		}
	}

	// 支持IP段格式 (如: 192.168.1.1-192.168.1.255)
	if s.isIPRangeFormat(ipRange) {
		return s.isIPInRangeFormat(clientIP, ipRange)
	}

	return false
}

// 判断是否为本地或内网IP
func (s *IPRuleService) isLocalOrPrivateIP(ipStr string) bool {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false
	}
	// localhost
	if ip.IsLoopback() {
		return true
	}
	// 私有网段：10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 169.254.0.0/16(链路本地)
	privateCIDRs := []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "169.254.0.0/16"}
	for _, cidr := range privateCIDRs {
		if _, n, err := net.ParseCIDR(cidr); err == nil {
			if n.Contains(ip) {
				return true
			}
		}
	}
	return false
}

// 检查是否为IP段格式
func (s *IPRuleService) isIPRangeFormat(ipRange string) bool {
	// 简单检查是否包含连字符
	return len(ipRange) > 0 && ipRange[0] != '/' && ipRange[len(ipRange)-1] != '/'
}

// 检查IP是否在IP段范围内
func (s *IPRuleService) isIPInRangeFormat(clientIP, ipRange string) bool {
	// 这里可以实现更复杂的IP段检查逻辑
	// 暂时返回false，可以根据需要扩展
	return false
}
