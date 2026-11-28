package main

// diag_gmail prints the newest JOIN.com (or other ATS) follow-up action links found in the connected Gmail inbox.
import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jobtex-finder/backend/internal/gmailotp"
	"github.com/jobtex-finder/backend/internal/security"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, "postgres://jobtex:jobtex_local_dev@127.0.0.1:55436/jobtex?sslmode=disable")
	if err != nil {
		panic(err)
	}
	defer pool.Close()
	vault, err := security.NewVault(`d:\Apps Development\Jobtex\keys`, "")
	if err != nil {
		panic(err)
	}
	var raw []byte
	_ = pool.QueryRow(ctx, `SELECT value_json FROM system_settings WHERE setting_key='gmail_otp_user_ba0ca4e6-d450-4546-b01f-6c6b9fe00694'`).Scan(&raw)
	var cfg struct {
		Email          string `json:"email"`
		AppPasswordEnc string `json:"app_password_enc"`
	}
	_ = json.Unmarshal(raw, &cfg)
	pass, err := vault.Open(cfg.AppPasswordEnc, "gmail.otp")
	if err != nil {
		panic(err)
	}
	mins := 20
	if len(os.Args) > 1 {
		fmt.Sscanf(os.Args[1], "%d", &mins)
	}
	items, err := gmailotp.FetchApplicationFollowUpLinks(ctx, cfg.Email, pass, time.Now().Add(-time.Duration(mins)*time.Minute))
	if err != nil {
		fmt.Println("ERR:", err)
		return
	}
	for _, it := range items {
		fmt.Printf("%s | %s | %s\nURL=%s\n", it.ReceivedAt.Local().Format("15:04:05"), it.From, it.Subject, it.ActionURL)
	}
	fmt.Printf("TOTAL=%d\n", len(items))
}
