package database

import (
	"net/url"
	"strings"
	"testing"

	"reservetimeWeek/internal/cfgdll"
)

func TestConnURLUsesPortWithoutInstance(t *testing.T) {
	info := cfgdll.Database{
		Host:     "10.0.0.5",
		Port:     1433,
		Username: "sa",
	}
	raw := ConnURL(info, "cmsdoreh", true)
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if u.Scheme != "sqlserver" {
		t.Fatalf("scheme=%s", u.Scheme)
	}
	if u.Host != "10.0.0.5:1433" {
		t.Fatalf("host=%s", u.Host)
	}
	if u.Path != "" {
		t.Fatalf("path=%s", u.Path)
	}
	if u.Query().Get("database") != "cmsdoreh" {
		t.Fatalf("database=%s", u.Query().Get("database"))
	}
}

func TestConnURLInstanceWithoutThenWithPort(t *testing.T) {
	info := cfgdll.Database{
		Host:         "sql-pc",
		InstanceName: "tebpardaz",
		Port:         1433,
		Username:     "sa",
	}
	without := ConnURL(info, "tpcmsx1", false)
	u1, err := url.Parse(without)
	if err != nil {
		t.Fatal(err)
	}
	if u1.Host != "sql-pc" {
		t.Fatalf("بدون پورت host=%s", u1.Host)
	}
	if strings.TrimPrefix(u1.Path, "/") != "tebpardaz" {
		t.Fatalf("instance path=%s", u1.Path)
	}

	with := ConnURL(info, "tpcmsx1", true)
	u2, err := url.Parse(with)
	if err != nil {
		t.Fatal(err)
	}
	if u2.Host != "sql-pc:1433" {
		t.Fatalf("با پورت host=%s", u2.Host)
	}
	if strings.TrimPrefix(u2.Path, "/") != "tebpardaz" {
		t.Fatalf("instance path=%s", u2.Path)
	}
}

func TestConnURLDefaultPort(t *testing.T) {
	info := cfgdll.Database{Host: "127.0.0.1", Username: "sa"}
	u, err := url.Parse(ConnURL(info, "cmsdoreh", true))
	if err != nil {
		t.Fatal(err)
	}
	if u.Host != "127.0.0.1:1433" {
		t.Fatalf("host=%s", u.Host)
	}
}
