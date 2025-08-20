package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type IPLookupService struct {
	keyService *IPRegKeyService
}

type Flag struct {
	Emoji        string `json:"emoji"`
	EmojiUnicode string `json:"emoji_unicode"`
	Emojitwo     string `json:"emojitwo"`
	Noto         string `json:"noto"`
	Twemoji      string `json:"twemoji"`
	Wikimedia    string `json:"wikimedia"`
}

type Country struct {
	Area              float64    `json:"area"`
	Borders           []string   `json:"borders"`
	CallingCode       string     `json:"calling_code"`
	Capital           string     `json:"capital"`
	Code              string     `json:"code"`
	Name              string     `json:"name"`
	Population        int        `json:"population"`
	PopulationDensity float64    `json:"population_density"`
	Flag              Flag       `json:"flag"`
	Languages         []Language `json:"languages"`
	Tld               string     `json:"tld"`
}

type Language struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Native string `json:"native"`
}

type Location struct {
	Continent struct{ Code, Name string } `json:"continent"`
	Country   Country                     `json:"country"`
	Region    struct{ Code, Name string } `json:"region"`
	City      string                      `json:"city"`
	Postal    string                      `json:"postal"`
	Latitude  float64                     `json:"latitude"`
	Longitude float64                     `json:"longitude"`
	Language  Language                    `json:"language"`
	InEU      bool                        `json:"in_eu"`
}

type Company struct {
	Domain string `json:"domain"`
	Name   string `json:"name"`
	Type   string `json:"type"`
}

type Connection struct {
	Asn          int    `json:"asn"`
	Domain       string `json:"domain"`
	Organization string `json:"organization"`
	Route        string `json:"route"`
	Type         string `json:"type"`
}

type Currency struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	NameNative   string `json:"name_native"`
	Plural       string `json:"plural"`
	PluralNative string `json:"plural_native"`
	Symbol       string `json:"symbol"`
	SymbolNative string `json:"symbol_native"`
	Format       struct {
		DecimalSeparator, GroupSeparator string
		Negative, Positive               struct{ Prefix, Suffix string }
	} `json:"format"`
}

type Security struct {
	IsAbuser        bool `json:"is_abuser"`
	IsAttacker      bool `json:"is_attacker"`
	IsBogon         bool `json:"is_bogon"`
	IsCloudProvider bool `json:"is_cloud_provider"`
	IsProxy         bool `json:"is_proxy"`
	IsRelay         bool `json:"is_relay"`
	IsTor           bool `json:"is_tor"`
	IsTorExit       bool `json:"is_tor_exit"`
	IsVPN           bool `json:"is_vpn"`
	IsAnonymous     bool `json:"is_anonymous"`
	IsThreat        bool `json:"is_threat"`
}

type TimeZone struct {
	ID               string `json:"id"`
	Abbreviation     string `json:"abbreviation"`
	CurrentTime      string `json:"current_time"`
	Name             string `json:"name"`
	Offset           int    `json:"offset"`
	InDaylightSaving bool   `json:"in_daylight_saving"`
}

type IPLookupResponse struct {
	IP       string  `json:"ip"`
	Type     string  `json:"type"`
	Hostname *string `json:"hostname"`
	Carrier  struct {
		Name *string `json:"name"`
	} `json:"carrier"`
	Company    Company    `json:"company"`
	Connection Connection `json:"connection"`
	Currency   Currency   `json:"currency"`
	Location   Location   `json:"location"`
	Security   Security   `json:"security"`
	TimeZone   TimeZone   `json:"time_zone"`
}

func NewIPLookupService() *IPLookupService {
	return &IPLookupService{keyService: NewIPRegKeyService()}
}

// 查询IP并返回 (body, credits, error)
func (s *IPLookupService) Lookup(ip string) (IPLookupResponse, string, int, error) {
	key, err := s.keyService.GetUsableKey()
	if err != nil {
		return IPLookupResponse{}, "", 0, err
	}

	// 使用传入的ip地址
	if key == nil || key.Key == "" {
		return IPLookupResponse{}, "", 0, fmt.Errorf("无可用ipregistry key")
	}
	url := fmt.Sprintf("https://api.ipregistry.co/%s?key=%s", ip, key.Key)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return IPLookupResponse{}, "", 0, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return IPLookupResponse{}, "", 0, err
	}
	defer resp.Body.Close()

	b, _ := io.ReadAll(resp.Body)

	credits := 0
	if v := resp.Header.Get("ipregistry-credits-remaining"); v != "" {
		fmt.Sscanf(v, "%d", &credits)
	}

	// 更新积分与状态
	_ = s.keyService.SaveCreditsAndMaybeDisable(key.ID, credits)
	var ipResponse IPLookupResponse
	if err := json.Unmarshal(b, &ipResponse); err != nil {
		return IPLookupResponse{}, "", 0, fmt.Errorf("JSON解析失败: %v", err)
	}

	// 返回 IP 信息、原始 IP 地址、积分
	return ipResponse, ip, credits, nil
}
