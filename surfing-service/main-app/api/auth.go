package api

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
)

const (
	cookieState   = "surf_oauth_state"
	cookieSession = "surf_session"
	stateTTL      = 10 * time.Minute
	sessionTTL    = 24 * time.Hour
	roleAdmin     = "admin"
)

type oidcConfig struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURL  string
	AppPublicURL string
	Enabled      bool
}

type AuthUser struct {
	Sub               string   `json:"sub"`
	PreferredUsername string   `json:"preferred_username"`
	Email             string   `json:"email"`
	Name              string   `json:"name"`
	Roles             []string `json:"roles"`
	IsAdmin           bool     `json:"is_admin"`
}

type oidcService struct {
	cfg      oidcConfig
	provider *oidc.Provider
	verifier *oidc.IDTokenVerifier
	oauth    oauth2.Config
}

var authSvc *oidcService

func oidcConfigFromEnv() oidcConfig {
	issuer := strings.TrimSpace(os.Getenv("OIDC_ISSUER"))
	if issuer == "" {
		base := strings.TrimRight(os.Getenv("KEYCLOAK_URL"), "/")
		realm := envOrDefault("KEYCLOAK_REALM", "dasmlab")
		if base != "" {
			issuer = base + "/realms/" + realm
		}
	}
	appURL := strings.TrimRight(os.Getenv("APP_PUBLIC_URL"), "/")
	redirect := strings.TrimSpace(os.Getenv("OIDC_REDIRECT_URI"))
	if redirect == "" && appURL != "" {
		redirect = appURL + "/api/surfing/auth/callback"
	}
	cfg := oidcConfig{
		Issuer:       issuer,
		ClientID:     envOrDefault("OIDC_CLIENT_ID", "dasmlab-home"),
		ClientSecret: strings.TrimSpace(os.Getenv("OIDC_CLIENT_SECRET")),
		RedirectURL:  redirect,
		AppPublicURL: appURL,
	}
	cfg.Enabled = cfg.Issuer != "" && cfg.ClientID != "" && cfg.ClientSecret != "" && cfg.RedirectURL != ""
	return cfg
}

func oidcHTTPClient() *http.Client {
	// OpenShift ingress uses a cluster-local CA not in public trust stores.
	skip := strings.EqualFold(os.Getenv("OIDC_INSECURE_SKIP_VERIFY"), "true") ||
		os.Getenv("OIDC_INSECURE_SKIP_VERIFY") == "1"
	if !skip {
		return http.DefaultClient
	}
	return &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // lab/cluster ingress CA
		},
	}
}

func initAuth() error {
	cfg := oidcConfigFromEnv()
	svc := &oidcService{cfg: cfg}
	if !cfg.Enabled {
		authSvc = svc
		log.Info("OIDC: disabled (set KEYCLOAK_URL + OIDC_CLIENT_SECRET + APP_PUBLIC_URL)")
		return nil
	}
	ctx := oidc.ClientContext(context.Background(), oidcHTTPClient())
	provider, err := oidc.NewProvider(ctx, cfg.Issuer)
	if err != nil {
		return fmt.Errorf("oidc provider: %w", err)
	}
	svc.provider = provider
	svc.verifier = provider.Verifier(&oidc.Config{ClientID: cfg.ClientID})
	svc.oauth = oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURL,
		Endpoint:     provider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
	}
	authSvc = svc
	log.Infof("OIDC: enabled issuer=%s client=%s", cfg.Issuer, cfg.ClientID)
	return nil
}

func (s *oidcService) enabled() bool { return s != nil && s.cfg.Enabled }

func AuthConfig(c *gin.Context) {
	if authSvc == nil {
		c.JSON(http.StatusOK, gin.H{"enabled": false})
		return
	}
	origin := requestAppOrigin(c)
	c.JSON(http.StatusOK, gin.H{
		"enabled":        authSvc.enabled(),
		"issuer":         authSvc.cfg.Issuer,
		"client_id":      authSvc.cfg.ClientID,
		"redirect_uri":   oauthRedirectURI(origin),
		"app_public_url": origin,
		"login_path":     "/auth/login",
		"logout_path":    "/auth/logout",
	})
}

func AuthLogin(c *gin.Context) {
	if authSvc == nil || !authSvc.enabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "OIDC not configured"})
		return
	}
	origin := requestAppOrigin(c)
	state, err := randomString(24)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "state"})
		return
	}
	token, err := signOAuthState(state, time.Now().Add(stateTTL), origin)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "state sign"})
		return
	}
	setAuthCookie(c, cookieState, token, int(stateTTL.Seconds()))
	cfg := authSvc.oauth
	cfg.RedirectURL = oauthRedirectURI(origin)
	c.Redirect(http.StatusFound, cfg.AuthCodeURL(state, oauth2.AccessTypeOffline))
}

func AuthCallback(c *gin.Context) {
	if authSvc == nil || !authSvc.enabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "OIDC not configured"})
		return
	}
	state := c.Query("state")
	cookie, _ := c.Cookie(cookieState)
	if state == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid oauth state", "detail": "missing state query"})
		return
	}
	if cookie == "" {
		originHint := requestAppOrigin(c)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "invalid oauth state",
			"detail": "missing state cookie — start Sign in again from " + originHint + " (same tab / host; not a stale tab)",
		})
		return
	}
	ok, origin := verifyOAuthState(cookie, state)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "invalid oauth state",
			"detail": "state cookie mismatch or expired — try Sign in once more",
		})
		return
	}
	if origin == "" {
		origin = requestAppOrigin(c)
	}
	code := c.Query("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing code"})
		return
	}
	cfg := authSvc.oauth
	cfg.RedirectURL = oauthRedirectURI(origin)
	tok, err := cfg.Exchange(oidc.ClientContext(c.Request.Context(), oidcHTTPClient()), code)
	if err != nil {
		log.Warnf("OIDC token exchange failed: %v", err)
		authCallbackError(c, http.StatusBadRequest, "token exchange failed", err.Error(), origin)
		return
	}
	rawID, okTok := tok.Extra("id_token").(string)
	if !okTok || rawID == "" {
		authCallbackError(c, http.StatusBadRequest, "missing id_token", "", origin)
		return
	}
	idTok, err := authSvc.verifier.Verify(c.Request.Context(), rawID)
	if err != nil {
		authCallbackError(c, http.StatusUnauthorized, "invalid id_token", err.Error(), origin)
		return
	}
	var claims map[string]any
	_ = idTok.Claims(&claims)
	user := userFromClaims(claims, authSvc.cfg.ClientID)
	// Access token often carries client roles when the ID token mapper is incomplete.
	if accessClaims := jwtPayloadUnverified(tok.AccessToken); accessClaims != nil {
		mergeRolesIntoUser(&user, accessClaims, authSvc.cfg.ClientID)
	}
	applyOwnerUsernames(&user)
	// Session cookie must stay small: stuffing the JWT made nginx return HTML 502
	// ("upstream sent too big header") on the browser callback redirect.
	payload, _ := json.Marshal(map[string]any{
		"user": user,
	})
	setAuthCookie(c, cookieSession, base64.RawURLEncoding.EncodeToString(payload), int(sessionTTL.Seconds()))
	setAuthCookie(c, cookieState, "", -1)
	emitLoginOnce(c, user)
	dest := origin
	if dest == "" {
		dest = authSvc.cfg.AppPublicURL
	}
	if dest == "" {
		dest = "/"
		c.Redirect(http.StatusFound, dest)
		return
	}
	c.Redirect(http.StatusFound, dest+"/#/surfing")
}

// authCallbackError responds to OAuth callback failures. Prefer 4xx (not 502) so
// nginx does not replace the body with its generic Bad Gateway page; browsers get
// a short HTML retry page instead of raw JSON.
func authCallbackError(c *gin.Context, status int, errMsg, detail, origin string) {
	if origin == "" {
		origin = requestAppOrigin(c)
	}
	if origin == "" && authSvc != nil {
		origin = authSvc.cfg.AppPublicURL
	}
	accept := c.GetHeader("Accept")
	wantsHTML := strings.Contains(accept, "text/html") || accept == "" || strings.Contains(accept, "*/*")
	if wantsHTML && !strings.Contains(accept, "application/json") {
		retry := origin
		if retry == "" {
			retry = "/"
		} else {
			retry = strings.TrimRight(retry, "/") + "/#/surfing"
		}
		body := fmt.Sprintf(
			`<!DOCTYPE html><html><head><meta charset="utf-8"><title>Sign-in failed</title>
<meta name="viewport" content="width=device-width, initial-scale=1">
<style>body{font-family:system-ui,sans-serif;max-width:32rem;margin:3rem auto;padding:0 1rem;line-height:1.5}
a{color:#0b5}code{font-size:.9em;word-break:break-word}</style></head><body>
<h1>Sign-in failed</h1><p>%s</p>%s<p><a href="%s">Back to Surfing</a> · <a href="/api/surfing/auth/login">Try Sign in again</a></p>
</body></html>`,
			html.EscapeString(errMsg),
			func() string {
				if detail == "" {
					return ""
				}
				return "<p><code>" + html.EscapeString(detail) + "</code></p>"
			}(),
			html.EscapeString(retry),
		)
		c.Data(status, "text/html; charset=utf-8", []byte(body))
		return
	}
	out := gin.H{"error": errMsg}
	if detail != "" {
		out["detail"] = detail
	}
	c.JSON(status, out)
}

func AuthLogout(c *gin.Context) {
	setAuthCookie(c, cookieSession, "", -1)
	setAuthCookie(c, cookieActLogin, "", -1)
	origin := requestAppOrigin(c)
	if origin == "" && authSvc != nil {
		origin = authSvc.cfg.AppPublicURL
	}
	// Keycloak post_logout_redirect_uri must match Valid Post Logout Redirect URIs.
	// Use origin+"/" (no hash fragment) — same as mock-me / interview-me. Fragments
	// in this param are rejected or mangled ("/#surfing" → Invalid redirect uri).
	postLogout := strings.TrimRight(origin, "/") + "/"
	dest := postLogout
	if origin == "" {
		dest = "/"
	}
	if authSvc != nil && authSvc.enabled() && origin != "" {
		end := strings.TrimRight(authSvc.cfg.Issuer, "/") + "/protocol/openid-connect/logout"
		u, _ := url.Parse(end)
		q := u.Query()
		q.Set("post_logout_redirect_uri", postLogout)
		q.Set("client_id", authSvc.cfg.ClientID)
		u.RawQuery = q.Encode()
		c.Redirect(http.StatusFound, u.String())
		return
	}
	c.Redirect(http.StatusFound, dest)
}

func AuthMe(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		c.JSON(http.StatusOK, gin.H{"authenticated": false, "oidc_enabled": authSvc != nil && authSvc.enabled()})
		return
	}
	emitLoginOnce(c, user)
	managed := managedSpaceIDs(user)
	c.JSON(http.StatusOK, gin.H{
		"authenticated":     true,
		"oidc_enabled":      true,
		"user":              user,
		"can_view_activity": canViewActivity(user) && user.IsAdmin,
		"managed_space_ids": managed,
	})
}

func managedSpaceIDs(u AuthUser) []string {
	spaceMu.RLock()
	defer spaceMu.RUnlock()
	ids := make([]string, 0)
	for _, s := range spaceStore {
		if canManageSpace(u, s) {
			ids = append(ids, s.ID)
		}
	}
	return ids
}

func currentUser(c *gin.Context) (AuthUser, bool) {
	raw, err := c.Cookie(cookieSession)
	if err != nil || raw == "" {
		return AuthUser{}, false
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return AuthUser{}, false
	}
	var wrap struct {
		User AuthUser `json:"user"`
	}
	if err := json.Unmarshal(decoded, &wrap); err != nil {
		return AuthUser{}, false
	}
	if wrap.User.Sub == "" {
		return AuthUser{}, false
	}
	// Owner usernames apply on every request so old sessions pick up OIDC_OWNER_USERNAMES
	// without forcing a re-login (roles in the cookie may still be empty).
	applyOwnerUsernames(&wrap.User)
	return wrap.User, true
}

func isOwner(c *gin.Context) bool {
	u, ok := currentUser(c)
	return ok && u.IsAdmin
}

func userFromClaims(claims map[string]any, clientID string) AuthUser {
	u := AuthUser{
		Sub:               strClaim(claims, "sub"),
		PreferredUsername: strClaim(claims, "preferred_username"),
		Email:             strClaim(claims, "email"),
		Name:              strClaim(claims, "name"),
	}
	mergeRolesIntoUser(&u, claims, clientID)
	return u
}

func mergeRolesIntoUser(u *AuthUser, claims map[string]any, clientID string) {
	if u == nil || claims == nil {
		return
	}
	seen := map[string]bool{}
	for _, r := range u.Roles {
		seen[strings.ToLower(r)] = true
	}
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		key := strings.ToLower(s)
		if seen[key] {
			return
		}
		seen[key] = true
		u.Roles = append(u.Roles, s)
		if key == roleAdmin {
			u.IsAdmin = true
		}
	}
	if ra, ok := claims["resource_access"].(map[string]any); ok {
		if client, ok := ra[clientID].(map[string]any); ok {
			if roles, ok := client["roles"].([]any); ok {
				for _, r := range roles {
					if s, ok := r.(string); ok {
						add(s)
					}
				}
			}
		}
	}
	if realm, ok := claims["realm_access"].(map[string]any); ok {
		if roles, ok := realm["roles"].([]any); ok {
			for _, r := range roles {
				if s, ok := r.(string); ok {
					add(s)
				}
			}
		}
	}
}

// applyOwnerUsernames marks configured usernames as album owners (admin).
// Env OIDC_OWNER_USERNAMES=dasm,alice — comma-separated preferred_username values.
func applyOwnerUsernames(u *AuthUser) {
	if u == nil {
		return
	}
	raw := strings.TrimSpace(os.Getenv("OIDC_OWNER_USERNAMES"))
	if raw == "" {
		raw = "dasm" // golden-path default for dasmlab.org
	}
	uname := strings.ToLower(strings.TrimSpace(u.PreferredUsername))
	if uname == "" {
		return
	}
	for _, part := range strings.Split(raw, ",") {
		if strings.ToLower(strings.TrimSpace(part)) == uname {
			u.IsAdmin = true
			return
		}
	}
}

// jwtPayloadUnverified decodes a JWT payload without verifying the signature.
// Only used after oauth2.Exchange already validated the token with Keycloak.
func jwtPayloadUnverified(raw string) map[string]any {
	parts := strings.Split(raw, ".")
	if len(parts) < 2 {
		return nil
	}
	payload := parts[1]
	// JWT uses base64url without padding.
	b, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		// try with padding
		b, err = base64.URLEncoding.DecodeString(payload)
		if err != nil {
			return nil
		}
	}
	var claims map[string]any
	if err := json.Unmarshal(b, &claims); err != nil {
		return nil
	}
	return claims
}

func strClaim(m map[string]any, k string) string {
	if v, ok := m[k].(string); ok {
		return v
	}
	return ""
}

func cookieSecure(c *gin.Context) bool {
	// Prefer APP_PUBLIC_URL — nginx often forwards X-Forwarded-Proto=http to the pod.
	if authSvc != nil && strings.HasPrefix(authSvc.cfg.AppPublicURL, "https://") {
		return true
	}
	return c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https")
}

func setAuthCookie(c *gin.Context, name, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   cookieSecure(c),
		SameSite: http.SameSiteLaxMode,
	})
}

var previewHomeHostRE = regexp.MustCompile(`(?i)^dev-[a-z0-9-]+-dasmlab-home\.apps\.2026-prod-1\.ocp\.dasmlab\.org$`)

// requestAppOrigin returns the browser-facing origin (scheme://host) for this request.
// Shared surfing serves both dasmlab.org and per-developer preview FE hosts via nginx proxy.
func requestAppOrigin(c *gin.Context) string {
	host := strings.TrimSpace(c.GetHeader("X-Forwarded-Host"))
	if host == "" {
		host = strings.TrimSpace(c.Request.Host)
	}
	if i := strings.IndexByte(host, ','); i >= 0 {
		host = strings.TrimSpace(host[:i])
	}
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		if authSvc != nil {
			return authSvc.cfg.AppPublicURL
		}
		return ""
	}
	proto := strings.TrimSpace(c.GetHeader("X-Forwarded-Proto"))
	if i := strings.IndexByte(proto, ','); i >= 0 {
		proto = strings.TrimSpace(proto[:i])
	}
	// Edge TLS (OpenShift route / HAProxy) often reaches the pod as plain HTTP, so
	// nginx $scheme is http. Known public hosts are HTTPS-only — force https.
	if previewHomeHostRE.MatchString(host) || host == "dasmlab.org" || host == "www.dasmlab.org" {
		proto = "https"
	} else if proto == "" {
		if c.Request.TLS != nil {
			proto = "https"
		} else if authSvc != nil && strings.HasPrefix(authSvc.cfg.AppPublicURL, "https://") {
			proto = "https"
		} else {
			proto = "http"
		}
	}
	origin := strings.TrimRight(proto+"://"+host, "/")
	if !allowedAppOrigin(origin) {
		if authSvc != nil && authSvc.cfg.AppPublicURL != "" {
			return authSvc.cfg.AppPublicURL
		}
		return ""
	}
	return origin
}

func allowedAppOrigin(origin string) bool {
	o := strings.TrimRight(strings.ToLower(origin), "/")
	if o == "" {
		return false
	}
	if authSvc != nil && authSvc.cfg.AppPublicURL != "" && o == strings.TrimRight(strings.ToLower(authSvc.cfg.AppPublicURL), "/") {
		return true
	}
	for _, extra := range strings.Split(os.Getenv("OIDC_ALLOWED_ORIGINS"), ",") {
		extra = strings.TrimRight(strings.ToLower(strings.TrimSpace(extra)), "/")
		if extra != "" && extra == o {
			return true
		}
	}
	switch o {
	case "https://dasmlab.org", "https://www.dasmlab.org":
		return true
	}
	u, err := url.Parse(o)
	if err != nil || u.Host == "" {
		return false
	}
	return previewHomeHostRE.MatchString(u.Host)
}

func oauthRedirectURI(origin string) string {
	origin = strings.TrimRight(origin, "/")
	if origin == "" && authSvc != nil {
		return authSvc.cfg.RedirectURL
	}
	return origin + "/api/surfing/auth/callback"
}

// signOAuthState builds a cookie that survives Recreate rollouts / multi-replica
// (no in-memory map). Format: base64url(state|exp|origin|mac).
func signOAuthState(state string, exp time.Time, origin string) (string, error) {
	if authSvc == nil || authSvc.cfg.ClientSecret == "" {
		return "", fmt.Errorf("no signing secret")
	}
	expStr := strconv.FormatInt(exp.Unix(), 10)
	origin = strings.TrimRight(origin, "/")
	payload := state + "|" + expStr + "|" + origin
	mac := hmac.New(sha256.New, []byte(authSvc.cfg.ClientSecret))
	_, _ = mac.Write([]byte(payload))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return base64.RawURLEncoding.EncodeToString([]byte(payload + "|" + sig)), nil
}

// verifyOAuthState checks the signed cookie and returns the login origin (may be empty for legacy cookies).
func verifyOAuthState(cookieVal, stateQuery string) (bool, string) {
	raw, err := base64.RawURLEncoding.DecodeString(cookieVal)
	if err != nil {
		// Legacy: plain state cookie from older builds (equality only).
		return cookieVal == stateQuery, ""
	}
	parts := strings.Split(string(raw), "|")
	// New: state|exp|origin|sig  Legacy signed: state|exp|sig
	if len(parts) != 3 && len(parts) != 4 {
		return cookieVal == stateQuery, ""
	}
	var state, expStr, origin, sig string
	if len(parts) == 4 {
		state, expStr, origin, sig = parts[0], parts[1], parts[2], parts[3]
	} else {
		state, expStr, sig = parts[0], parts[1], parts[2]
	}
	if state == "" || state != stateQuery {
		return false, ""
	}
	expUnix, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || time.Now().Unix() > expUnix {
		return false, ""
	}
	if authSvc == nil || authSvc.cfg.ClientSecret == "" {
		return false, ""
	}
	payload := state + "|" + expStr
	if len(parts) == 4 {
		payload = state + "|" + expStr + "|" + origin
	}
	mac := hmac.New(sha256.New, []byte(authSvc.cfg.ClientSecret))
	_, _ = mac.Write([]byte(payload))
	want := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(want), []byte(sig)) {
		return false, ""
	}
	if origin != "" && !allowedAppOrigin(origin) {
		return false, ""
	}
	return true, origin
}

func randomString(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func oidcBypass(c *gin.Context) bool {
	if authSvc == nil || !authSvc.enabled() {
		return true
	}
	// In-pod rescue / ops: curl to 127.0.0.1 bypasses OIDC (never exposed publicly).
	if ip := c.ClientIP(); ip == "127.0.0.1" || ip == "::1" {
		return true
	}
	return false
}

// RequireOwner keeps site-admin semantics for legacy callers (activity, etc.).
func RequireOwner() gin.HandlerFunc {
	return RequireSiteAdmin()
}

// RequireSiteAdmin allows only site admins (admin role / OIDC_OWNER_USERNAMES).
func RequireSiteAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if oidcBypass(c) {
			c.Next()
			return
		}
		u, ok := currentUser(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "sign in required"})
			return
		}
		if !u.IsAdmin {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "admin role required"})
			return
		}
		c.Next()
	}
}

// RequireAuthenticated requires any signed-in OIDC user.
func RequireAuthenticated() gin.HandlerFunc {
	return func(c *gin.Context) {
		if oidcBypass(c) {
			c.Next()
			return
		}
		if _, ok := currentUser(c); !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "sign in required"})
			return
		}
		c.Next()
	}
}

// RequireDayManager allows site admin or the owner of the day's space (:id param).
func RequireDayManager() gin.HandlerFunc {
	return func(c *gin.Context) {
		if oidcBypass(c) {
			c.Next()
			return
		}
		u, ok := currentUser(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "sign in required"})
			return
		}
		if u.IsAdmin {
			c.Next()
			return
		}
		dayID := c.Param("id")
		if dayID == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "day id required"})
			return
		}
		storeMu.RLock()
		day, exists := dayStore[dayID]
		storeMu.RUnlock()
		if !exists {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "day not found"})
			return
		}
		if !canManageSpaceID(u, day.SpaceID) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "not allowed to manage this album"})
			return
		}
		c.Next()
	}
}

func canManageDayContext(c *gin.Context, dayID string) bool {
	if oidcBypass(c) {
		return true
	}
	u, ok := currentUser(c)
	if !ok {
		return false
	}
	if u.IsAdmin {
		return true
	}
	storeMu.RLock()
	day, exists := dayStore[dayID]
	storeMu.RUnlock()
	if !exists {
		return false
	}
	return canManageSpaceID(u, day.SpaceID)
}
