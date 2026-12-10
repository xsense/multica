package teams

import (
	"strings"
	"testing"
)

func TestTeamsMarkdownExecutiveMessage(t *testing.T) {
	body := "[@thitimast](mention://member/4e934e68-7853-459a-9ec7-47499992ef26) ฝ่ายขายขอให้ทบทวนราคา (ข้อความจาก [SALES-34](mention://issue/11111111-2222-3333-4444-555555555555)):\n" +
		"> ปัจจุบัน C.P.LAOS เช่าอยู่ที่ 350 บาทต่อคัน\n" +
		"**ขอคำตอบ 3 ข้อ**\n\n1. ราคาค่าเช่าใหม่\n2. สกุลเงิน\n\n" +
		"หมายเหตุ: เทียบกับ[ทะเบียนเรียกเก็บ C.P.Laos พ.ย. 69](https://xsensethailand.sharepoint.com/sites/ai-css/_layouts/15/Doc.aspx?sourcedoc=%7BAF4A%7D&file=11%20%E0%B8%97.xlsx&action=default)\n" +
		"ดู https://xsensethailand.sharepoint.com/sites/ai-css/_layouts/15/Doc.aspx?sourcedoc=%7BB20B%7D&file=Daily_Sales_Operations_Update_2026.xlsx&action=default.\n" +
		"`[x](mention://member/abc)` และ [คลิก](https://evil.example/login)"
	got := teamsMarkdown(body, "https://multica.example", "exec")
	for _, want := range []string{
		"**@thitimast**",
		"[SALES-34](https://multica.example/exec/issues/11111111-2222-3333-4444-555555555555)",
		"> ปัจจุบัน C.P.LAOS",
		"**ขอคำตอบ 3 ข้อ**",
		"[ทะเบียนเรียกเก็บ C.P.Laos พ.ย. 69](https://xsensethailand.sharepoint.com/sites/ai-css/_layouts/15/Doc.aspx?",
		"[📄 Daily_Sales_Operations_Update_2026.xlsx](https://xsensethailand.sharepoint.com/",
		"`[x](mention://member/abc)`",
		"[คลิก](https://evil.example/login) (evil.example)",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
	for _, bad := range []string{"mention://member/4e93", `\_`, `\*`, "&gt;"} {
		if strings.Contains(got, bad) {
			t.Fatalf("unexpected %q in:\n%s", bad, got)
		}
	}
	if !strings.Contains(got, "action=default).") {
		t.Fatalf("sentence period should stay outside the link:\n%s", got)
	}
}

func TestTeamsMarkdownLinks(t *testing.T) {
	cases := map[string]string{
		"[go](javascript:alert(1))":                   "go)",
		"[https://a.example/x](https://a.example/x)":  "[a.example](https://a.example/x) (a.example)",
		"[doc](https://multica.example/ws/issues/1)":  "[doc](https://multica.example/ws/issues/1)",
		"![chart](https://a.example/files/chart.png)": "[chart](https://a.example/files/chart.png) (a.example)",
		"see https://a.example/x now":                 "see https://a.example/x now",
		"[@all](mention://all/all) a<b":               "**@all** a&lt;b",
		"[Bob](mention://agent/1234)":                 "**@Bob**",
		"```\n[@x](mention://member/1)\n```":          "```\n[@x](mention://member/1)\n```",
	}
	for in, want := range cases {
		if got := teamsMarkdown(in, "https://multica.example", "ws"); got != want {
			t.Errorf("teamsMarkdown(%q) = %q, want %q", in, got, want)
		}
	}
	if got := teamsMarkdown("[MUL-1](mention://issue/abc)", "", ""); got != "**MUL-1**" {
		t.Errorf("issue mention without app URL = %q", got)
	}
}

func TestTruncateMarkdown(t *testing.T) {
	src := "line one\n```\ncode " + strings.Repeat("x", 100) + "\nmore code\n"
	got := truncateMarkdown(src, 60)
	if !strings.HasSuffix(got, "```\n…") {
		t.Fatalf("open fence not closed: %q", got)
	}
	if truncateMarkdown("short", 60) != "short" {
		t.Fatal("short text changed")
	}
}
