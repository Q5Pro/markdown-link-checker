// markdown-link-checker: Bir veya daha fazla Markdown dosyasındaki
// linkleri çıkarıp kontrol eden komut satırı aracı. Harici (http/https)
// linkler için HTTP isteği gönderir; yerel dosya linkleri için dosya
// sisteminde varlık kontrolü yapar.
//
// Kullanım:
//
//	markdown-link-checker README.md
//	markdown-link-checker docs/*.md
//	markdown-link-checker README.md --skip-external    # sadece yerel linkleri kontrol et
//	markdown-link-checker README.md --timeout 5
package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Markdown link sözdizimi: [metin](url) veya [metin](url "başlık")
var linkPattern = regexp.MustCompile(`\[([^\]]*)\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)

type foundLink struct {
	file string
	line int
	text string
	url  string
}

type checkResult struct {
	status string // "OK", "BROKEN", "SKIPPED"
	detail string
}

func extractLinksFromFile(path string) ([]foundLink, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var links []foundLink
	lines := strings.Split(string(content), "\n")

	inCodeBlock := false
	for lineNum, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inCodeBlock = !inCodeBlock
			continue
		}
		if inCodeBlock {
			continue
		}

		matches := linkPattern.FindAllStringSubmatch(line, -1)
		for _, match := range matches {
			text, url := match[1], match[2]
			if strings.HasPrefix(url, "#") || strings.HasPrefix(url, "mailto:") {
				continue
			}
			links = append(links, foundLink{file: path, line: lineNum + 1, text: text, url: url})
		}
	}

	return links, nil
}

func isExternalLink(url string) bool {
	return strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://")
}

func checkExternalLink(url string, timeout time.Duration) checkResult {
	client := &http.Client{Timeout: timeout}

	resp, err := client.Head(url)
	if err != nil {
		resp, err = client.Get(url)
	}
	if err != nil {
		return checkResult{status: "BROKEN", detail: err.Error()}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return checkResult{status: "BROKEN", detail: fmt.Sprintf("HTTP %d", resp.StatusCode)}
	}
	return checkResult{status: "OK", detail: fmt.Sprintf("HTTP %d", resp.StatusCode)}
}

func checkLocalLink(link foundLink) checkResult {
	url := link.url
	if idx := strings.Index(url, "#"); idx != -1 {
		url = url[:idx]
	}
	if url == "" {
		return checkResult{status: "OK", detail: "aynı dosya içi anchor"}
	}

	baseDir := filepath.Dir(link.file)
	fullPath := filepath.Join(baseDir, url)

	if _, err := os.Stat(fullPath); err != nil {
		return checkResult{status: "BROKEN", detail: "dosya bulunamadı"}
	}
	return checkResult{status: "OK", detail: "dosya mevcut"}
}

func main() {
	skipExternal := false
	timeoutSeconds := 10
	var files []string

	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--skip-external":
			skipExternal = true
		case "--timeout":
			if i+1 < len(args) {
				fmt.Sscanf(args[i+1], "%d", &timeoutSeconds)
				i++
			}
		case "--help", "-h":
			fmt.Println("markdown-link-checker — Markdown dosyalarındaki linkleri kontrol eder")
			fmt.Println()
			fmt.Println("Kullanım:")
			fmt.Println("  markdown-link-checker <dosya.md...> [--skip-external] [--timeout <saniye>]")
			return
		default:
			files = append(files, args[i])
		}
	}

	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "Hata: En az bir Markdown dosyası belirtmelisiniz.")
		os.Exit(1)
	}

	var allLinks []foundLink
	for _, file := range files {
		links, err := extractLinksFromFile(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Uyarı: '%s' okunamadı: %v\n", file, err)
			continue
		}
		allLinks = append(allLinks, links...)
	}

	fmt.Printf("🔗 markdown-link-checker — %d dosyada %d link bulundu\n\n", len(files), len(allLinks))

	timeout := time.Duration(timeoutSeconds) * time.Second
	brokenCount := 0
	checkedExternal := make(map[string]checkResult)

	for _, link := range allLinks {
		var result checkResult

		if isExternalLink(link.url) {
			if skipExternal {
				result = checkResult{status: "SKIPPED", detail: "--skip-external"}
			} else if cached, ok := checkedExternal[link.url]; ok {
				result = cached
			} else {
				result = checkExternalLink(link.url, timeout)
				checkedExternal[link.url] = result
			}
		} else {
			result = checkLocalLink(link)
		}

		symbol := "✓"
		if result.status == "BROKEN" {
			symbol = "✗"
			brokenCount++
		} else if result.status == "SKIPPED" {
			symbol = "—"
		}

		fmt.Printf("%s [%s:%d] %s -> %s (%s)\n", symbol, link.file, link.line, link.text, link.url, result.detail)
	}

	fmt.Printf("\nToplam: %d link, %d kırık\n", len(allLinks), brokenCount)

	if brokenCount > 0 {
		os.Exit(1)
	}
}
