package main

import (
	"log"
	"net/http"
	"short-chain/config"
	"short-chain/database"
	"short-chain/handlers"

	"github.com/gorilla/mux"
)

func main() {
	// 加载配置
	cfg := config.LoadConfig()
	log.Printf("配置加载完成: %+v", cfg)

	// 初始化数据库
	if err := database.InitDB(cfg); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer database.CloseDB()

	// 创建路由器
	router := mux.NewRouter()

	// 创建处理器
	shortLinkHandler := handlers.NewShortLinkHandler()
	adminHandler := handlers.NewAdminHandler()
	ipRuleHandler := handlers.NewIPRuleHandler()
	ipKeyHandler := handlers.NewIPRegKeyHandler()
	logHandler := handlers.NewLogHandler()

	// 短链访问路由 (根路径)
	router.HandleFunc("/{shortCode}", shortLinkHandler.Redirect).Methods("GET")

	// 管理界面路由
	router.HandleFunc("/admin/login", adminHandler.LoginPage).Methods("GET")
	router.HandleFunc("/admin/dashboard", adminHandler.Dashboard).Methods("GET")
	router.HandleFunc("/admin/shortlinks", adminHandler.ShortLinkManage).Methods("GET")
	router.HandleFunc("/admin/iprules", adminHandler.IPRuleManage).Methods("GET")
	router.HandleFunc("/admin/logs", adminHandler.LogsPage).Methods("GET")
	router.HandleFunc("/admin/ipregkeys", adminHandler.IPRegKeyManage).Methods("GET")

	// API路由 - 短链
	router.HandleFunc("/api/shortlinks", shortLinkHandler.GetList).Methods("GET")
	router.HandleFunc("/api/shortlinks", shortLinkHandler.Create).Methods("POST")
	router.HandleFunc("/api/shortlinks/{id}", shortLinkHandler.GetOne).Methods("GET")
	router.HandleFunc("/api/shortlinks/{id}", shortLinkHandler.Update).Methods("PUT")
	router.HandleFunc("/api/shortlinks/{id}", shortLinkHandler.Delete).Methods("DELETE")

	// API路由 - IP规则
	router.HandleFunc("/api/iprules", ipRuleHandler.List).Methods("GET")
	// API路由 - 访问日志
	router.HandleFunc("/api/logs", logHandler.List).Methods("GET")
	router.HandleFunc("/api/logs/stats", logHandler.Stats).Methods("GET")
	router.HandleFunc("/api/iprules", ipRuleHandler.Create).Methods("POST")
	router.HandleFunc("/api/iprules", ipRuleHandler.Update).Methods("PUT")
	router.HandleFunc("/api/iprules", ipRuleHandler.Delete).Methods("DELETE")

	// API路由 - 防红API Key（仅key可在此增删改，status/credits 走外部接口）
	router.HandleFunc("/api/ipregkeys", ipKeyHandler.List).Methods("GET")
	router.HandleFunc("/api/ipregkeys", ipKeyHandler.Create).Methods("POST")
	router.HandleFunc("/api/ipregkeys", ipKeyHandler.Update).Methods("PUT")
	router.HandleFunc("/api/ipregkeys", ipKeyHandler.Delete).Methods("DELETE")
	router.HandleFunc("/api/ipregkeys/meta", ipKeyHandler.UpdateMeta).Methods("PUT")

	// 静态文件服务
	router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// 首页
	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/admin/login", http.StatusMovedPermanently)
	}).Methods("GET")

	// 启动服务器
	log.Printf("服务器启动在端口 %s", cfg.ServerPort)
	log.Printf("管理界面: http://localhost%s/admin/login", cfg.ServerPort)

	if err := http.ListenAndServe(cfg.ServerPort, router); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
