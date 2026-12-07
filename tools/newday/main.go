// Command newday scaffolds an Advent of Code day: it creates <year>/<day>/main.go
// from the standard template and, when a session cookie is available, downloads
// the day's input.txt and pulls the first example block from the puzzle page
// into test.txt.
//
// Run it from the repo root:
//
//	go run ./tools/newday [-year 2026] [-day 6] [-no-fetch]
//
// The session cookie comes from $AOC_SESSION or a .aoc-session file in the
// repo root (git-ignored). Existing files are never overwritten.
package main

import (
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const mainTemplate = `package main

import (
	"log"
	"os"
)

func main() {
	testBytes, err := os.ReadFile("test.txt")
	if err != nil {
		panic(err)
	}
	testData := string(testBytes)

	inputBytes, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	inputData := string(inputBytes)

	log.Println("Part 1")
	part1(testData)
	part1(inputData)

	log.Println("Part 2")
	part2(testData)
	part2(inputData)

}

func part1(data string) {
}

func part2(data string) {
}
`

const sessionFile = ".aoc-session"

// AoC puzzles unlock at midnight US Eastern (UTC-5 in December).
var aocZone = time.FixedZone("EST", -5*60*60)

func main() {
	log.SetFlags(0)
	now := time.Now().In(aocZone)
	year := flag.Int("year", now.Year(), "puzzle year")
	day := flag.Int("day", now.Day(), "puzzle day")
	noFetch := flag.Bool("no-fetch", false, "only create main.go; don't download input or example")
	flag.Parse()

	if *day < 1 || *day > 25 {
		log.Fatalf("day must be 1-25, got %d", *day)
	}

	dir := filepath.Join(strconv.Itoa(*year), strconv.Itoa(*day))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}

	writeIfMissing(filepath.Join(dir, "main.go"), func() ([]byte, error) {
		return []byte(mainTemplate), nil
	})

	if *noFetch {
		ensureFile(filepath.Join(dir, "test.txt"))
		ensureFile(filepath.Join(dir, "input.txt"))
		return
	}

	session := loadSession()
	if session == "" {
		log.Printf("no session cookie (set AOC_SESSION or create %s); skipping downloads", sessionFile)
		ensureFile(filepath.Join(dir, "test.txt"))
		ensureFile(filepath.Join(dir, "input.txt"))
		return
	}
	client := &aocClient{session: session, http: &http.Client{Timeout: 30 * time.Second}}
	base := fmt.Sprintf("https://adventofcode.com/%d/day/%d", *year, *day)

	if !writeIfMissing(filepath.Join(dir, "input.txt"), func() ([]byte, error) {
		return client.get(base + "/input")
	}) {
		ensureFile(filepath.Join(dir, "input.txt"))
	}

	if !writeIfMissing(filepath.Join(dir, "test.txt"), func() ([]byte, error) {
		page, err := client.get(base)
		if err != nil {
			return nil, err
		}
		example := extractExample(string(page))
		if example == "" {
			return nil, errors.New("no example block found on the puzzle page")
		}
		return []byte(example), nil
	}) {
		ensureFile(filepath.Join(dir, "test.txt"))
	}
}

// writeIfMissing writes path with the bytes from gen unless path already exists.
// It reports whether path exists afterwards.
func writeIfMissing(path string, gen func() ([]byte, error)) bool {
	if _, err := os.Stat(path); err == nil {
		log.Printf("exists, skipping: %s", path)
		return true
	}
	data, err := gen()
	if err != nil {
		log.Printf("could not create %s: %v", path, err)
		return false
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		log.Printf("could not write %s: %v", path, err)
		return false
	}
	log.Printf("created %s", path)
	return true
}

// ensureFile creates an empty file so the template's os.ReadFile calls don't panic.
func ensureFile(path string) {
	writeIfMissing(path, func() ([]byte, error) { return nil, nil })
}

func loadSession() string {
	if s := strings.TrimSpace(os.Getenv("AOC_SESSION")); s != "" {
		return s
	}
	b, err := os.ReadFile(sessionFile)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

type aocClient struct {
	session string
	http    *http.Client
}

func (c *aocClient) get(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.AddCookie(&http.Cookie{Name: "session", Value: c.session})
	ua := os.Getenv("AOC_USER_AGENT")
	if ua == "" {
		ua = "aoc-newday (Go personal scaffolding tool)"
	}
	req.Header.Set("User-Agent", ua)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s: %s", url, resp.Status, strings.TrimSpace(string(body)))
	}
	return body, nil
}

var (
	preCode = regexp.MustCompile(`(?s)<pre><code>(.*?)</code></pre>`)
	tags    = regexp.MustCompile(`<[^>]*>`)
)

// extractExample returns the first <pre><code> block on the page that follows
// a mention of "example", falling back to the first block at all.
func extractExample(page string) string {
	matches := preCode.FindAllStringSubmatchIndex(page, -1)
	if len(matches) == 0 {
		return ""
	}
	pick := matches[0]
	for _, m := range matches {
		start := max(0, m[0]-500)
		if strings.Contains(strings.ToLower(page[start:m[0]]), "example") {
			pick = m
			break
		}
	}
	block := page[pick[2]:pick[3]]
	return html.UnescapeString(tags.ReplaceAllString(block, ""))
}
