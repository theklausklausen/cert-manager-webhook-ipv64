package ipv64

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"k8s.io/klog"
)

const apiURL = "https://ipv64.net/api.php"

// Record is a struct representing a DNS record
type Record struct {
	recordID int
	content  string
	dnsType  string
	praefix  string
	domain   string
}

// addRecordResponse is a struct representing the response of the ipv64 API when adding a record
type addRecordResponse struct {
	Info      string `json:"info"`
	Status    string `json:"status"`
	AddRecord string `json:"add_record"`
}

// deleteRecordResponse is a struct representing the response of the ipv64 API when deleting a record
type deleteRecordResponse struct {
	Info      string `json:"info"`
	Status    string `json:"status"`
	DelRecord string `json:"del_record"`
}

// Client is a struct representing the ipv64 client
type Client struct {
	apiURL string
	token  string
}

// NewClient creates a new ipv64 client using the given token. A fresh client is
// returned on every call so that rotated tokens are picked up.
func NewClient(token string) *Client {
	klog.Info("create new ipv64 client")
	return &Client{
		apiURL: apiURL,
		token:  token,
	}
}

// AddDNSRecord adds a DNS record to the ipv64 API
func (c *Client) AddDNSRecord(subdomain string, fqdn string, content string, recordtype string) error {

	klog.Info("Adding DNS record for subdomain: ", subdomain, " and fqdn: ", fqdn, " with content: ", content, " and record type: ", recordtype)

	if recordtype != "TXT" && recordtype != "A" && recordtype != "CNAME" && recordtype != "MX" && recordtype != "NS" && recordtype != "PTR" && recordtype != "SRV" && recordtype != "SOA" && recordtype != "AAAA" {
		klog.Error("unsupported record type: ", recordtype)
		return fmt.Errorf("unsupported record type: %s", recordtype)
	}

	praefix := fqdn[:len(fqdn)-len(subdomain)-1]
	if praefix[len(praefix)-1] == '.' {
		praefix = praefix[:len(praefix)-1]
	}

	klog.Infof("Adding DNS record: type=%q prefix=%q domain=%q fqdn=%q", recordtype, praefix, subdomain, fqdn)

	params := url.Values{}
	params.Set("add_record", subdomain)
	params.Set("praefix", praefix)
	params.Set("type", recordtype)
	params.Set("content", content)

	req, err := http.NewRequest("POST", c.apiURL, bytes.NewBufferString(params.Encode()))
	if err != nil {
		klog.Error("error creating request: ", err)
		return err
	}
	req.Header.Set("content-type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Bearer "+c.token)

	httpClient := &http.Client{}
	resp, err := httpClient.Do(req)
	if err != nil {
		klog.Error("error sending request: ", err)
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		klog.Error("error reading response body: ", err)
		return err
	}

	response := addRecordResponse{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		err = fmt.Errorf("decoding add record response: HTTP %s, content-type=%q: %w", resp.Status, resp.Header.Get("Content-Type"), err)
		klog.Error(err)
		return err
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		if resp.StatusCode == http.StatusBadRequest && response.AddRecord == "dns record already there" {
			klog.Warningln("DNS record already there")
			return nil
		}
		err = fmt.Errorf("could not add record %q: HTTP %s, info=%q status=%q add_record=%q", fqdn, resp.Status, response.Info, response.Status, response.AddRecord)
		klog.Error(err)
		return err
	}

	klog.Info("Added ", recordtype, " record ", praefix, subdomain)

	return nil
}

// DeleteDNSRecord deletes a DNS record from the ipv64 API
func (c *Client) DeleteDNSRecord(subdomain string, fqdn string, content string, recordtype string) error {

	klog.Info("Deleting DNS record for subdomain: ", subdomain, " and fqdn: ", fqdn, " with content: ", content, " and record type: ", recordtype)

	if recordtype != "TXT" && recordtype != "A" && recordtype != "CNAME" && recordtype != "MX" && recordtype != "NS" && recordtype != "PTR" && recordtype != "SRV" && recordtype != "SOA" && recordtype != "AAAA" {
		return fmt.Errorf("unsupported record type: %s", recordtype)
	}

	praefix := fqdn[:len(fqdn)-len(subdomain)-1]
	if praefix[len(praefix)-1] == '.' {
		praefix = praefix[:len(praefix)-1]
	}

	klog.Infof("Deleting DNS record: type=%q prefix=%q domain=%q fqdn=%q", recordtype, praefix, subdomain, fqdn)

	params := url.Values{}
	params.Set("del_record", subdomain)
	params.Set("praefix", praefix)
	params.Set("type", recordtype)
	params.Set("content", content)

	req, err := http.NewRequest("DELETE", c.apiURL, bytes.NewBufferString(params.Encode()))
	if err != nil {
		klog.Error("error creating request: ", err)
		return err
	}
	req.Header.Set("content-type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Bearer "+c.token)

	httpClient := &http.Client{}
	resp, err := httpClient.Do(req)
	if err != nil {
		klog.Error("error sending request: ", err)
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		klog.Error("error reading response body: ", err)
		return err
	}

	response := deleteRecordResponse{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		err = fmt.Errorf("decoding delete record response: HTTP %s, content-type=%q: %w", resp.Status, resp.Header.Get("Content-Type"), err)
		klog.Error(err)
		return err
	}

	if resp.StatusCode == http.StatusNotFound {
		klog.Warningf("DNS record %q not found, nothing to delete", fqdn)
		return nil
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		err = fmt.Errorf("could not delete record %q: HTTP %s, info=%q status=%q del_record=%q", fqdn, resp.Status, response.Info, response.Status, response.DelRecord)
		klog.Error(err)
		return err
	}

	klog.Info("Deleted ", recordtype, " record ", praefix, subdomain)

	return nil
}
