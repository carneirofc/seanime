package handlers

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

// unregisteredRoutes are the annotated routes that the server does not serve, with the reason.
// The codegen still writes a client for them, so a hook that uses one always gets a 404.
// Do not add a route here to silence the test: register it, or correct its annotation.
var unregisteredRoutes = map[string]string{
	"GET /api/v1/oauth/clients":        "the OAuth server is not enabled",
	"POST /api/v1/oauth/clients":       "the OAuth server is not enabled",
	"DELETE /api/v1/oauth/clients/:id": "the OAuth server is not enabled",
	"GET /api/v1/oauth/authorize":      "the OAuth server is not enabled",
	"POST /api/v1/oauth/approve":       "the OAuth server is not enabled",
	"POST /api/v1/oauth/token":         "the OAuth server is not enabled",
	"POST /api/v1/oauth/revoke":        "the OAuth server is not enabled",

	"POST /api/v1/mal/list-entry/progress":         "removed upstream, nothing calls it",
	"GET /api/v1/mpvcore/insight/character/:malId": "belongs to the player of the upstream desktop app",
	"POST /api/v1/videocore/screenshot":            "left out of the upstream 3.9.1 merge; the web player calls it again and cannot save screenshots",

	"POST /api/v1/library/collection":                  "the annotation has one method too many",
	"GET /api/v1/manga/anilist/collection":             "registered as POST",
	"POST /api/v1/nakama/host/anime/library/files/:id": "registered as GET",
	"POST /api/v1/nakama/host/anime/library/files":     "registered as GET",
}

var (
	routeAnnotation = regexp.MustCompile(`@route\s+(\S+)\s+\[([A-Z, ]+)\]`)
	annotationParam = regexp.MustCompile(`\{(\w+)\}`)
)

// annotatedRoutes returns the handler of every "METHOD /path" in the @route annotations.
func annotatedRoutes(t *testing.T) map[string]string {
	t.Helper()
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)

	routes := map[string]string{}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ParseComments)
		require.NoError(t, err)
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			for _, match := range routeAnnotation.FindAllStringSubmatch(fn.Doc.Text(), -1) {
				path := annotationParam.ReplaceAllString(match[1], ":$1")
				for method := range strings.SplitSeq(match[2], ",") {
					routes[strings.TrimSpace(method)+" "+path] = fn.Name.Name
				}
			}
		}
	}
	return routes
}

func TestAnnotatedRoutesAreRegistered(t *testing.T) {
	registered := map[string]bool{}
	for _, route := range newOidcTestServer(t).routes() {
		if route.Method != echo.RouteNotFound {
			registered[route.Method+" "+route.Path] = true
		}
	}

	annotated := annotatedRoutes(t)
	require.Greater(t, len(annotated), 250)
	for name, handler := range annotated {
		if _, known := unregisteredRoutes[name]; known {
			continue
		}
		require.True(t, registered[name], "%s is annotated with %s, which is not registered in InitRoutes", handler, name)
	}
	for name := range unregisteredRoutes {
		require.Contains(t, annotated, name, "%s is on the exception list but is not annotated", name)
		require.False(t, registered[name], "%s is on the exception list but is registered", name)
	}
}
