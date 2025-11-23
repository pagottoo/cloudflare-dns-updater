package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

const (
	cloudflareAPI = "https://api.cloudflare.com/client/v4"
)

type Config struct {
	APIToken   string
	ZoneID     string
	RecordName string
}

func loadConfig() (*Config, error) {
	token := os.Getenv("CF_API_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("CF_API_TOKEN is required")
	}
	zoneID := os.Getenv("CF_ZONE_ID")
	if zoneID == "" {
		return nil, fmt.Errorf("CF_ZONE_ID is required")
	}
	recordName := os.Getenv("CF_RECORD_NAME")
	if recordName == "" {
		return nil, fmt.Errorf("CF_RECORD_NAME is required")
	}
	return &Config{
		APIToken:   token,
		ZoneID:     zoneID,
		RecordName: recordName,
	}, nil
}

func getPublicIP() (string, error) {
	resp, err := http.Get("https://api.ipify.org")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	ip, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(ip), nil
}

type DNSRecord struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Name    string `json:"name"`
	Content string `json:"content"`
	Proxied bool   `json:"proxied"`
	TTL     int    `json:"ttl"`
}

type DNSListResponse struct {
	Success bool          `json:"success"`
	Errors  []interface{} `json:"errors"`
	Result  []DNSRecord   `json:"result"`
}

func getDNSRecord(client *http.Client, cfg *Config) (*DNSRecord, error) {
	url := fmt.Sprintf("%s/zones/%s/dns_records?type=A&name=%s", cloudflareAPI, cfg.ZoneID, cfg.RecordName)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.APIToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch records: %s", resp.Status)
	}

	var result DNSListResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if !result.Success {
		return nil, fmt.Errorf("cloudflare api error: %v", result.Errors)
	}

	if len(result.Result) == 0 {
		return nil, fmt.Errorf("record not found")
	}

	return &result.Result[0], nil
}

func updateDNSRecord(client *http.Client, cfg *Config, recordID string, ip string, proxied bool) error {
	url := fmt.Sprintf("%s/zones/%s/dns_records/%s", cloudflareAPI, cfg.ZoneID, recordID)

	payload := map[string]interface{}{
		"type":    "A",
		"name":    cfg.RecordName,
		"content": ip,
		"proxied": proxied,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.APIToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to update record: %s - %s", resp.Status, string(body))
	}

	return nil
}

func main() {
	cfg, err := loadConfig()
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		os.Exit(1)
	}

	ip, err := getPublicIP()
	if err != nil {
		fmt.Printf("Error getting public IP: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Current Public IP: %s\n", ip)

	client := &http.Client{}

	record, err := getDNSRecord(client, cfg)
	if err != nil {
		fmt.Printf("Error getting DNS record: %v\n", err)
		os.Exit(1)
	}

	if record.Content == ip {
		fmt.Println("IP has not changed. No update needed.")
		return
	}

	fmt.Printf("Updating record %s from %s to %s\n", cfg.RecordName, record.Content, ip)
	err = updateDNSRecord(client, cfg, record.ID, ip, record.Proxied)
	if err != nil {
		fmt.Printf("Error updating DNS record: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Successfully updated DNS record.")
}
