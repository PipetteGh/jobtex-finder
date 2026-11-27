package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, "postgres://jobtex:jobtex_local_dev@127.0.0.1:55436/jobtex")
	if err != nil {
		fmt.Println("err:", err)
		os.Exit(1)
	}
	defer conn.Close(ctx)

	fmt.Println("=== APPROVAL_REQUESTS PENDING BY TYPE ===")
	rows, _ := conn.Query(ctx, `SELECT request_type, COUNT(*) FROM approval_requests WHERE status='pending' GROUP BY request_type ORDER BY count DESC`)
	for rows.Next() {
		var rt string
		var c int
		if rows.Scan(&rt, &c) == nil {
			fmt.Printf("  %-25s : %d\n", rt, c)
		}
	}
	rows.Close()

	fmt.Println("\n=== SAMPLE 15 PENDING APPROVAL_REQUESTS ===")
	rows2, _ := conn.Query(ctx, `SELECT request_type, title, COALESCE(LEFT(description, 90), ''), application_id IS NULL FROM approval_requests WHERE status='pending' ORDER BY created_at DESC LIMIT 15`)
	for rows2.Next() {
		var rt, t, d string
		var appNull bool
		if rows2.Scan(&rt, &t, &d, &appNull) == nil {
			fmt.Printf("  [%s] appNull=%v | %s | %s\n", rt, appNull, t, d)
		}
	}
	rows2.Close()

	fmt.Println("\n=== CANDIDATE USE_ORIGINAL_UPLOADED_CV SETTING ===")
	var cs string
	_ = conn.QueryRow(ctx, `SELECT COALESCE(custom_sections::text, '{}') FROM candidate_profiles LIMIT 1`).Scan(&cs)
	if len(cs) > 350 {
		cs = cs[:350]
	}
	fmt.Println("  custom_sections:", cs)
}
