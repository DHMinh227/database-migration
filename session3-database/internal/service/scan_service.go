package service

import (
	"crypto/tls"
	"fmt"
	"io"
	"mini-asm/internal/model"
	"mini-asm/internal/storage"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type ScanService struct {
	assetStorage storage.Storage
	scanStorage  storage.ScanStorage
	commonPorts  []int
}

func NewScanService(assetStorage storage.Storage, scanStorage storage.ScanStorage) *ScanService {
	return &ScanService{
		assetStorage: assetStorage,
		scanStorage:  scanStorage,
		commonPorts:  []int{22, 80, 443, 5432, 8080, 3000, 5173},
	}
}

func (s *ScanService) StartScan(assetID, scanType string) (*model.ScanJob, error) {
	if assetID == "" {
		return nil, model.ErrInvalidInput
	}
	if !model.IsValidScanType(scanType) {
		return nil, model.ErrInvalidScanType
	}

	asset, err := s.assetStorage.GetByID(assetID)
	if err != nil {
		return nil, err
	}
	if err := validateScanForAsset(asset, scanType); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	job := &model.ScanJob{
		ID:        uuid.New().String(),
		AssetID:   asset.ID,
		ScanType:  scanType,
		Status:    model.ScanStatusPending,
		StartedAt: now,
		Error:     "",
		Results:   0,
		CreatedAt: now,
	}

	if err := s.scanStorage.CreateScanJob(job); err != nil {
		return nil, err
	}

	go s.runScan(asset, job)
	return job, nil
}

func (s *ScanService) GetScanJob(id string) (*model.ScanJob, error) {
	if id == "" {
		return nil, model.ErrInvalidInput
	}
	return s.scanStorage.GetScanJob(id)
}

func (s *ScanService) GetScanResults(jobID string) (*model.ScanJob, []*model.ScanResult, error) {
	if jobID == "" {
		return nil, nil, model.ErrInvalidInput
	}

	job, err := s.scanStorage.GetScanJob(jobID)
	if err != nil {
		return nil, nil, err
	}

	results, err := s.scanStorage.ListScanResults(jobID)
	if err != nil {
		return nil, nil, err
	}

	return job, results, nil
}

func (s *ScanService) ListScansByAsset(assetID string) ([]*model.ScanJob, error) {
	if assetID == "" {
		return nil, model.ErrInvalidInput
	}
	return s.scanStorage.ListScanJobsByAsset(assetID)
}

func (s *ScanService) ListResultsByAsset(assetID string) ([]*model.ScanResult, error) {
	if assetID == "" {
		return nil, model.ErrInvalidInput
	}
	return s.scanStorage.ListScanResultsByAsset(assetID)
}

func (s *ScanService) runScan(asset *model.Asset, job *model.ScanJob) {
	job.Status = model.ScanStatusRunning
	_ = s.scanStorage.UpdateScanJob(job)

	payloads, err := s.executeScan(asset, job.ScanType)
	createdResults := 0
	for _, payload := range payloads {
		result := &model.ScanResult{
			ID:        uuid.New().String(),
			JobID:     job.ID,
			ScanType:  job.ScanType,
			Data:      payload,
			CreatedAt: time.Now().UTC(),
		}
		if resultErr := s.scanStorage.CreateScanResult(result); resultErr != nil && err == nil {
			err = resultErr
		} else if resultErr == nil {
			createdResults++
		}
	}

	endedAt := time.Now().UTC()
	job.EndedAt = &endedAt
	job.Results = createdResults
	if err != nil {
		job.Error = err.Error()
		if createdResults > 0 {
			job.Status = model.ScanStatusPartial
		} else {
			job.Status = model.ScanStatusFailed
		}
	} else {
		job.Error = ""
		job.Status = model.ScanStatusCompleted
	}

	_ = s.scanStorage.UpdateScanJob(job)
}

func (s *ScanService) executeScan(asset *model.Asset, scanType string) ([]map[string]interface{}, error) {
	switch scanType {
	case model.ScanTypeIP:
		return s.scanIP(asset)
	case model.ScanTypePort:
		return s.scanPorts(asset)
	case model.ScanTypeSSL:
		return s.scanSSL(asset)
	case model.ScanTypeTech:
		return s.scanTech(asset)
	default:
		return nil, model.ErrInvalidScanType
	}
}

func (s *ScanService) scanIP(asset *model.Asset) ([]map[string]interface{}, error) {
	host := normalizeHost(asset.Name)
	ip, err := resolveIP(host)
	if err != nil {
		return nil, err
	}

	reverseDNS := ""
	if names, lookupErr := net.LookupAddr(ip.String()); lookupErr == nil && len(names) > 0 {
		reverseDNS = strings.TrimSuffix(names[0], ".")
	}

	networkLabel := "Public Internet"
	countryCode := "UNKNOWN"
	if ip.IsPrivate() || ip.IsLoopback() {
		networkLabel = "Private or Loopback Network"
		countryCode = "PRIVATE"
	}

	return []map[string]interface{}{
		{
			"ip_address": ip.String(),
			"geolocation": map[string]interface{}{
				"country":      networkLabel,
				"country_code": countryCode,
				"city":         "",
				"region":       "",
				"latitude":     0,
				"longitude":    0,
				"isp":          "unknown",
				"org":          "unknown",
			},
			"asn": map[string]interface{}{
				"number":      0,
				"name":        "unknown",
				"description": "ASN lookup requires an external enrichment provider",
			},
			"reverse_dns": reverseDNS,
			"created_at":  time.Now().UTC(),
		},
	}, nil
}

func (s *ScanService) scanPorts(asset *model.Asset) ([]map[string]interface{}, error) {
	host := normalizeHost(asset.Name)
	ip, err := resolveIP(host)
	if err != nil {
		return nil, err
	}
	if !isAllowedPortScanTarget(ip) {
		return nil, model.ErrScanNotAllowed
	}

	openPorts := make([]map[string]interface{}, 0)
	startedAt := time.Now()
	for _, port := range s.commonPorts {
		address := net.JoinHostPort(ip.String(), strconv.Itoa(port))
		conn, err := net.DialTimeout("tcp", address, 250*time.Millisecond)
		if err != nil {
			continue
		}
		_ = conn.Close()
		openPorts = append(openPorts, map[string]interface{}{
			"port":     port,
			"protocol": "tcp",
			"state":    "open",
			"service":  serviceNameForPort(port),
			"version":  "",
		})
	}

	total := len(s.commonPorts)
	return []map[string]interface{}{
		{
			"ip_address":       ip.String(),
			"open_ports":       openPorts,
			"closed_ports":     total - len(openPorts),
			"total_scanned":    total,
			"scan_duration_ms": time.Since(startedAt).Milliseconds(),
			"created_at":       time.Now().UTC(),
		},
	}, nil
}

func (s *ScanService) scanSSL(asset *model.Asset) ([]map[string]interface{}, error) {
	host := normalizeHost(asset.Name)
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	conn, err := tls.DialWithDialer(dialer, "tcp", net.JoinHostPort(host, "443"), &tls.Config{
		ServerName:         host,
		InsecureSkipVerify: true,
	})
	if err != nil {
		return nil, fmt.Errorf("ssl scan failed: %w", err)
	}
	defer conn.Close()

	state := conn.ConnectionState()
	if len(state.PeerCertificates) == 0 {
		return nil, fmt.Errorf("ssl scan failed: no peer certificate returned")
	}

	cert := state.PeerCertificates[0]
	now := time.Now()
	daysUntilExpiry := int(time.Until(cert.NotAfter).Hours() / 24)
	isExpired := now.After(cert.NotAfter)
	isSelfSigned := cert.Subject.String() == cert.Issuer.String()

	issues := make([]string, 0)
	if isExpired {
		issues = append(issues, "certificate_expired")
	}
	if isSelfSigned {
		issues = append(issues, "self_signed_certificate")
	}
	if daysUntilExpiry >= 0 && daysUntilExpiry < 30 {
		issues = append(issues, "certificate_expires_soon")
	}

	grade := "A"
	if len(issues) > 0 {
		grade = "B"
	}
	if isExpired || isSelfSigned {
		grade = "C"
	}

	return []map[string]interface{}{
		{
			"domain": host,
			"certificate": map[string]interface{}{
				"subject":           cert.Subject.String(),
				"issuer":            cert.Issuer.String(),
				"serial_number":     cert.SerialNumber.String(),
				"valid_from":        cert.NotBefore,
				"valid_until":       cert.NotAfter,
				"days_until_expiry": daysUntilExpiry,
				"is_expired":        isExpired,
				"is_self_signed":    isSelfSigned,
				"san":               cert.DNSNames,
			},
			"connection": map[string]interface{}{
				"tls_version":  tlsVersionName(state.Version),
				"cipher_suite": tls.CipherSuiteName(state.CipherSuite),
				"key_exchange": "negotiated",
			},
			"grade":      grade,
			"issues":     issues,
			"created_at": time.Now().UTC(),
		},
	}, nil
}

func (s *ScanService) scanTech(asset *model.Asset) ([]map[string]interface{}, error) {
	host := normalizeHost(asset.Name)
	client := &http.Client{Timeout: 6 * time.Second}

	var resp *http.Response
	var err error
	for _, scheme := range []string{"https", "http"} {
		req, reqErr := http.NewRequest(http.MethodGet, scheme+"://"+host, nil)
		if reqErr != nil {
			return nil, reqErr
		}
		req.Header.Set("User-Agent", "mini-asm-tech-scan/1.0")
		resp, err = client.Do(req)
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("technology scan failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	body := strings.ToLower(string(bodyBytes))
	headers := map[string]string{}
	for key, values := range resp.Header {
		if len(values) > 0 {
			headers[strings.ToLower(key)] = values[0]
		}
	}

	technologies := inferTechnologies(headers, body)
	return []map[string]interface{}{
		{
			"domain":       host,
			"technologies": technologies,
			"headers":      headers,
			"meta_tags":    map[string]string{},
			"status_code":  resp.StatusCode,
			"created_at":   time.Now().UTC(),
		},
	}, nil
}

func validateScanForAsset(asset *model.Asset, scanType string) error {
	switch scanType {
	case model.ScanTypeIP, model.ScanTypePort:
		if asset.Type != model.TypeIP {
			return model.ErrScanNotAllowed
		}
	case model.ScanTypeSSL, model.ScanTypeTech:
		if asset.Type != model.TypeDomain && asset.Type != model.TypeService {
			return model.ErrScanNotAllowed
		}
	}
	return nil
}

func normalizeHost(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return value
	}
	if strings.Contains(value, "://") {
		if parsed, err := url.Parse(value); err == nil && parsed.Host != "" {
			value = parsed.Host
		}
	}
	value = strings.TrimSuffix(value, "/")
	if strings.Contains(value, "/") {
		value = strings.Split(value, "/")[0]
	}
	if host, _, err := net.SplitHostPort(value); err == nil {
		value = host
	}
	return strings.Trim(value, "[]")
}

func resolveIP(host string) (net.IP, error) {
	if host == "localhost" {
		return net.ParseIP("127.0.0.1"), nil
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip, nil
	}

	ips, err := net.LookupIP(host)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve %s: %w", host, err)
	}
	for _, ip := range ips {
		if ip.To4() != nil {
			return ip, nil
		}
	}
	if len(ips) > 0 {
		return ips[0], nil
	}
	return nil, fmt.Errorf("failed to resolve %s: no IP addresses found", host)
}

func isAllowedPortScanTarget(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate()
}

func serviceNameForPort(port int) string {
	switch port {
	case 22:
		return "ssh"
	case 80:
		return "http"
	case 443:
		return "https"
	case 5432:
		return "postgresql"
	case 8080:
		return "http-alt"
	case 3000, 5173:
		return "frontend-dev"
	default:
		return "unknown"
	}
}

func tlsVersionName(version uint16) string {
	switch version {
	case tls.VersionTLS10:
		return "TLS 1.0"
	case tls.VersionTLS11:
		return "TLS 1.1"
	case tls.VersionTLS12:
		return "TLS 1.2"
	case tls.VersionTLS13:
		return "TLS 1.3"
	default:
		return "unknown"
	}
}

func inferTechnologies(headers map[string]string, body string) []map[string]interface{} {
	seen := map[string]bool{}
	technologies := make([]map[string]interface{}, 0)
	add := func(name, category, version string, confidence int) {
		key := strings.ToLower(name + ":" + category)
		if seen[key] {
			return
		}
		seen[key] = true
		technologies = append(technologies, map[string]interface{}{
			"name":       name,
			"category":   category,
			"version":    version,
			"confidence": confidence,
		})
	}

	server := strings.ToLower(headers["server"])
	poweredBy := strings.ToLower(headers["x-powered-by"])
	if strings.Contains(server, "nginx") {
		add("nginx", "Web Server", extractVersion(server, "nginx"), 95)
	}
	if strings.Contains(server, "apache") {
		add("Apache", "Web Server", extractVersion(server, "apache"), 95)
	}
	if strings.Contains(server, "cloudflare") || headers["cf-ray"] != "" {
		add("Cloudflare", "CDN", "", 95)
	}
	if strings.Contains(poweredBy, "express") {
		add("Express", "Application Framework", extractVersion(poweredBy, "express"), 80)
	}
	if strings.Contains(poweredBy, "php") {
		add("PHP", "Programming Language", extractVersion(poweredBy, "php"), 80)
	}
	if strings.Contains(body, "react") || strings.Contains(body, "__react") {
		add("React", "JavaScript Framework", "", 70)
	}
	if strings.Contains(body, "vue") {
		add("Vue", "JavaScript Framework", "", 70)
	}
	if strings.Contains(body, "wp-content") {
		add("WordPress", "CMS", "", 90)
	}

	return technologies
}

func extractVersion(source, product string) string {
	source = strings.ToLower(source)
	product = strings.ToLower(product)
	idx := strings.Index(source, product)
	if idx == -1 {
		return ""
	}
	fragment := strings.TrimSpace(source[idx+len(product):])
	fragment = strings.TrimLeft(fragment, "/ ")
	fields := strings.Fields(fragment)
	if len(fields) == 0 {
		return ""
	}
	return strings.Trim(fields[0], ";,")
}
