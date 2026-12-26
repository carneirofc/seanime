package core

import (
	"slices"
	"strings"

	"github.com/labstack/echo/v4"
)

var sharedCacheDirectives = []string{"", "private", "public", "s-maxage", "proxy-revalidate"}

func sharedCacheMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		headers := c.Response().Header()
		headers.Set(echo.HeaderCacheControl, "private")
		c.Response().Before(func() {
			headers.Set(echo.HeaderCacheControl, privateCacheControl(headers.Values(echo.HeaderCacheControl)))
		})
		return next(c)
	}
}

func privateCacheControl(values []string) string {
	kept := []string{"private"}
	for directive := range strings.SplitSeq(strings.Join(values, ","), ",") {
		directive = strings.TrimSpace(directive)
		name, _, _ := strings.Cut(strings.ToLower(directive), "=")
		if !slices.Contains(sharedCacheDirectives, name) {
			kept = append(kept, directive)
		}
	}
	return strings.Join(kept, ", ")
}
