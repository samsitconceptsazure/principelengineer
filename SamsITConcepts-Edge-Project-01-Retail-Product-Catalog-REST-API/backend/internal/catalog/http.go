package catalog

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type API struct{ Repo Repository }

func Router(repo Repository) *gin.Engine {
	r := gin.New()
	a := API{Repo: repo}
	r.Use(requestLogger(), gin.CustomRecovery(func(c *gin.Context, _ any) {
		slog.Error("panic recovered", "request_id", c.GetString("request_id"))
		fail(c, 500, "internal_error", "Unexpected server error")
		c.Abort()
	}))
	r.NoRoute(func(c *gin.Context) { fail(c, 404, "not_found", "Route not found") })
	r.HandleMethodNotAllowed = true
	r.NoMethod(func(c *gin.Context) { fail(c, 405, "method_not_allowed", "Method not allowed") })
	r.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	r.GET("/readyz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if repo.Ready(ctx) != nil {
			fail(c, 503, "not_ready", "Database or schema unavailable")
			return
		}
		c.JSON(200, gin.H{"status": "ready"})
	})
	g := r.Group("/api/v1/products")
	g.GET("", a.list)
	g.POST("", a.create)
	g.GET("/:id", a.get)
	g.PUT("/:id", a.update)
	g.DELETE("/:id", a.delete)
	return r
}
func requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		var b [16]byte
		if _, err := rand.Read(b[:]); err != nil {
			c.AbortWithStatus(500)
			return
		}
		id := hex.EncodeToString(b[:])
		c.Set("request_id", id)
		c.Header("X-Request-ID", id)
		c.Header("X-Content-Type-Options", "nosniff")
		start := time.Now()
		c.Next()
		slog.Info("http_request", "request_id", id, "method", c.Request.Method, "route", c.FullPath(), "status", c.Writer.Status(), "duration_ms", time.Since(start).Milliseconds())
	}
}
func fail(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message, "request_id": c.GetString("request_id")}})
}
func repositoryError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		fail(c, 404, "not_found", "Product not found")
	case errors.Is(err, ErrDuplicate):
		fail(c, 409, "duplicate_sku", "SKU already exists")
	case errors.Is(err, ErrConflict):
		fail(c, 409, "version_conflict", "Product was changed; reload it before retrying")
	default:
		slog.Error("repository operation failed", "request_id", c.GetString("request_id"), "error_type", fmt.Sprintf("%T", err))
		fail(c, 503, "data_unavailable", "Catalog data is temporarily unavailable")
	}
}
func requestContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 5*time.Second)
}
func readJSON(c *gin.Context, v any) bool {
	if c.ContentType() != "application/json" {
		fail(c, 415, "unsupported_media_type", "Use application/json")
		return false
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 65536)
	d := json.NewDecoder(c.Request.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		var max *http.MaxBytesError
		if errors.As(err, &max) {
			fail(c, 413, "body_too_large", "Maximum body size is 64 KiB")
		} else {
			fail(c, 400, "invalid_json", "Invalid JSON or field type")
		}
		return false
	}
	if err := d.Decode(new(any)); err != io.EOF {
		var max *http.MaxBytesError
		if errors.As(err, &max) {
			fail(c, 413, "body_too_large", "Maximum body size is 64 KiB")
		} else {
			fail(c, 400, "invalid_json", "Send exactly one JSON object")
		}
		return false
	}
	return true
}
func positiveID(c *gin.Context) (int64, bool) {
	id, e := strconv.ParseInt(c.Param("id"), 10, 64)
	if e != nil || id <= 0 {
		fail(c, 400, "invalid_id", "ID must be a positive integer")
		return 0, false
	}
	return id, true
}
func intQuery(c *gin.Context, key string, def, min, max int) (int, bool) {
	v, err := strconv.Atoi(c.DefaultQuery(key, strconv.Itoa(def)))
	if err != nil || v < min || v > max {
		fail(c, 400, "invalid_query", fmt.Sprintf("%s must be %d–%d", key, min, max))
		return 0, false
	}
	return v, true
}
func (a API) list(c *gin.Context) {
	limit, ok := intQuery(c, "limit", 20, 1, 100)
	if !ok {
		return
	}
	offset, ok := intQuery(c, "offset", 0, 0, 1000000)
	if !ok {
		return
	}
	q := Query{Search: strings.TrimSpace(c.Query("q")), Category: strings.TrimSpace(c.Query("category")), Limit: limit, Offset: offset}
	if utf8.RuneCountInString(q.Search) > 120 || utf8.RuneCountInString(q.Category) > 60 {
		fail(c, 400, "invalid_query", "Search or category is too long")
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	p, e := a.Repo.List(ctx, q)
	if e != nil {
		repositoryError(c, e)
		return
	}
	c.JSON(200, p)
}
func (a API) get(c *gin.Context) {
	id, ok := positiveID(c)
	if !ok {
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	p, e := a.Repo.Get(ctx, id)
	if e != nil {
		repositoryError(c, e)
		return
	}
	c.JSON(200, p)
}
func (a API) create(c *gin.Context) {
	var i Input
	if !readJSON(c, &i) {
		return
	}
	if e := i.NormalizeAndValidate(); e != nil {
		fail(c, 400, "validation_error", e.Error())
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	p, e := a.Repo.Create(ctx, i)
	if e != nil {
		repositoryError(c, e)
		return
	}
	c.Header("Location", fmt.Sprintf("/api/v1/products/%d", p.ID))
	c.JSON(201, p)
}
func (a API) update(c *gin.Context) {
	id, ok := positiveID(c)
	if !ok {
		return
	}
	var i UpdateInput
	if !readJSON(c, &i) {
		return
	}
	if i.Version <= 0 {
		fail(c, 400, "validation_error", "version must be a positive integer")
		return
	}
	if e := i.NormalizeAndValidate(); e != nil {
		fail(c, 400, "validation_error", e.Error())
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	p, e := a.Repo.Update(ctx, id, i)
	if e != nil {
		repositoryError(c, e)
		return
	}
	c.JSON(200, p)
}
func (a API) delete(c *gin.Context) {
	id, ok := positiveID(c)
	if !ok {
		return
	}
	v, e := strconv.ParseInt(c.Query("version"), 10, 64)
	if e != nil || v <= 0 {
		fail(c, 400, "validation_error", "version query parameter must be a positive integer")
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	if e = a.Repo.Delete(ctx, id, v); e != nil {
		repositoryError(c, e)
		return
	}
	c.Status(204)
}
