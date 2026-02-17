package web

import (
	"context"
	"net/http"
	"strings"
)

type route struct {
	method     string
	pattern    string
	public     bool
	permission string
	handler    http.HandlerFunc
}

// Router performs lightweight method/path matching without external deps.
type Router struct {
	routes []route
}

// NewRouter creates an empty router.
func NewRouter() *Router {
	return &Router{routes: make([]route, 0)}
}

// Register adds route definition.
func (r *Router) Register(method, pattern string, public bool, permission string, handler http.HandlerFunc) {
	r.routes = append(r.routes, route{
		method:     strings.ToUpper(method),
		pattern:    cleanPattern(pattern),
		public:     public,
		permission: permission,
		handler:    handler,
	})
}

// ServeHTTP dispatches requests by method and path.
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	path := cleanPattern(req.URL.Path)
	method := strings.ToUpper(req.Method)

	for _, rt := range r.routes {
		if rt.method != method {
			continue
		}

		params, ok := match(rt.pattern, path)
		if !ok {
			continue
		}

		ctx := context.WithValue(req.Context(), routeContextKey{}, routeContext{
			public:     rt.public,
			permission: rt.permission,
			params:     params,
		})
		rt.handler(w, req.WithContext(ctx))
		return
	}

	http.NotFound(w, req)
}

// MatchInfo resolves route policy by method and path.
func (r *Router) MatchInfo(method, path string) (public bool, permission string, found bool) {
	method = strings.ToUpper(method)
	path = cleanPattern(path)
	for _, rt := range r.routes {
		if rt.method != method {
			continue
		}
		if _, ok := match(rt.pattern, path); !ok {
			continue
		}
		return rt.public, rt.permission, true
	}
	return false, "", false
}

type routeContext struct {
	public     bool
	permission string
	params     map[string]string
}

type routeContextKey struct{}

// IsPublicRoute returns true when current route does not require auth.
func IsPublicRoute(ctx context.Context) bool {
	info, ok := ctx.Value(routeContextKey{}).(routeContext)
	if !ok {
		return false
	}
	return info.public
}

// RequiredPermission returns the permission required by the current route.
func RequiredPermission(ctx context.Context) string {
	info, ok := ctx.Value(routeContextKey{}).(routeContext)
	if !ok {
		return ""
	}
	return info.permission
}

// PathParam reads path parameter value from context.
func PathParam(ctx context.Context, key string) string {
	info, ok := ctx.Value(routeContextKey{}).(routeContext)
	if !ok {
		return ""
	}
	return info.params[key]
}

func cleanPattern(path string) string {
	if path == "" {
		return "/"
	}
	clean := strings.TrimSpace(path)
	if !strings.HasPrefix(clean, "/") {
		clean = "/" + clean
	}
	if clean != "/" {
		clean = strings.TrimSuffix(clean, "/")
	}
	return clean
}

func match(pattern, path string) (map[string]string, bool) {
	patternSegs := splitSegments(pattern)
	pathSegs := splitSegments(path)
	if len(patternSegs) != len(pathSegs) {
		return nil, false
	}

	params := make(map[string]string)
	for i := range patternSegs {
		p := patternSegs[i]
		v := pathSegs[i]
		if strings.HasPrefix(p, "{") && strings.HasSuffix(p, "}") {
			name := strings.TrimSuffix(strings.TrimPrefix(p, "{"), "}")
			if name == "" {
				return nil, false
			}
			params[name] = v
			continue
		}
		if p != v {
			return nil, false
		}
	}
	return params, true
}

func splitSegments(path string) []string {
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return []string{}
	}
	return strings.Split(trimmed, "/")
}
