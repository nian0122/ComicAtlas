package playbackproxy

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"mime"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"comicatlas.local/backend/internal/modules/anime/domain"
	"comicatlas.local/backend/internal/platform/outbound"
)

const (
	tokenVersion       byte = 1
	kindCandidate      byte = 'k'
	kindRoot           byte = 'r'
	kindChildRaw       byte = 'x'
	kindChildPlaylist  byte = 'p'
	tokenIDBytes            = 16
	tokenMACBytes           = 32
	tokenCandidateLen       = 1 + 1 + 8 + tokenIDBytes
	tokenChildLen           = tokenCandidateLen + tokenIDBytes
	maxTokenCharacters      = 512
)

type tokenClaims struct {
	Kind        byte
	Expires     time.Time
	ID          []byte
	ResourceKey []byte
}

type candidate struct {
	link     domain.StreamLink
	kind     string
	playable bool
	reason   string
	expires  time.Time
}

type sessionSubtitle struct {
	url     string
	lang    string
	format  string
	headers map[string]string
}

type session struct {
	id            string
	rawID         []byte
	protocol      string
	kind          string
	url           string
	headers       map[string]string
	subtitles     []sessionSubtitle
	expires       time.Time
	sem           chan struct{}
	mu            sync.Mutex
	resources     map[string]string
	resourceCount atomic.Int64
}

func (sess *session) acquire(ctx context.Context) error {
	select {
	case sess.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (sess *session) release() { <-sess.sem }

func randomTokenID() ([]byte, error) {
	id := make([]byte, tokenIDBytes)
	if _, err := rand.Read(id); err != nil {
		return nil, err
	}
	return id, nil
}

func (service *Service) signPayload(kind byte, expires time.Time, id, resourceKey []byte) string {
	payload := make([]byte, 0, tokenCandidateLen+len(resourceKey))
	payload = append(payload, tokenVersion, kind)
	var expiry [8]byte
	binary.BigEndian.PutUint64(expiry[:], uint64(expires.UnixNano()))
	payload = append(payload, expiry[:]...)
	payload = append(payload, id...)
	payload = append(payload, resourceKey...)
	mac := hmac.New(sha256.New, service.key)
	mac.Write(payload)
	token := append(payload, mac.Sum(nil)...)
	return base64.RawURLEncoding.EncodeToString(token)
}

func (service *Service) verifyToken(token string, now time.Time) (tokenClaims, error) {
	if token == "" || len(token) > maxTokenCharacters {
		return tokenClaims{}, ErrNotFound
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) < tokenCandidateLen+tokenMACBytes || len(raw) > tokenChildLen+tokenMACBytes {
		return tokenClaims{}, ErrNotFound
	}
	payload := raw[:len(raw)-tokenMACBytes]
	signature := raw[len(raw)-tokenMACBytes:]
	mac := hmac.New(sha256.New, service.key)
	mac.Write(payload)
	if !hmac.Equal(signature, mac.Sum(nil)) || payload[0] != tokenVersion {
		return tokenClaims{}, ErrNotFound
	}
	claims := tokenClaims{
		Kind:    payload[1],
		Expires: time.Unix(0, int64(binary.BigEndian.Uint64(payload[2:10]))),
		ID:      append([]byte(nil), payload[10:10+tokenIDBytes]...),
	}
	switch claims.Kind {
	case kindCandidate, kindRoot:
		if len(payload) != tokenCandidateLen {
			return tokenClaims{}, ErrNotFound
		}
	case kindChildRaw, kindChildPlaylist:
		if len(payload) != tokenChildLen {
			return tokenClaims{}, ErrNotFound
		}
		claims.ResourceKey = append([]byte(nil), payload[tokenCandidateLen:tokenChildLen]...)
	default:
		return tokenClaims{}, ErrNotFound
	}
	if !now.Before(claims.Expires) {
		return claims, ErrExpired
	}
	return claims, nil
}

func (service *Service) pruneLocked(now time.Time) {
	for id, stored := range service.candidates {
		if !now.Before(stored.expires) {
			delete(service.candidates, id)
		}
	}
	for id, stored := range service.sessions {
		if !now.Before(stored.expires) {
			service.totalResources -= int(stored.resourceCount.Load())
			if service.totalResources < 0 {
				service.totalResources = 0
			}
			delete(service.sessions, id)
		}
	}
}

// prune 在 Serve 与创建路径惰性清理过期候选/会话，释放会话资源表占用的内存配额。
func (service *Service) prune(now time.Time) {
	service.mu.Lock()
	service.pruneLocked(now)
	service.mu.Unlock()
}

type candidateWork struct {
	link     domain.StreamLink
	kind     string
	playable bool
	reason   string
	probe    bool
}

type probeOutcome struct {
	playable bool
	reason   string
}

// CreateCandidates 探活线路并保存为短时内存候选，返回的候选只含元数据与不可猜测的 HMAC id。
func (service *Service) CreateCandidates(ctx context.Context, links []domain.StreamLink) []domain.StreamCandidate {
	now := service.now()
	work := make([]candidateWork, len(links))
	for index, link := range links {
		normalized := normalizeLink(link)
		work[index] = candidateWork{link: normalized, kind: "other", reason: "unsupported"}
		switch normalized.Type {
		case "hls":
			work[index].kind = "hls"
		case "mp4", "webm":
			work[index].kind = "file"
		default:
			continue
		}
		parsed, err := url.Parse(normalized.URL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
			continue
		}
		work[index].probe = true
	}
	outcomes := make([]probeOutcome, len(work))
	semaphore := make(chan struct{}, service.parallelProbes)
	var wait sync.WaitGroup
	for index := range work {
		if !work[index].probe {
			continue
		}
		wait.Add(1)
		go func(position int) {
			defer wait.Done()
			select {
			case semaphore <- struct{}{}:
			case <-ctx.Done():
				outcomes[position] = probeOutcome{reason: "upstream_unreachable"}
				return
			}
			defer func() { <-semaphore }()
			probeCtx, cancel := context.WithTimeout(ctx, service.probeTimeout)
			defer cancel()
			outcomes[position] = service.probe(probeCtx, work[position].link, work[position].kind)
		}(index)
	}
	wait.Wait()

	service.mu.Lock()
	service.pruneLocked(now)
	defer service.mu.Unlock()
	candidates := make([]domain.StreamCandidate, 0, len(work))
	for index := range work {
		entry := work[index]
		if entry.probe {
			entry.playable = outcomes[index].playable
			entry.reason = outcomes[index].reason
		}
		id, err := randomTokenID()
		if err != nil {
			continue
		}
		expires := now.Add(service.candidateTTL)
		idHex := hex.EncodeToString(id)
		service.candidates[idHex] = &candidate{
			link: entry.link, kind: entry.kind, playable: entry.playable, reason: entry.reason, expires: expires,
		}
		var quality *int
		if entry.link.Quality != nil {
			value := *entry.link.Quality
			quality = &value
		}
		candidates = append(candidates, domain.StreamCandidate{
			ID: service.signPayload(kindCandidate, expires, id, nil), Source: entry.link.Source,
			Quality: quality, Type: entry.link.Type, Playable: entry.playable, Reason: entry.reason,
		})
	}
	return candidates
}

func normalizeLink(link domain.StreamLink) domain.StreamLink {
	normalized := link
	normalized.Type = strings.ToLower(strings.TrimSpace(link.Type))
	normalized.URL = strings.TrimSpace(link.URL)
	normalized.Headers = streamingHeaders(link.Headers, link.Referer)
	normalized.Subtitles = append([]domain.Subtitle(nil), link.Subtitles...)
	return normalized
}

func (service *Service) probe(ctx context.Context, link domain.StreamLink, kind string) probeOutcome {
	if kind == "hls" {
		fetched, err := service.client.Get(ctx, link.URL, link.Headers)
		if err != nil {
			return classifyProbeError(err)
		}
		if fetched.Status < 200 || fetched.Status >= 300 {
			return probeOutcome{reason: "upstream_unreachable"}
		}
		if !bytes.Contains(fetched.Body, []byte("#EXTM3U")) {
			return probeOutcome{reason: "unsupported"}
		}
		return probeOutcome{playable: true}
	}
	stream, err := service.client.OpenStream(ctx, outbound.StreamRequest{Method: http.MethodHead, URL: link.URL, Headers: link.Headers, Limit: -1})
	if err != nil {
		return classifyProbeError(err)
	}
	status := stream.Status
	contentType := stream.Header.Get("Content-Type")
	_ = stream.Close()
	if status >= 200 && status < 300 {
		if playableContentType(contentType) {
			return probeOutcome{playable: true}
		}
	} else if status != http.StatusMethodNotAllowed && status != http.StatusNotImplemented &&
		status != http.StatusForbidden && status != http.StatusBadRequest {
		return probeOutcome{reason: "upstream_unreachable"}
	}
	headers := cloneHeaders(link.Headers)
	headers["Range"] = "bytes=0-0"
	headers["Accept-Encoding"] = "identity"
	stream, err = service.client.OpenStream(ctx, outbound.StreamRequest{Method: http.MethodGet, URL: link.URL, Headers: headers, Limit: -1})
	if err != nil {
		return classifyProbeError(err)
	}
	status = stream.Status
	contentType = stream.Header.Get("Content-Type")
	_ = stream.Close()
	if status == http.StatusRequestedRangeNotSatisfiable {
		return probeOutcome{reason: "unsupported"}
	}
	if status != http.StatusOK && status != http.StatusPartialContent {
		return probeOutcome{reason: "upstream_unreachable"}
	}
	if !playableContentType(contentType) {
		return probeOutcome{reason: "unsupported"}
	}
	return probeOutcome{playable: true}
}

func classifyProbeError(err error) probeOutcome {
	var networkError net.Error
	switch {
	case errors.Is(err, outbound.ErrRestricted):
		return probeOutcome{reason: "restricted"}
	case errors.Is(err, context.DeadlineExceeded):
		return probeOutcome{reason: "upstream_timeout"}
	case errors.As(err, &networkError) && networkError.Timeout():
		return probeOutcome{reason: "upstream_timeout"}
	default:
		return probeOutcome{reason: "upstream_unreachable"}
	}
}

func playableContentType(value string) bool {
	if strings.TrimSpace(value) == "" {
		return false
	}
	mediaType, _, err := mime.ParseMediaType(value)
	if err != nil {
		mediaType = strings.ToLower(strings.TrimSpace(strings.Split(value, ";")[0]))
	}
	mediaType = strings.ToLower(mediaType)
	if strings.HasPrefix(mediaType, "video/") || strings.HasPrefix(mediaType, "audio/") {
		return true
	}
	switch mediaType {
	case "application/octet-stream", "binary/octet-stream", "application/mp4", "application/webm", "application/ogg", "application/x-matroska":
		return true
	}
	return false
}

// CreatePlayback 为可播候选创建内存会话并返回根 token 与支持的字幕代理地址。
func (service *Service) CreatePlayback(ctx context.Context, candidateID string) (domain.Playback, error) {
	now := service.now()
	claims, err := service.verifyToken(candidateID, now)
	if err != nil {
		return domain.Playback{}, err
	}
	if claims.Kind != kindCandidate {
		return domain.Playback{}, ErrNotFound
	}
	idHex := hex.EncodeToString(claims.ID)
	_ = ctx
	sessionID, err := randomTokenID()
	if err != nil {
		return domain.Playback{}, errors.New("播放会话初始化失败")
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	service.pruneLocked(now)
	stored, exists := service.candidates[idHex]
	if !exists {
		return domain.Playback{}, ErrNotFound
	}
	if !now.Before(stored.expires) {
		delete(service.candidates, idHex)
		return domain.Playback{}, ErrExpired
	}
	if !stored.playable {
		return domain.Playback{}, ErrNotPlayable
	}
	link := stored.link
	kind := stored.kind
	protocol := "file"
	if kind == "hls" {
		protocol = "hls"
	}
	headers := streamingHeaders(link.Headers, link.Referer)
	subtitles := supportedSubtitles(link)
	expires := now.Add(service.sessionTTL)
	if len(service.sessions) >= service.maxSessions {
		return domain.Playback{}, ErrLimit
	}
	created := &session{
		id: hex.EncodeToString(sessionID), rawID: sessionID, protocol: protocol, kind: kind,
		url: link.URL, headers: headers, subtitles: subtitles, expires: expires,
		sem: make(chan struct{}, service.maxConcurrency), resources: map[string]string{},
	}
	rootToken := service.signPayload(kindRoot, expires, sessionID, nil)
	service.sessions[created.id] = created
	playbackURL := service.playbackPath + "/" + rootToken
	views := make([]domain.PlaybackSubtitle, 0, len(subtitles))
	// 代理字幕响应统一为 WebVTT，对前端固定声明 vtt。
	for index, subtitle := range subtitles {
		views = append(views, domain.PlaybackSubtitle{
			URL: playbackURL + "/sub/" + itoa(index), Lang: subtitle.lang, Format: "vtt",
		})
	}
	return domain.Playback{PlaybackURL: playbackURL, Protocol: protocol, Subtitles: views}, nil
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	var digits [20]byte
	position := len(digits)
	for value > 0 {
		position--
		digits[position] = byte('0' + value%10)
		value /= 10
	}
	return string(digits[position:])
}

func subtitleFormat(format, rawURL string) (string, bool) {
	normalized := strings.ToLower(strings.TrimSpace(format))
	if normalized == "" {
		if parsed, err := url.Parse(rawURL); err == nil {
			normalized = strings.TrimPrefix(strings.ToLower(path.Ext(parsed.Path)), ".")
		}
	}
	switch normalized {
	case "vtt":
		return "vtt", true
	case "srt":
		return "srt", true
	default:
		return "", false
	}
}

func supportedSubtitles(link domain.StreamLink) []sessionSubtitle {
	baseHeaders := streamingHeaders(link.Headers, link.Referer)
	supported := make([]sessionSubtitle, 0, len(link.Subtitles))
	for _, subtitle := range link.Subtitles {
		format, ok := subtitleFormat(subtitle.Format, subtitle.URL)
		if !ok || strings.TrimSpace(subtitle.URL) == "" {
			continue
		}
		parsed, err := url.Parse(subtitle.URL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
			continue
		}
		headers := cloneHeaders(baseHeaders)
		for name, value := range subtitle.Headers {
			headers[name] = value
		}
		if !hasHeader(headers, "Referer") && link.Referer != "" {
			headers["Referer"] = link.Referer
		}
		supported = append(supported, sessionSubtitle{url: subtitle.URL, lang: subTitleLang(subtitle.Lang), format: format, headers: headers})
	}
	return supported
}

func subTitleLang(lang string) string { return strings.TrimSpace(lang) }

func (service *Service) childToken(sess *session, target string, playlist bool) (string, error) {
	if !service.now().Before(sess.expires) {
		return "", ErrExpired
	}
	kind := kindChildRaw
	if playlist {
		kind = kindChildPlaylist
	}
	mac := hmac.New(sha256.New, service.key)
	mac.Write([]byte("resource"))
	mac.Write([]byte{kind})
	mac.Write(sess.rawID)
	mac.Write([]byte(target))
	resourceKey := mac.Sum(nil)[:tokenIDBytes]
	mapKey := string(kind) + ":" + hex.EncodeToString(resourceKey)
	sess.mu.Lock()
	if sess.resources == nil {
		sess.resources = map[string]string{}
	}
	if _, exists := sess.resources[mapKey]; !exists {
		if len(sess.resources) >= maxSessionResources {
			sess.mu.Unlock()
			return "", errors.New("播放会话资源数量超出上限")
		}
		service.mu.Lock()
		current, active := service.sessions[sess.id]
		if !active || current != sess || !service.now().Before(sess.expires) {
			service.mu.Unlock()
			sess.mu.Unlock()
			return "", ErrExpired
		}
		if service.totalResources >= service.maxTotalResources {
			service.mu.Unlock()
			sess.mu.Unlock()
			return "", ErrLimit
		}
		service.totalResources++
		sess.resources[mapKey] = target
		sess.resourceCount.Add(1)
		service.mu.Unlock()
	}
	sess.mu.Unlock()
	return service.signPayload(kind, sess.expires, sess.rawID, resourceKey), nil
}
