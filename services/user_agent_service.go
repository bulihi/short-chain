package services

import (
	"regexp"
	"strings"
)

type UserAgentService struct{}

func NewUserAgentService() *UserAgentService {
	return &UserAgentService{}
}

// 检查是否为正常用户
func (s *UserAgentService) IsNormalUser(userAgent string) bool {
	if userAgent == "" {
		return false
	}

	userAgent = strings.ToLower(userAgent)

	if s.isBot(userAgent) {
		return false
	}

	return s.isNormalBrowser(userAgent)
}

// 检查是否为爬虫或机器人
func (s *UserAgentService) isBot(userAgent string) bool {
	botPatterns := []string{
		"bot", "crawler", "spider", "scraper", "scraper",
		"python", "curl", "wget", "http", "java",
		"go-http", "okhttp", "apache", "nginx",
		"semrush", "ahrefs",
		"googlebot", "bingbot", "baiduspider", "yandex",
		"facebook", "twitter", "linkedin", "instagram",
		"whatsapp", "telegram", "discord", "slack",
		"postman", "insomnia", "thunder", "fiddler",
		"burp", "zap", "nikto", "nmap",
		"masscan", "sqlmap", "nuclei", "gobuster",
		"dirb", "dirbuster",
		"tcpdump", "tshark",
	}

	for _, pattern := range botPatterns {
		if strings.Contains(userAgent, pattern) {
			return true
		}
	}

	// 检查常见的爬虫标识
	botRegexes := []*regexp.Regexp{
		regexp.MustCompile(`(?i)bot`),
		regexp.MustCompile(`(?i)crawler`),
		regexp.MustCompile(`(?i)spider`),
		regexp.MustCompile(`(?i)scraper`),
		regexp.MustCompile(`(?i)python`),
		regexp.MustCompile(`(?i)curl`),
		regexp.MustCompile(`(?i)wget`),
		regexp.MustCompile(`(?i)http`),
		regexp.MustCompile(`(?i)java`),
		regexp.MustCompile(`(?i)go-http`),
		regexp.MustCompile(`(?i)okhttp`),
		regexp.MustCompile(`(?i)apache`),
		regexp.MustCompile(`(?i)nginx`),
		regexp.MustCompile(`(?i)semrush`),
		regexp.MustCompile(`(?i)ahrefs`),
		regexp.MustCompile(`(?i)googlebot`),
		regexp.MustCompile(`(?i)bingbot`),
		regexp.MustCompile(`(?i)baiduspider`),
		regexp.MustCompile(`(?i)yandex`),
		regexp.MustCompile(`(?i)facebook`),
		regexp.MustCompile(`(?i)twitter`),
		regexp.MustCompile(`(?i)linkedin`),
		regexp.MustCompile(`(?i)instagram`),
		regexp.MustCompile(`(?i)whatsapp`),
		regexp.MustCompile(`(?i)telegram`),
		regexp.MustCompile(`(?i)discord`),
		regexp.MustCompile(`(?i)slack`),
		regexp.MustCompile(`(?i)postman`),
		regexp.MustCompile(`(?i)insomnia`),
		regexp.MustCompile(`(?i)thunder`),
		regexp.MustCompile(`(?i)fiddler`),
		regexp.MustCompile(`(?i)burp`),
		regexp.MustCompile(`(?i)zap`),
		regexp.MustCompile(`(?i)nikto`),
		regexp.MustCompile(`(?i)nmap`),
		regexp.MustCompile(`(?i)masscan`),
		regexp.MustCompile(`(?i)sqlmap`),
		regexp.MustCompile(`(?i)nuclei`),
		regexp.MustCompile(`(?i)gobuster`),
		regexp.MustCompile(`(?i)dirb`),
		regexp.MustCompile(`(?i)dirbuster`),
		regexp.MustCompile(`(?i)wfuzz`),
		regexp.MustCompile(`(?i)ffuf`),
		regexp.MustCompile(`(?i)hydra`),
		regexp.MustCompile(`(?i)medusa`),
		regexp.MustCompile(`(?i)ncrack`),
		regexp.MustCompile(`(?i)hashcat`),
		regexp.MustCompile(`(?i)aircrack`),
		regexp.MustCompile(`(?i)kismet`),
		regexp.MustCompile(`(?i)wireshark`),
		regexp.MustCompile(`(?i)tcpdump`),
		regexp.MustCompile(`(?i)tshark`),
		regexp.MustCompile(`(?i)nethogs`),
	}

	for _, regex := range botRegexes {
		if regex.MatchString(userAgent) {
			return true
		}
	}

	return false
}

// 检查是否为正常浏览器
func (s *UserAgentService) isNormalBrowser(userAgent string) bool {
	browserPatterns := []string{
		"mozilla", "chrome", "safari", "firefox", "edge",
		"opera", "ie", "internet explorer", "msie",
		"webkit", "gecko", "trident", "blink",
		"android", "ios", "iphone", "ipad",
		"windows", "mac", "linux", "ubuntu",
		"debian", "centos", "redhat", "fedora",
		"arch", "gentoo", "slackware", "suse",
		"freebsd", "openbsd", "netbsd", "dragonfly",
		"haiku", "reactos", "kolibrios", "menuet",
		"reactos", "kolibrios", "menuet", "reactos",
		"kolibrios", "menuet", "reactos", "kolibrios",
	}

	for _, pattern := range browserPatterns {
		if strings.Contains(userAgent, pattern) {
			return true
		}
	}

	return false
}

// 获取用户代理类型
func (s *UserAgentService) GetUserAgentType(userAgent string) string {
	if userAgent == "" {
		return "unknown"
	}

	if s.isBot(userAgent) {
		return "bot"
	}

	if s.isNormalBrowser(userAgent) {
		return "browser"
	}

	return "unknown"
}
