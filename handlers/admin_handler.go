package handlers

import (
	"html/template"
	"net/http"
	"path/filepath"
	"short-chain/services"
	"strconv"
)

type AdminHandler struct {
	shortLinkService *services.ShortLinkService
	ipRuleService    *services.IPRuleService
	accessLogService *services.AccessLogService
	ipRegKeyService  *services.IPRegKeyService
}

func NewAdminHandler() *AdminHandler {
	return &AdminHandler{
		shortLinkService: services.NewShortLinkService(),
		ipRuleService:    services.NewIPRuleService(),
		accessLogService: services.NewAccessLogService(),
		ipRegKeyService:  services.NewIPRegKeyService(),
	}
}

// 登录页面
func (h *AdminHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles(filepath.FromSlash("templates/admin/login.html")))
	tmpl.Execute(w, nil)
}

// 管理首页
func (h *AdminHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	adminID := 1
	stats, err := h.getDashboardStats(adminID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl := template.Must(template.ParseFiles(filepath.FromSlash("templates/admin/dashboard.html")))
	tmpl.Execute(w, stats)
}

// 短链管理页面
func (h *AdminHandler) ShortLinkManage(w http.ResponseWriter, r *http.Request) {
	adminID := 1
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page <= 0 {
		page = 1
	}
	links, total, err := h.shortLinkService.GetList(adminID, page, 10)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := map[string]interface{}{"links": links, "total": total, "page": page}
	tmpl := template.Must(template.ParseFiles(filepath.FromSlash("templates/admin/shortlinks.html")))
	tmpl.Execute(w, data)
}

// IP规则管理页面
func (h *AdminHandler) IPRuleManage(w http.ResponseWriter, r *http.Request) {
	ruleType := r.URL.Query().Get("type")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page <= 0 {
		page = 1
	}
	rules, total, err := h.ipRuleService.GetList(ruleType, page, 10)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := map[string]interface{}{"rules": rules, "total": total, "page": page, "type": ruleType}
	tmpl := template.Must(template.ParseFiles(filepath.FromSlash("templates/admin/iprules.html")))
	tmpl.Execute(w, data)
}

// IP防红Key管理页面
func (h *AdminHandler) IPRegKeyManage(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page <= 0 {
		page = 1
	}
	keys, total, err := h.ipRegKeyService.GetList(page, 10)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := map[string]interface{}{"keys": keys, "total": total, "page": page}
	tmpl := template.Must(template.ParseFiles(filepath.FromSlash("templates/admin/ipregkeys.html")))
	tmpl.Execute(w, data)
}

// 访问日志管理页面
func (h *AdminHandler) LogsPage(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles(filepath.FromSlash("templates/admin/logs.html")))
	tmpl.Execute(w, nil)
}

// 获取仪表板统计数据（保持不变）
func (h *AdminHandler) getDashboardStats(adminID int) (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	var totalLinks int
	links, _, err := h.shortLinkService.GetList(adminID, 1, 1)
	if err != nil {
		return nil, err
	}
	if len(links) > 0 {
		totalLinks = 100
	}
	stats["total_links"] = totalLinks
	stats["today_visits"] = 0
	stats["total_clicks"] = 0
	stats["active_links"] = 0
	return stats, nil
}
