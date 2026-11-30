package rules

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

var (
	identifierPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)
	hostPattern       = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)
	placeholder       = regexp.MustCompile(`\{([A-Za-z][A-Za-z0-9]*)\}`)
)

// FieldError 携带规则字段路径，管理端可据此定位上传内容的问题。
type FieldError struct {
	Field   string
	Message string
}

// ValidationError 汇总一次规则校验的所有字段错误。
type ValidationError struct {
	Fields []FieldError
}

func (validation *ValidationError) Error() string {
	parts := make([]string, 0, len(validation.Fields))
	for _, field := range validation.Fields {
		parts = append(parts, field.Field+": "+field.Message)
	}
	return "书源规则无效：" + strings.Join(parts, "；")
}

func validationError(field, message string) *ValidationError {
	return &ValidationError{Fields: []FieldError{{Field: field, Message: message}}}
}

func (validation *ValidationError) add(field, message string) *ValidationError {
	validation.Fields = append(validation.Fields, FieldError{Field: field, Message: message})
	return validation
}

// Parse 解析并校验规则数据；成功时返回不可变规则。
func Parse(data []byte) (*Rule, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var rule Rule
	if err := decoder.Decode(&rule); err != nil {
		return nil, validationError("规则", "JSON 无效: "+err.Error())
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, validationError("规则", "只允许一个 JSON 对象")
	}
	if err := validate(&rule); err != nil {
		return nil, err
	}
	return &rule, nil
}

func validate(rule *Rule) error {
	var problems *ValidationError
	report := func(field, message string) {
		if problems == nil {
			problems = validationError(field, message)
			return
		}
		problems.add(field, message)
	}
	if !identifierPattern.MatchString(rule.ID) {
		report("id", "必须是小写字母开头的 1-64 位小写字母、数字或连字符")
	}
	if strings.TrimSpace(rule.Name) == "" {
		report("name", "不能为空")
	}
	if strings.TrimSpace(rule.Version) == "" {
		report("version", "不能为空")
	}
	if len(rule.Hosts) == 0 {
		report("hosts", "至少声明一个可访问主机")
	}
	rule.Hosts = normalizeHosts(rule.Hosts)
	for _, host := range rule.Hosts {
		if !hostPattern.MatchString(host) {
			report("hosts", "主机格式无效: "+host)
		}
	}
	if rule.AssetScheme != "" && rule.AssetScheme != "http" && rule.AssetScheme != "https" {
		report("assetScheme", "只能是 http 或 https")
	}
	if rule.Headers != nil && headerProblem(rule.Headers) != "" {
		report("headers", headerProblem(rule.Headers))
	}
	if rule.ImageHeaders != nil && headerProblem(rule.ImageHeaders) != "" {
		report("imageHeaders", headerProblem(rule.ImageHeaders))
	}

	checkRequest := func(field string, request Request, tokens ...string) {
		if request.Method != "GET" {
			report(field+".request.method", "当前只支持 GET")
		}
		if request.URL == "" {
			report(field+".request.url", "不能为空")
		} else if err := validateURL(field+".request.url", request.URL, rule.Hosts, tokens, report); err != nil {
			return
		}
		if strings.Contains(request.URL, "?") || strings.Contains(request.URL, "#") {
			report(field+".request.url", "不要包含查询串或片段，请使用 query")
		}
		if request.Headers != nil {
			if problem := headerProblem(request.Headers); problem != "" {
				report(field+".request.headers", problem)
			}
		}
		for _, value := range request.Query {
			if err := validateTemplate(field+".request.query", value, tokens, report); err != nil {
				return
			}
		}
	}
	checkRequest("search", rule.Search.Request, "keyword", "page", "pageSize")
	if rule.Search.Items == "" {
		report("search.items", "不能为空")
	}
	if rule.Search.WorkKey == "" {
		report("search.workKey", "不能为空")
	}
	if rule.Search.Title == "" {
		report("search.title", "不能为空")
	}
	checkExpectation("search.expect", rule.Search.Expect, report)

	checkRequest("detail", rule.Detail.Request, "workKey")
	if rule.Detail.Title == "" {
		report("detail.title", "不能为空")
	}
	checkExpectation("detail.expect", rule.Detail.Expect, report)

	checkRequest("chapters", rule.Chapters.Request, "workKey")
	if rule.Chapters.Items == "" {
		report("chapters.items", "不能为空")
	}
	if rule.Chapters.Key == "" {
		report("chapters.key", "不能为空")
	}
	if rule.Chapters.Title == "" {
		report("chapters.title", "不能为空")
	}
	checkExpectation("chapters.expect", rule.Chapters.Expect, report)

	checkRequest("pages", rule.Pages.Request, "workKey", "chapterKey")
	if rule.Pages.Items == "" {
		report("pages.items", "不能为空")
	}
	if rule.Pages.Image == "" {
		report("pages.image", "不能为空")
	}
	checkExpectation("pages.expect", rule.Pages.Expect, report)

	if problems != nil {
		sort.Slice(problems.Fields, func(left, right int) bool { return problems.Fields[left].Field < problems.Fields[right].Field })
		return problems
	}
	return nil
}

func normalizeHosts(hosts []string) []string {
	normalized := make([]string, 0, len(hosts))
	seen := map[string]bool{}
	for _, host := range hosts {
		host = strings.ToLower(strings.TrimSpace(host))
		if host == "" || seen[host] {
			continue
		}
		seen[host] = true
		normalized = append(normalized, host)
	}
	sort.Strings(normalized)
	return normalized
}

func headerProblem(headers map[string]string) string {
	for name, value := range headers {
		if strings.TrimSpace(name) == "" {
			return "请求头名称不能为空"
		}
		if strings.ContainsAny(name, "\r\n") || strings.ContainsAny(value, "\r\n") {
			return "请求头不能包含换行"
		}
	}
	return ""
}

func validateURL(field, raw string, hosts []string, tokens []string, report func(string, string)) error {
	parsed, err := url.Parse(raw)
	if err != nil {
		report(field, "不是有效地址")
		return err
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		report(field, "必须是 HTTP(S) 地址")
		return fmt.Errorf("无效协议")
	}
	if !contains(hosts, strings.ToLower(parsed.Hostname())) {
		report(field, "主机 "+parsed.Hostname()+" 未在 hosts 中声明")
		return fmt.Errorf("主机未声明")
	}
	return validateTemplate(field, raw, tokens, report)
}

func validateTemplate(field, template string, tokens []string, report func(string, string)) error {
	for _, match := range placeholder.FindAllStringSubmatch(template, -1) {
		if !contains(tokens, match[1]) {
			report(field, "不支持占位符 {"+match[1]+"}，可用: "+strings.Join(tokens, ", "))
			return fmt.Errorf("未知占位符")
		}
	}
	if strings.Count(template, "{") != strings.Count(template, "}") {
		report(field, "占位符括号不匹配")
		return fmt.Errorf("括号不匹配")
	}
	return nil
}

func checkExpectation(field string, expect *Expectation, report func(string, string)) {
	if expect == nil {
		return
	}
	if expect.Path == "" {
		report(field+".path", "不能为空")
	}
	if len(expect.Equals) == 0 {
		report(field+".equals", "至少声明一个允许值")
	}
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

// Render 用实际值展开请求地址与查询参数。
// URL 中的占位符按路径转义；查询值按查询参数转义（由 url.Values 统一编码）。
func (request Request) Render(values map[string]string) (string, error) {
	renderedURL := placeholder.ReplaceAllStringFunc(request.URL, func(match string) string {
		name := match[1 : len(match)-1]
		return url.PathEscape(values[name])
	})
	parsed, err := url.Parse(renderedURL)
	if err != nil {
		return "", err
	}
	query := parsed.Query()
	keys := make([]string, 0, len(request.Query))
	for key := range request.Query {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		template := request.Query[key]
		value := placeholder.ReplaceAllStringFunc(template, func(match string) string {
			return values[match[1:len(match)-1]]
		})
		query.Set(key, value)
	}
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}
