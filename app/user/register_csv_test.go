package main

import (
	"context"
	"encoding/csv"
	"errors"
	"github.com/cloudwego/biz-demo/gomall/app/user/biz/dal"
	"github.com/cloudwego/biz-demo/gomall/app/user/biz/service"
	"github.com/joho/godotenv"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cloudwego/biz-demo/gomall/app/user/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/user"
)

func TestRegisterFromCSV(t *testing.T) {
	_ = godotenv.Load()
	dal.Init()
	csvPath := os.Getenv("JMETER_USERS_CSV")
	if csvPath == "" {
		wd, err := os.Getwd()
		if err != nil {
			t.Fatalf("getwd failed: %v", err)
		}
		csvPath = filepath.Clean(filepath.Join(wd, "..", "..", "tmp", "jmeter_users.csv"))
	}

	if _, err := os.Stat(csvPath); err != nil {
		t.Fatalf("csv not found: %s (%v)", csvPath, err)
	}

	mysql.Init()

	f, err := os.Open(csvPath)
	if err != nil {
		t.Fatalf("open csv failed: %v", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	line := 0
	success := 0
	duplicates := 0
	failures := 0

	ctx := context.Background()
	for {
		record, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			failures++
			t.Logf("read csv error at line %d: %v", line+1, err)
			continue
		}
		line++
		if line == 1 && len(record) >= 2 && strings.EqualFold(record[0], "email") {
			continue
		}
		if len(record) < 2 {
			failures++
			t.Logf("invalid csv row at line %d: %#v", line, record)
			continue
		}

		email := strings.TrimSpace(record[0])
		password := strings.TrimSpace(record[1])
		if email == "" || password == "" {
			failures++
			t.Logf("empty email/password at line %d", line)
			continue
		}

		_, err = service.NewRegisterService(ctx).Run(&user.RegisterReq{
			Email:           email,
			Password:        password,
			ConfirmPassword: password,
		})
		if err != nil {
			if isDuplicateUserErr(err) {
				duplicates++
				continue
			}
			failures++
			t.Logf("register failed (email=%s): %v", email, err)
			continue
		}
		success++
	}

	t.Logf("register summary: success=%d duplicates=%d failures=%d", success, duplicates, failures)
	if failures > 1 {
		t.Fatalf("register failed for %d users", failures)
	}
}

func isDuplicateUserErr(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate") || strings.Contains(msg, "unique")
}
