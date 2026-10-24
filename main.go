package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	scoopURL  = "https://scoop.sh"
	searchURL = "https://scoopsearch.search.windows.net/indexes/apps/docs/search?api-version=2020-06-30"
)

var version = "0.1.0"

type searchOptions struct {
	sort       string
	unofficial bool
	indistinct bool
	language   string
}

type metadata struct {
	Repository         string `json:"Repository"`
	FilePath           string `json:"FilePath"`
	OfficialRepository bool   `json:"OfficialRepository"`
	Committed          string `json:"Committed"`
}

type app struct {
	ID          string   `json:"Id"`
	Name        string   `json:"Name"`
	NamePartial string   `json:"NamePartial"`
	NameSuffix  string   `json:"NameSuffix"`
	Version     string   `json:"Version"`
	Description string   `json:"Description"`
	Notes       string   `json:"Notes"`
	Homepage    string   `json:"Homepage"`
	License     any      `json:"License"`
	Metadata    metadata `json:"Metadata"`
}

type searchResponse struct {
	Value []app `json:"value"`
	Count int   `json:"@odata.count"`
}

type searchResultMsg struct {
	apps  []app
	total int
	err   error
}

type model struct {
	input          textinput.Model
	query          string
	options        searchOptions
	language       string
	apps           []app
	total          int
	selected       int
	detail         bool
	loading        bool
	err            error
	width          int
	height         int
	detailViewport viewport.Model
}

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	helpStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	selectStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	mutedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	borderStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("62")).Padding(1, 2)
)

func parseArgs(args []string) (searchOptions, string, string, error) {
	options := searchOptions{sort: "match"}
	var terms []string
	action := ""
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "-h", "--Help", "--help":
			action = "help"
		case "-v", "--Version", "--version":
			action = "version"
		case "-u", "--Unofficial":
			options.unofficial = true
		case "-i", "--Indistinct":
			options.indistinct = true
		case "-l", "--Language", "--language":
			if i+1 >= len(args) {
				return options, "", "", fmt.Errorf(text(resolveLanguage(options.language), "languageMissing"), arg)
			}
			i++
			options.language = strings.ToLower(args[i])
			if options.language != "ja" && options.language != "en" {
				return options, "", "", fmt.Errorf(text(resolveLanguage(""), "invalidLanguage"), options.language)
			}
		case "-s", "--Sort", "--sort":
			if i+1 >= len(args) {
				return options, "", "", fmt.Errorf("%s には match、name、newest のいずれかが必要です", arg)
			}
			i++
			options.sort = strings.ToLower(args[i])
		case "--Sort=match", "--Sort=name", "--Sort=newest", "--sort=match", "--sort=name", "--sort=newest":
			options.sort = strings.ToLower(strings.SplitN(arg, "=", 2)[1])
		default:
			if strings.HasPrefix(arg, "--Language=") || strings.HasPrefix(arg, "--language=") {
				options.language = strings.ToLower(strings.SplitN(arg, "=", 2)[1])
				if options.language != "ja" && options.language != "en" {
					return options, "", "", fmt.Errorf(text(resolveLanguage(""), "invalidLanguage"), options.language)
				}
				continue
			}
			if strings.HasPrefix(arg, "-") {
				return options, "", "", fmt.Errorf(text(resolveLanguage(options.language), "unknownOption"), arg)
			}
			terms = append(terms, arg)
		}
	}
	if action != "" {
		return options, strings.Join(terms, " "), action, nil
	}
	switch options.sort {
	case "match", "name", "newest":
	default:
		return options, "", "", fmt.Errorf(text(resolveLanguage(options.language), "invalidSort"), options.sort)
	}
	return options, strings.Join(terms, " "), "", nil
}

func main() {
	options, query, action, err := parseArgs(os.Args[1:])
	if err != nil {
		language := resolveLanguage(options.language)
		fmt.Fprintln(os.Stderr, "sws:", err)
		fmt.Fprint(os.Stderr, text(language, "usage"))
		os.Exit(2)
	}
	language := resolveLanguage(options.language)
	options.language = language
	switch action {
	case "help":
		fmt.Print(text(language, "help"))
		return
	case "version":
		fmt.Printf("sws %s\n", version)
		return
	}
	if strings.TrimSpace(query) == "" {
		fmt.Fprint(os.Stderr, text(language, "help"))
		os.Exit(2)
	}
	in := textinput.New()
	in.Placeholder = text(language, "placeholder")
	in.SetValue(query)
	in.Blur()
	in.CharLimit = 120
	in.Width = 60
	p := tea.NewProgram(model{input: in, query: query, options: options, language: language}, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Println("sws:", err)
	}
}

func (m model) Init() tea.Cmd {
	if m.query != "" {
		return tea.Batch(textinput.Blink, searchCmd(m.query, m.options))
	}
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.input.Width = max(8, min(70, msg.Width-4))
		if m.detail {
			m.resizeDetail()
		}
	case searchResultMsg:
		m.loading = false
		m.err = msg.err
		m.apps = msg.apps
		m.total = max(msg.total, len(msg.apps))
		m.selected = 0
	case tea.KeyMsg:
		if m.detail {
			if msg.String() == "esc" || msg.String() == "enter" || msg.String() == "q" {
				m.detail = false
				return m, nil
			}
			var cmd tea.Cmd
			m.detailViewport, cmd = m.detailViewport.Update(msg)
			return m, cmd
		}
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "q":
			if !m.input.Focused() {
				return m, tea.Quit
			}
		case "enter":
			if m.input.Focused() {
				q := strings.TrimSpace(m.input.Value())
				if q != "" {
					m.query = q
					m.loading, m.err = true, nil
					m.input.Blur()
					return m, searchCmd(q, m.options)
				}
			} else if len(m.apps) > 0 {
				m.openDetail()
			}
		case "up", "k":
			if len(m.apps) > 0 && !m.input.Focused() && m.selected > 0 {
				m.selected--
			}
		case "down", "j":
			if len(m.apps) > 0 && !m.input.Focused() && m.selected < len(m.apps)-1 {
				m.selected++
			}
		case "tab":
			if m.input.Focused() {
				m.input.Blur()
			} else {
				m.input.Focus()
			}
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m model) View() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(text(m.language, "title")))
	b.WriteString("\n")
	b.WriteString(m.input.View())
	b.WriteString("\n\n")
	if m.loading {
		b.WriteString(mutedStyle.Render(text(m.language, "loading") + "\n"))
	}
	if m.err != nil {
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Render(wrap(text(m.language, "errorPrefix")+m.err.Error(), max(20, m.width-6))) + "\n")
	}
	if len(m.apps) == 0 && !m.loading && m.err == nil {
		if strings.TrimSpace(m.input.Value()) != "" {
			b.WriteString(mutedStyle.Render(text(m.language, "noResults") + "\n"))
		} else {
			b.WriteString(mutedStyle.Render(text(m.language, "prompt") + "\n"))
		}
	}
	if len(m.apps) > 0 {
		available := max(18, m.width-2)
		columnWidth := available - 8
		nameW := max(3, min(34, columnWidth*3/7))
		versionW := max(3, min(18, columnWidth/5))
		sourceW := max(3, columnWidth-nameW-versionW)
		header := fmt.Sprintf("    %-*s  %-*s  %-*s\n", nameW, truncate(text(m.language, "name"), nameW), versionW, truncate(text(m.language, "version"), versionW), sourceW, truncate(text(m.language, "source"), sourceW))
		b.WriteString(header)
		limit := max(1, m.height-15)
		start := max(0, m.selected-limit+1)
		end := min(len(m.apps), start+limit)
		topMarker, bottomMarker := text(m.language, "scrollUpEnd"), text(m.language, "scrollDownEnd")
		if start > 0 {
			topMarker = text(m.language, "scrollUp")
		}
		if end < len(m.apps) || end < m.total {
			bottomMarker = text(m.language, "scrollDown")
		}
		b.WriteString(mutedStyle.Render("  " + strings.Repeat("─", max(1, available-2))))
		b.WriteByte('\n')
		b.WriteString("\n")
		b.WriteString(mutedStyle.Render(fmt.Sprintf("  %s  %s", topMarker, formatPosition(m.selected+1, max(m.total, len(m.apps))))))
		b.WriteByte('\n')
		for i := start; i < end; i++ {
			a := m.apps[i]
			nameCell := fmt.Sprintf("%-*s", nameW, truncate(a.displayName(), nameW))
			versionCell := fmt.Sprintf("%-*s", versionW, truncate(strings.TrimSpace(a.Version), versionW))
			sourceCell := fmt.Sprintf("%-*s", sourceW, truncate(strings.TrimSpace(a.Metadata.Repository), sourceW))
			if i == m.selected {
				b.WriteString("  " + selectStyle.Render("›") + " " + nameCell + "  " + versionCell + "  " + sourceCell + "\n")
			} else {
				b.WriteString("    " + nameCell + "  " + versionCell + "  " + sourceCell + "\n")
			}
		}
		b.WriteString(mutedStyle.Render("  " + bottomMarker + "  " + text(m.language, "scrollLegend")))
		b.WriteByte('\n')
	}
	b.WriteString("\n" + helpStyle.Render(text(m.language, "listHelp")))
	if m.detail && len(m.apps) > 0 {
		return m.detailView()
	}
	return b.String()
}

func formatPosition(position, total int) string {
	width := len(fmt.Sprint(total))
	return fmt.Sprintf("%0*d/%d", width, position, total)
}

func (a app) displayName() string {
	name := strings.TrimSpace(a.Name)
	if name == "" {
		name = strings.TrimSpace(a.NamePartial + a.NameSuffix)
	}
	if name == "" && a.Metadata.FilePath != "" {
		name = strings.TrimSuffix(path.Base(strings.ReplaceAll(a.Metadata.FilePath, "\\", "/")), path.Ext(a.Metadata.FilePath))
	}
	return name
}

func (m model) detailView() string {
	viewport := m.detailViewport
	boxWidth := max(20, min(m.width-2, 90))
	boxHeight := max(7, m.height-2)
	innerWidth := max(12, boxWidth-4)
	innerHeight := max(1, boxHeight-5)
	viewport.Width = innerWidth
	viewport.Height = innerHeight
	contentView := titleStyle.Render(text(m.language, "detailTitle")) + "\n" + viewport.View() + "\n" + helpStyle.Render(text(m.language, "detailHelp"))
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("62")).Padding(0, 1).Width(innerWidth).Render(contentView)
	return lipgloss.Place(max(1, m.width), max(1, m.height), lipgloss.Center, lipgloss.Center, box)
}

func (m *model) openDetail() {
	m.detail = true
	m.detailViewport.GotoTop()
	m.resizeDetail()
}

func (m *model) resizeDetail() {
	if m.width <= 0 {
		m.width = 80
	}
	if m.height <= 0 {
		m.height = 24
	}
	boxWidth := max(20, min(m.width-2, 90))
	boxHeight := max(7, m.height-2)
	innerWidth := max(12, boxWidth-4)
	innerHeight := max(1, boxHeight-5)
	if m.detailViewport.Width == 0 && m.detailViewport.Height == 0 {
		m.detailViewport = viewport.New(innerWidth, innerHeight)
	}
	m.detailViewport.Width = innerWidth
	m.detailViewport.Height = innerHeight
	if m.detailViewport.YOffset < 0 {
		m.detailViewport.YOffset = 0
	}
	if len(m.apps) > 0 {
		a := m.apps[m.selected]
		fields := []struct{ label, value string }{
			{text(m.language, "name"), a.displayName()}, {text(m.language, "version"), a.Version}, {text(m.language, "source"), a.Metadata.Repository},
			{text(m.language, "description"), a.Description}, {text(m.language, "notes"), a.Notes}, {text(m.language, "homepage"), a.Homepage},
			{text(m.language, "license"), stringify(a.License)}, {text(m.language, "updated"), a.Metadata.Committed},
		}
		var content strings.Builder
		for _, f := range fields {
			if strings.TrimSpace(f.value) != "" {
				content.WriteString(titleStyle.Render(f.label) + "\n" + wrap(f.value, innerWidth) + "\n\n")
			}
		}
		m.detailViewport.SetContent(content.String())
	}
}

func searchCmd(query string, options searchOptions) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		apps, total, err := search(ctx, query, options)
		return searchResultMsg{apps: apps, total: total, err: err}
	}
}

func search(ctx context.Context, query string, options searchOptions) ([]app, int, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	key, err := getSearchKey(ctx, client, options.language)
	if err != nil {
		return nil, 0, err
	}
	filters := make([]string, 0, 2)
	if !options.unofficial {
		filters = append(filters, "Metadata/OfficialRepositoryNumber eq 1")
	}
	if !options.indistinct {
		filters = append(filters, "Metadata/DuplicateOf eq null")
	}
	requestBody := map[string]any{
		"count":      true,
		"search":     strings.TrimSpace(query),
		"searchMode": "all",
		"filter":     strings.Join(filters, " and "),
		"skip":       0,
		"top":        1000,
		"select":     "Id,Name,NamePartial,NameSuffix,Description,Notes,Homepage,License,Version,Metadata/Repository,Metadata/FilePath,Metadata/OfficialRepository,Metadata/RepositoryStars,Metadata/Committed,Metadata/Sha",
	}
	switch options.sort {
	case "name":
		requestBody["orderby"] = "Name asc"
	case "newest":
		requestBody["orderby"] = "Metadata/Committed desc"
	}
	body, _ := json.Marshal(requestBody)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, searchURL, strings.NewReader(string(body)))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api-key", key)
	req.Header.Set("Origin", scoopURL)
	req.Header.Set("Referer", scoopURL+"/")
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf(text(options.language, "errSearchConnect"), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, 0, responseError(resp, options.language)
	}
	var result searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, 0, fmt.Errorf(text(options.language, "errDecode"), err)
	}
	return result.Value, result.Count, nil
}

var scriptRE = regexp.MustCompile(`(?is)<script[^>]*type=["']module["'][^>]*src=["']([^"']+)["'][^>]*>`)
var keyRE = regexp.MustCompile("VITE_APP_AZURESEARCH_KEY\\s*:\\s*[\\x60\\\"']([^\\x60\\\"']+)[\\x60\\\"']")

func getSearchKey(ctx context.Context, client *http.Client, language string) (string, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, scoopURL, nil)
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf(text(language, "errScoopConnect"), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf(text(language, "errSiteStatus"), resp.StatusCode)
	}
	html, err := readLimited(resp.Body, 2<<20, language)
	if err != nil {
		return "", err
	}
	match := scriptRE.FindSubmatch(html)
	if len(match) < 2 {
		return "", errors.New(text(language, "errBundleMissing"))
	}
	scriptURL, err := url.Parse(string(match[1]))
	if err != nil {
		return "", fmt.Errorf(text(language, "errBundleURL"), err)
	}
	base, _ := url.Parse(scoopURL)
	bundle := base.ResolveReference(scriptURL)
	bundleReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, bundle.String(), nil)
	bundleResp, err := client.Do(bundleReq)
	if err != nil {
		return "", fmt.Errorf(text(language, "errConfigConnect"), err)
	}
	defer bundleResp.Body.Close()
	if bundleResp.StatusCode < 200 || bundleResp.StatusCode >= 300 {
		return "", fmt.Errorf(text(language, "errConfigStatus"), bundleResp.StatusCode)
	}
	js, err := readLimited(bundleResp.Body, 20<<20, language)
	if err != nil {
		return "", err
	}
	match = keyRE.FindSubmatch(js)
	if len(match) < 2 {
		return "", errors.New(text(language, "errKeyMissing"))
	}
	return string(match[1]), nil
}

func readLimited(r io.Reader, limit int64, language string) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, fmt.Errorf(text(language, "errRead"), err)
	}
	if int64(len(b)) > limit {
		return nil, errors.New(text(language, "errTooLarge"))
	}
	return b, nil
}

func responseError(resp *http.Response, language string) error {
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	msg := strings.TrimSpace(string(b))
	if msg == "" {
		msg = http.StatusText(resp.StatusCode)
	}
	return fmt.Errorf(text(language, "errSearchStatus"), resp.StatusCode, msg)
}

func stringify(v any) string {
	if v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case []any:
		parts := make([]string, 0, len(x))
		for _, item := range x {
			parts = append(parts, fmt.Sprint(item))
		}
		return strings.Join(parts, ", ")
	default:
		return fmt.Sprint(v)
	}
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n < 2 {
		return string(r[:n])
	}
	return string(r[:n-1]) + "…"
}

func wrap(s string, width int) string {
	if width < 1 {
		return s
	}
	var lines []string
	for _, paragraph := range strings.Split(s, "\n") {
		line := ""
		for _, r := range paragraph {
			piece := string(r)
			if line != "" && lipgloss.Width(line+piece) > width {
				lines = append(lines, line)
				line = ""
			}
			line += piece
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}
