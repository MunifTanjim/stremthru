package config

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/MunifTanjim/stremthru/internal/util"
)

type TunnelType string

const (
	TUNNEL_TYPE_NONE          TunnelType = ""
	TUNNEL_TYPE_AUTO          TunnelType = "a"
	TUNNEL_TYPE_FORCED        TunnelType = "f"
	TUNNEL_TYPE_NEWZ_NZB_GRAB TunnelType = "[newz_nzb_grab]"
)

type TunnelMap struct {
	sync.RWMutex
	data map[string]url.URL
}

func (tm *TunnelMap) HasProxy() bool {
	tm.RLock()
	defer tm.RUnlock()
	for _, proxyUrl := range tm.data {
		if proxyUrl.Host != "" {
			return true
		}
	}
	return false
}

func (tm *TunnelMap) GetDefaultProxyHost() string {
	if proxy := tm.getProxy("*"); proxy != nil && proxy.Host != "" {
		return proxy.Host
	}
	return ""
}

func (tm *TunnelMap) setProxy(hostname string, proxy url.URL) {
	tm.Lock()
	tm.data[hostname] = proxy
	tm.Unlock()
}

func (tm *TunnelMap) getProxy(hostname string) *url.URL {
	tm.RLock()
	hn := hostname
	for {
		if proxy, ok := tm.data[hn]; ok {
			tm.RUnlock()
			if hn != hostname {
				tm.setProxy(hostname, proxy)
			}
			return &proxy
		}

		_, hn, _ = strings.Cut(hn, ".")
		if hn == "" {
			break
		}
	}
	tm.RUnlock()
	return nil
}

// If tunnel is configured for `hostname` use that.
// Otherwise fallback to environment proxy, i.e. `HTTP_PROXY`, `HTTPS_PROXY`, `NO_PROXY`
func (tm *TunnelMap) autoProxy(r *http.Request) (*url.URL, error) {
	proxy := tm.getProxy(r.URL.Hostname())
	if proxy == nil {
		return http.ProxyFromEnvironment(r)
	}
	if proxy.Host == "" {
		return nil, nil
	}
	return proxy, nil
}

// Use the default tunnel, ignore `NO_PROXY`
func (tm *TunnelMap) forcedProxy(r *http.Request) (*url.URL, error) {
	if proxy := tm.getProxy(r.URL.Hostname()); proxy != nil && proxy.Host != "" {
		return proxy, nil
	}
	if proxy := tm.getProxy("*"); proxy != nil && proxy.Host != "" {
		return proxy, nil
	}
	return nil, nil
}

func (tm *TunnelMap) newzNzbGrabProxy(r *http.Request) (*url.URL, error) {
	if proxy := tm.getProxy(r.URL.Hostname()); proxy != nil {
		if proxy.Host == "" {
			return nil, nil
		}
		return proxy, nil
	}
	if proxy := tm.getProxy(string(TUNNEL_TYPE_NEWZ_NZB_GRAB)); proxy != nil {
		if proxy.Host == "" {
			return nil, nil
		}
		return proxy, nil
	}
	return nil, nil
}

func (tm *TunnelMap) GetProxy(tunnelType TunnelType) func(req *http.Request) (*url.URL, error) {
	switch tunnelType {
	case TUNNEL_TYPE_AUTO:
		return tm.autoProxy
	case TUNNEL_TYPE_FORCED:
		return tm.forcedProxy
	case TUNNEL_TYPE_NONE:
		return nil
	case TUNNEL_TYPE_NEWZ_NZB_GRAB:
		return tm.newzNzbGrabProxy
	default:
		panic("invalid tunnel type")
	}
}

func parseTunnel(httpProxy, httpsProxy, tunnel string) *TunnelMap {
	tunnelData := make(map[string]url.URL)

	defaultProxy := &url.URL{}

	if value := httpProxy; len(value) > 0 {
		if err := os.Setenv("HTTP_PROXY", value); err != nil {
			log.Fatal("failed to set http_proxy")
		}
		if err := os.Setenv("HTTPS_PROXY", value); err != nil {
			log.Fatal("failed to set https_proxy")
		}
		if u, err := url.Parse(value); err == nil {
			defaultProxy = u
		}
	}

	// deprecated
	if value := httpsProxy; len(value) > 0 {
		if err := os.Setenv("HTTPS_PROXY", value); err != nil {
			log.Fatal("failed to set https_proxy")
		}
		if defaultProxy.Host == "" {
			if u, err := url.Parse(value); err == nil {
				defaultProxy = u
			}
		}
	}

	tunnelData["*"] = *defaultProxy

	tunnelList := strings.FieldsFunc(tunnel, func(c rune) bool {
		return c == ','
	})

	for _, tunnel := range tunnelList {
		if hostname, proxy, ok := strings.Cut(tunnel, ":"); ok {
			if hostname == "*" {
				if proxy == "false" {
					if err := os.Setenv("NO_PROXY", "*"); err != nil {
						log.Fatal("failed to set no_proxy")
					}
				} else if proxy == "true" {
					if err := os.Unsetenv("NO_PROXY"); err != nil {
						log.Fatal("failed to unset no_proxy")
					}
				}
				continue
			}

			switch proxy {
			case "false":
				tunnelData[hostname] = url.URL{}
			case "true":
				tunnelData[hostname] = *defaultProxy
			default:
				if u, err := url.Parse(proxy); err == nil {
					tunnelData[hostname] = *u
				}
			}
		}
	}

	return &TunnelMap{data: tunnelData}
}

var Tunnel = func() *TunnelMap {
	httpProxy := getEnv("STREMTHRU_HTTP_PROXY")
	// deprecated
	httpsProxy := getEnv("STREMTHRU_HTTPS_PROXY")
	if httpsProxy == "" {
		httpsProxy = httpProxy
	}
	tunnel := getEnv("STREMTHRU_TUNNEL")
	return parseTunnel(httpProxy, httpsProxy, tunnel)
}()

type StoreTunnelConfig struct {
	api    bool
	stream bool
}

type StoreTunnelConfigMap map[string]StoreTunnelConfig

func (stc StoreTunnelConfigMap) IsEnabledForAPI(name string) bool {
	if c, ok := stc[name]; ok {
		return c.api
	}
	if name != "*" {
		return stc.IsEnabledForAPI("*")
	}
	return true
}

func (stc StoreTunnelConfigMap) GetTypeForAPI(name string) TunnelType {
	enabled := stc.IsEnabledForAPI(name)
	if enabled {
		return TUNNEL_TYPE_FORCED
	}
	return TUNNEL_TYPE_NONE
}

func (stc StoreTunnelConfigMap) isEnabledForStream(name string) bool {
	if c, ok := stc[name]; ok {
		return c.stream
	}
	if name != "*" {
		return stc.isEnabledForStream("*")
	}
	return true
}

func (stc StoreTunnelConfigMap) GetTypeForStream(name string) TunnelType {
	enabled := stc.isEnabledForStream(name)
	if enabled {
		return TUNNEL_TYPE_FORCED
	}
	return TUNNEL_TYPE_NONE
}

func parseStoreTunnel(storeTunnel string, tunnelMap *TunnelMap) StoreTunnelConfigMap {
	storeTunnelList := strings.FieldsFunc(storeTunnel, func(c rune) bool {
		return c == ','
	})

	contentHostnameByStore := map[string][]string{
		"alldebrid":  {"debrid.it"},
		"debridlink": {"debrid.link"},
		"premiumize": {"energycdn.com"},
		"realdebrid": {"download.real-debrid.com"},
		"torbox":     {"tb-cdn.cx", "tb-cdn.earth", "tb-cdn.io", "tb-cdn.pw", "tb-cdn.st"},
	}

	defaultProxy := tunnelMap.data["*"]

	storeTunnelMap := make(StoreTunnelConfigMap)
	for _, storeTunnel := range storeTunnelList {
		if store, tunnel, ok := strings.Cut(storeTunnel, ":"); ok {
			storeTunnelMap[store] = StoreTunnelConfig{
				api:    tunnel == "true" || tunnel == "api",
				stream: tunnel == "true",
			}

			switch store {
			case "*":
				for _, hostnames := range contentHostnameByStore {
					for _, hostname := range hostnames {
						if _, exists := tunnelMap.data[hostname]; !exists {
							if tunnel == "true" {
								tunnelMap.data[hostname] = defaultProxy
							} else {
								tunnelMap.data[hostname] = url.URL{}
							}
						}
					}
				}
			default:
				if hostnames, ok := contentHostnameByStore[store]; ok {
					for _, hostname := range hostnames {
						if tunnel == "true" {
							tunnelMap.data[hostname] = defaultProxy
						} else {
							tunnelMap.data[hostname] = url.URL{}
						}
					}
				}
			}
		}
	}

	return storeTunnelMap
}

var StoreTunnel = func() StoreTunnelConfigMap {
	return parseStoreTunnel(getEnv("STREMTHRU_STORE_TUNNEL"), Tunnel)
}()

// has auto proxy
var DefaultHTTPTransport = func() *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = Tunnel.GetProxy(TUNNEL_TYPE_AUTO)
	transport.MaxIdleConnsPerHost = 16
	transport.IdleConnTimeout = 60 * time.Second
	return transport
}()

var DefaultHTTPClient = func() *http.Client {
	transport := DefaultHTTPTransport.Clone()
	return &http.Client{
		Transport: transport,
		Timeout:   90 * time.Second,
	}
}()

func GetHTTPClient(tunnelType TunnelType) *http.Client {
	transport := DefaultHTTPTransport.Clone()
	transport.Proxy = Tunnel.GetProxy(tunnelType)
	return &http.Client{
		Transport: transport,
		Timeout:   90 * time.Second,
	}
}

func GetHTTPClientWithProxy(proxyUrl *url.URL) *http.Client {
	transport := DefaultHTTPTransport.Clone()
	transport.Proxy = func(r *http.Request) (*url.URL, error) {
		return proxyUrl, nil
	}
	return &http.Client{
		Transport: transport,
		Timeout:   90 * time.Second,
	}
}

type IPResolver struct {
	machineIP  string
	machineIPM sync.Mutex

	checkers           []string
	proxyIpByHostname  map[string]string
	proxyIpByProxyHost map[string]string
	proxyIpMapStaleAt  time.Time
	m                  sync.Mutex
}

var validIPCheckers = func() *util.Set[string] {
	checkers := util.NewSet[string]()
	checkers.Add("api.ipify.org")
	checkers.Add("akamai")
	checkers.Add("amazon")
	checkers.Add("aws")
	checkers.Add("icanhazip.com")
	checkers.Add("ifconfig.co")
	checkers.Add("ifconfig.io")
	checkers.Add("ifconfig.me")
	return checkers
}()

func (ipr *IPResolver) validate() {
	for _, checker := range ipr.checkers {
		if !validIPCheckers.Has(checker) {
			log.Fatalf("invalid ip checker: %s", checker)
		}
	}
}

// ipCheckerMaxBody allows one IPv6 literal plus whitespace.
const ipCheckerMaxBody = 64

func (ipr *IPResolver) getIpFrom(client *http.Client, checker string) (string, error) {
	var checkUrl string
	switch checker {
	case "api.ipify.org":
		checkUrl = "https://api.ipify.org"
	case "akamai":
		checkUrl = "https://whatismyip.akamai.com"
	case "amazon", "aws":
		checkUrl = "https://checkip.amazonaws.com"
	case "icanhazip.com":
		checkUrl = "https://icanhazip.com"
	case "ifconfig.co":
		checkUrl = "https://ifconfig.co/ip"
	case "ifconfig.io":
		checkUrl = "https://ifconfig.io/ip"
	case "ifconfig.me":
		checkUrl = "https://ifconfig.me/ip"
	default:
		return "", errors.New("invalid ip checker: " + checker)
	}
	req, err := http.NewRequest(http.MethodGet, checkUrl, nil)
	if err != nil {
		return "", err
	}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d from ip checker: %s", res.StatusCode, checker)
	}
	// Read one extra byte to detect truncation.
	body, err := io.ReadAll(io.LimitReader(res.Body, ipCheckerMaxBody+1))
	if err != nil {
		return "", err
	}
	if len(body) > ipCheckerMaxBody {
		return "", errors.New("oversized response from ip checker: " + checker)
	}
	ip := net.ParseIP(strings.TrimSpace(string(body)))
	if ip == nil {
		return "", errors.New("invalid address from ip checker: " + checker)
	}
	return ip.String(), nil
}

func (ipr *IPResolver) GetIP(client *http.Client) (string, error) {
	errs := []error{}
	for _, checker := range ipr.checkers {
		ip, err := ipr.getIpFrom(client, checker)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		return ip, nil
	}
	if len(errs) > 0 {
		return "", errors.Join(errs...)
	}
	return "", errors.New("no ip checker configured")
}

func (ipr *IPResolver) GetMachineIP() string {
	ipr.machineIPM.Lock()
	defer ipr.machineIPM.Unlock()
	if ipr.machineIP == "" {
		client := GetHTTPClient(TUNNEL_TYPE_NONE)
		client.Timeout = 30 * time.Second
		ip, err := ipr.GetIP(client)
		if err != nil {
			log.Panicf("Failed to detect Machine IP: %v\n", err)
		}
		ipr.machineIP = ip
	}
	return ipr.machineIP
}

func (ipr *IPResolver) GetTunnelIP() (string, error) {
	client := GetHTTPClient(TUNNEL_TYPE_FORCED)
	client.Timeout = 30 * time.Second
	ip, err := ipr.GetIP(client)
	if err != nil {
		return "", err
	}
	return ip, nil
}

// resolveTunnelIPMap returns the maps it holds under the lock, so the maps
// always match the returned error.
func (ipr *IPResolver) resolveTunnelIPMap() (byHostname, byProxyHost map[string]string, err error) {
	ipr.m.Lock()
	defer ipr.m.Unlock()

	if !ipr.proxyIpMapStaleAt.Before(time.Now()) {
		return ipr.proxyIpByHostname, ipr.proxyIpByProxyHost, nil
	}

	Tunnel.RLock()
	tunnelSnapshot := make(map[string]url.URL, len(Tunnel.data))
	for k, v := range Tunnel.data {
		tunnelSnapshot[k] = v
	}
	Tunnel.RUnlock()

	proxyIpByProxyHost := map[string]string{}
	proxyIpByHostname := map[string]string{}
	errs := []error{}

	for hostname, u := range tunnelSnapshot {
		if ip, ok := proxyIpByProxyHost[u.Host]; ok {
			proxyIpByHostname[hostname] = ip
			continue
		}
		var ip string
		if u.Host == "" {
			ip = ipr.GetMachineIP()
		} else {
			client := GetHTTPClientWithProxy(&u)
			client.Timeout = 30 * time.Second
			if proxyIp, err := ipr.GetIP(client); err == nil {
				ip = proxyIp
			} else {
				errs = append(errs, err)
			}
		}
		proxyIpByHostname[hostname] = ip
		proxyIpByProxyHost[u.Host] = ip
	}

	delete(proxyIpByProxyHost, "")

	ipr.proxyIpByHostname = proxyIpByHostname
	ipr.proxyIpByProxyHost = proxyIpByProxyHost
	ipr.proxyIpMapStaleAt = time.Now().Add(30 * time.Minute)

	return proxyIpByHostname, proxyIpByProxyHost, errors.Join(errs...)
}

func (ipr *IPResolver) GetTunnelIPByProxyHost() (map[string]string, error) {
	_, byProxyHost, err := ipr.resolveTunnelIPMap()
	return byProxyHost, err
}

func (ipr *IPResolver) GetTunnelIPByHostname() (map[string]string, error) {
	byHostname, _, err := ipr.resolveTunnelIPMap()
	return byHostname, err
}

var IP = func() *IPResolver {
	ip := &IPResolver{
		checkers: strings.Split(getEnv("STREMTHRU_IP_CHECKER"), ","),
	}
	ip.validate()

	if Tunnel.HasProxy() {
		defaultProxyHost := Tunnel.GetDefaultProxyHost()
		ipMap, err := ip.GetTunnelIPByProxyHost()
		if err != nil {
			if defaultProxyHost != "" && ipMap[defaultProxyHost] == "" {
				log.Panicf("Failed to resolve Tunnel IP Map: %v\n", err)
			} else {
				log.Printf("Failed to resolve Tunnel IP Map: %v\n\n", err)
			}
		}
	}

	return ip
}()
