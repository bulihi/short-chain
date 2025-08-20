package handlers

import (
	"encoding/json"
	"html/template"
	"log"
	"net"
	"net/http"
	"path/filepath"
	"short-chain/models"
	"short-chain/services"
	"strconv"
	"strings"
)

type ShortLinkHandler struct {
	shortLinkService *services.ShortLinkService
	ipRuleService    *services.IPRuleService
	uaService        *services.UserAgentService
	accessLogService *services.AccessLogService
}

func NewShortLinkHandler() *ShortLinkHandler {
	return &ShortLinkHandler{
		shortLinkService: services.NewShortLinkService(),
		ipRuleService:    services.NewIPRuleService(),
		uaService:        services.NewUserAgentService(),
		accessLogService: services.NewAccessLogService(),
	}
}

// 构建remark: {"reason":"...","ipregistry_raw":{...}}
func buildRemark(reason string, ipregistryJSON string) string {
	obj := map[string]any{"reason": reason}
	if ipregistryJSON != "" {
		var raw json.RawMessage = json.RawMessage(ipregistryJSON)
		obj["ipregistry_raw"] = &raw
	}
	b, err := json.Marshal(obj)
	if err != nil {
		return reason
	}
	return string(b)
}

// Redirect 访问短链
func (h *ShortLinkHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" {
		http.NotFound(w, r)
		return
	}

	link, err := h.shortLinkService.GetByShortCode(path)
	if err != nil {
		log.Println(err)
		http.NotFound(w, r)
		return
	}

	clientIP := h.getClientIP(r)
	userAgent := r.UserAgent()
	referer := r.Referer()

	// IP规则拦截
	ipAllowed, info := h.ipRuleService.IsIPAllowed(clientIP)

	if ipAllowed && info == "ipwhite" {
		// 正常跳转
		redirectURL := h.shortLinkService.GetRoundRobinURL(link)
		h.shortLinkService.IncrementClicks(link.ID)
		remark := buildRemark("success", "")
		h.accessLogService.LogAccessWithRemark(link.ID, clientIP, userAgent, referer, redirectURL, "success", remark)
		http.Redirect(w, r, redirectURL, http.StatusMovedPermanently)
	} else {
		if !ipAllowed {
			remark := buildRemark("ip_blacklist", clientIP)
			h.accessLogService.LogAccessWithRemark(link.ID, clientIP, userAgent, referer, "", "blocked", remark)
			if link.FallbackURL != "" {
				http.Redirect(w, r, link.FallbackURL, http.StatusMovedPermanently)
			} else {
				h.showBlockedPage(w, r)
			}
			return
		}

		// UA拦截
		if !h.uaService.IsNormalUser(userAgent) {
			remark := buildRemark("ua_bot", userAgent)
			h.accessLogService.LogAccessWithRemark(link.ID, clientIP, userAgent, referer, "", "bot", remark)
			if link.FallbackURL != "" {
				http.Redirect(w, r, link.FallbackURL, http.StatusMovedPermanently)
			} else {
				h.showBlockedPage(w, r)
			}
			return
		}
		// ipregistry 审查
		ipLookup := services.NewIPLookupService()
		lookupBody, _, _, lookupErr := ipLookup.Lookup(clientIP)
		if lookupErr != nil {
			log.Println("ipregistry lookup error:", lookupErr)
		}
		securityChecks := map[string]bool{
			"IsAttacker":      lookupBody.Security.IsAttacker,
			"IsAbuser":        lookupBody.Security.IsAbuser,
			"IsBogon":         lookupBody.Security.IsBogon,
			"IsCloudProvider": lookupBody.Security.IsCloudProvider,
			"IsProxy":         lookupBody.Security.IsProxy,
			"IsRelay":         lookupBody.Security.IsRelay,
			"IsTor":           lookupBody.Security.IsTor,
			"IsTorExit":       lookupBody.Security.IsTorExit,
			"IsVPN":           lookupBody.Security.IsVPN,
		}

		for checkType, isBlocked := range securityChecks {
			if isBlocked {
				remark := buildRemark(checkType, clientIP)
				h.accessLogService.LogAccessWithRemark(link.ID, clientIP, userAgent, referer, "", "blocked", remark)
				if link.FallbackURL != "" {
					http.Redirect(w, r, link.FallbackURL, http.StatusMovedPermanently)
				} else {
					h.showBlockedPage(w, r)
				}
				return
			}
		}

		// 正常跳转
		redirectURL := h.shortLinkService.GetRoundRobinURL(link)
		h.shortLinkService.IncrementClicks(link.ID)
		remark := buildRemark("success", "")
		h.accessLogService.LogAccessWithRemark(link.ID, clientIP, userAgent, referer, redirectURL, "success", remark)
		http.Redirect(w, r, redirectURL, http.StatusMovedPermanently)
	}

}

// 获取短链列表 (API)
func (h *ShortLinkHandler) GetList(w http.ResponseWriter, r *http.Request) {
	adminID := 1
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page <= 0 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize <= 0 {
		pageSize = 10
	}
	links, total, err := h.shortLinkService.GetList(adminID, page, pageSize)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	response := map[string]interface{}{"data": links, "total": total, "page": page, "size": pageSize}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// 创建短链 (API)
func (h *ShortLinkHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req models.ShortLinkCreate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	adminID := 1
	if err := h.shortLinkService.Create(adminID, &req); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "创建成功"})
}

// 获取短链详情 (API)
func (h *ShortLinkHandler) GetOne(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/shortlinks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	link, err := h.shortLinkService.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(link)
}

// 更新短链 (API)
func (h *ShortLinkHandler) Update(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	idStr := strings.TrimPrefix(r.URL.Path, "/api/shortlinks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	var req models.ShortLinkUpdate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.shortLinkService.Update(id, &req); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "更新成功"})
}

// 删除短链 (API)
func (h *ShortLinkHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	idStr := strings.TrimPrefix(r.URL.Path, "/api/shortlinks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	if err := h.shortLinkService.Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "删除成功"})
}

// 获取客户端IP
func (h *ShortLinkHandler) getClientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return strings.Split(ip, ",")[0]
	}
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	if ip := r.Header.Get("X-Client-IP"); ip != "" {
		return ip
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

// 显示被阻止页面
func (h *ShortLinkHandler) showBlockedPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusForbidden)
	tmpl := template.Must(template.ParseFiles(filepath.Join("templates", "public", "blocked.html")))
	_ = tmpl.Execute(w, nil)
}
