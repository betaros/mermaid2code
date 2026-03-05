package codegen

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"
)

// GeneratedFile is one output file produced by the generator.
type GeneratedFile struct {
	Path    string // relative output path
	Content string
}

// ── template helper functions ────────────────────────────────────────────────

var tmplFuncs = template.FuncMap{
	"snake":      toSnakeCase,
	"plural":     plural,
	"lower":      strings.ToLower,
	"unexported": unexported,
	"exported":   exported,
	"recv":       recv,
	"zero":       zeroValue,
	"join":       strings.Join,
	// formatParams renders "name type, name type"
	"formatParams": func(ps []ParamInfo) string {
		parts := make([]string, len(ps))
		for i, p := range ps {
			parts[i] = p.Name + " " + p.GoType
		}
		return strings.Join(parts, ", ")
	},
	// formatParamNames renders "name, name"
	"formatParamNames": func(ps []ParamInfo) string {
		parts := make([]string, len(ps))
		for i, p := range ps {
			parts[i] = p.Name
		}
		return strings.Join(parts, ", ")
	},
	// returnExpr builds "return <zero>" or "" for void methods
	"returnExpr": func(rt string) string {
		if rt == "" {
			return ""
		}
		z := zeroValue(rt)
		if z == "" {
			return ""
		}
		return "return " + z
	},
}

// ── renderer ─────────────────────────────────────────────────────────────────

func render(name, src string, data any) (string, error) {
	t, err := template.New(name).Funcs(tmplFuncs).Parse(src)
	if err != nil {
		return "", fmt.Errorf("parse %q: %w", name, err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute %q: %w", name, err)
	}
	return buf.String(), nil
}

// ── Generate ─────────────────────────────────────────────────────────────────

// Generate produces all source files for a ProjectInfo.
func Generate(proj *ProjectInfo) ([]GeneratedFile, error) {
	var out []GeneratedFile

	type modelCtx struct {
		*ProjectInfo
		M ModelInfo
	}

	add := func(path, tmpl string, data any) error {
		content, err := render(path, tmpl, data)
		if err != nil {
			return err
		}
		out = append(out, GeneratedFile{Path: path, Content: content})
		return nil
	}

	for _, m := range proj.AllModels {
		ctx := modelCtx{proj, m}
		base := toSnakeCase(m.Name)

		switch {
		case m.IsEnum:
			if err := add("internal/model/"+base+".go", tmplEnum, ctx); err != nil {
				return nil, err
			}
		case m.IsInterface:
			if err := add("internal/model/"+base+".go", tmplInterface, ctx); err != nil {
				return nil, err
			}
		default:
			if err := add("internal/model/"+base+".go", tmplModel, ctx); err != nil {
				return nil, err
			}
			if err := add("internal/repository/"+base+"_repository.go", tmplRepository, ctx); err != nil {
				return nil, err
			}
			if err := add("internal/handler/"+base+"_handler.go", tmplHandler, ctx); err != nil {
				return nil, err
			}
		}
	}

	if err := add("internal/router/router.go", tmplRouter, proj); err != nil {
		return nil, err
	}
	if err := add("internal/database/database.go", tmplDatabase, proj); err != nil {
		return nil, err
	}
	if err := add("cmd/server/main.go", tmplMain, proj); err != nil {
		return nil, err
	}
	if err := add("go.mod", tmplGoMod, proj); err != nil {
		return nil, err
	}
	return out, nil
}

// =============================================================================
// Source templates
// =============================================================================

// ── go.mod ───────────────────────────────────────────────────────────────────
const tmplGoMod = `module {{.ModulePath}}

go 1.21

require (
	github.com/go-chi/chi/v5 v5.0.11
	gorm.io/driver/postgres v1.5.4
	gorm.io/gorm v1.25.5
)
`

// ── model ────────────────────────────────────────────────────────────────────
const tmplModel = `package model
{{$m := .M}}
import (
	"gorm.io/gorm"
{{- if $m.NeedsTime}}
	"time"
{{- end}}
{{- if $m.NeedsUUID}}
	"github.com/google/uuid"
{{- end}}
{{- if $m.NeedsJSON}}
	"encoding/json"
{{- end}}
)

// {{$m.Name}} maps to the "{{$m.TableName}}" database table.
{{- if $m.IsAbstract}}
// NOTE: marked <<Abstract>> in the source diagram.
{{- end}}
type {{$m.Name}} struct {
	gorm.Model
{{- if $m.ParentName}}
	{{$m.ParentName}} // embedded from diagram inheritance
{{- end}}
{{- range $m.Fields}}
	{{.Name}} {{.GoType}} ` + "`{{.GORMTag}} {{.JSONTag}}`" + `
{{- if .FKName}}
	{{.FKName}} *uint ` + "`" + `gorm:"column:{{snake .FKName}}" json:"{{unexported .FKName}}"` + "`" + `
{{- end}}
{{- end}}
}

// TableName overrides the default GORM table name.
func ({{$m.Name}}) TableName() string { return "{{$m.TableName}}" }
{{range $m.Methods}}
// {{.Name}} – stub generated from diagram (implement me).
func (v *{{$m.Name}}) {{.Name}}({{formatParams .Params}}){{if .ReturnType}} {{.ReturnType}}{{end}} {
{{- if .ReturnType}}
	{{returnExpr .ReturnType}}
{{- end}}
}
{{end}}`

// ── enum ─────────────────────────────────────────────────────────────────────
const tmplEnum = `package model
{{$m := .M}}
// {{$m.Name}} is an enumeration generated from the diagram.
type {{$m.Name}} int

const (
{{- range $m.EnumValues}}
{{- if .IsFirst}}
	{{.ConstName}} {{$m.Name}} = {{if .ExplicitValue}}{{.ExplicitValue}}{{else}}iota{{end}}
{{- else}}
	{{.ConstName}}{{if .ExplicitValue}} {{$m.Name}} = {{.ExplicitValue}}{{end}}
{{- end}}
{{- end}}
)

// String implements fmt.Stringer.
func (e {{$m.Name}}) String() string {
	switch e {
{{- range $m.EnumValues}}
	case {{.ConstName}}:
		return "{{.ConstName}}"
{{- end}}
	default:
		return "Unknown"
	}
}
`

// ── interface ────────────────────────────────────────────────────────────────
const tmplInterface = `package model
{{$m := .M}}
// {{$m.Name}} is an interface generated from the diagram.
type {{$m.Name}} interface {
{{- range $m.Methods}}
	{{.Name}}({{formatParams .Params}}){{if .ReturnType}} {{.ReturnType}}{{end}}
{{- end}}
}
`

// ── repository ───────────────────────────────────────────────────────────────
const tmplRepository = `package repository
{{$m := .M}}
import (
	"context"
	"errors"

	"{{$.ModulePath}}/internal/model"
	"gorm.io/gorm"
)

// {{$m.Name}}Repository defines the CRUD contract for {{$m.Name}}.
type {{$m.Name}}Repository interface {
	Create(ctx context.Context, entity *model.{{$m.Name}}) error
	GetByID(ctx context.Context, id uint) (*model.{{$m.Name}}, error)
	List(ctx context.Context, offset, limit int) ([]model.{{$m.Name}}, int64, error)
	Update(ctx context.Context, entity *model.{{$m.Name}}) error
	Delete(ctx context.Context, id uint) error
}

// {{unexported $m.Name}}Repo is the GORM-backed implementation.
type {{unexported $m.Name}}Repo struct{ db *gorm.DB }

// New{{$m.Name}}Repository creates a GORM-backed {{$m.Name}}Repository.
func New{{$m.Name}}Repository(db *gorm.DB) {{$m.Name}}Repository {
	return &{{unexported $m.Name}}Repo{db: db}
}

func (r *{{unexported $m.Name}}Repo) Create(ctx context.Context, entity *model.{{$m.Name}}) error {
	return r.db.WithContext(ctx).Create(entity).Error
}

func (r *{{unexported $m.Name}}Repo) GetByID(ctx context.Context, id uint) (*model.{{$m.Name}}, error) {
	var e model.{{$m.Name}}
	err := r.db.WithContext(ctx).First(&e, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &e, err
}

func (r *{{unexported $m.Name}}Repo) List(ctx context.Context, offset, limit int) ([]model.{{$m.Name}}, int64, error) {
	var (
		rows  []model.{{$m.Name}}
		total int64
	)
	db := r.db.WithContext(ctx).Model(&model.{{$m.Name}}{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := db.Offset(offset).Limit(limit).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (r *{{unexported $m.Name}}Repo) Update(ctx context.Context, entity *model.{{$m.Name}}) error {
	return r.db.WithContext(ctx).Save(entity).Error
}

func (r *{{unexported $m.Name}}Repo) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.{{$m.Name}}{}, id).Error
}
`

// ── handler ──────────────────────────────────────────────────────────────────
const tmplHandler = `package handler
{{$m := .M}}
import (
	"encoding/json"
	"net/http"
	"strconv"

	"{{$.ModulePath}}/internal/model"
	"{{$.ModulePath}}/internal/repository"
	"github.com/go-chi/chi/v5"
)

// {{$m.Name}}Handler handles HTTP requests for the {{$m.Name}} resource.
type {{$m.Name}}Handler struct {
	repo repository.{{$m.Name}}Repository
}

// New{{$m.Name}}Handler wires a handler to its repository.
func New{{$m.Name}}Handler(repo repository.{{$m.Name}}Repository) *{{$m.Name}}Handler {
	return &{{$m.Name}}Handler{repo: repo}
}

// Routes returns a chi.Router function that registers all CRUD endpoints:
//
//	POST   /          Create
//	GET    /          List   (?offset=0&limit=20)
//	GET    /{id}      GetByID
//	PUT    /{id}      Update
//	DELETE /{id}      Delete
func (h *{{$m.Name}}Handler) Routes() func(chi.Router) {
	return func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.List)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetByID)
			r.Put("/", h.Update)
			r.Delete("/", h.Delete)
		})
	}
}

// Create  POST {{$m.RoutePath}}
func (h *{{$m.Name}}Handler) Create(w http.ResponseWriter, r *http.Request) {
	var entity model.{{$m.Name}}
	if err := json.NewDecoder(r.Body).Decode(&entity); err != nil {
		jsonError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.repo.Create(r.Context(), &entity); err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, http.StatusCreated, entity)
}

// List  GET {{$m.RoutePath}}
func (h *{{$m.Name}}Handler) List(w http.ResponseWriter, r *http.Request) {
	offset, limit := parsePage(r)
	rows, total, err := h.repo.List(r.Context(), offset, limit)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, http.StatusOK, map[string]any{
		"data":   rows,
		"total":  total,
		"offset": offset,
		"limit":  limit,
	})
}

// GetByID  GET {{$m.RoutePath}}/{id}
func (h *{{$m.Name}}Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := urlID(r)
	if err != nil {
		jsonError(w, http.StatusBadRequest, "invalid id")
		return
	}
	entity, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if entity == nil {
		jsonError(w, http.StatusNotFound, "not found")
		return
	}
	jsonOK(w, http.StatusOK, entity)
}

// Update  PUT {{$m.RoutePath}}/{id}
func (h *{{$m.Name}}Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := urlID(r)
	if err != nil {
		jsonError(w, http.StatusBadRequest, "invalid id")
		return
	}
	existing, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if existing == nil {
		jsonError(w, http.StatusNotFound, "not found")
		return
	}
	if err := json.NewDecoder(r.Body).Decode(existing); err != nil {
		jsonError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.repo.Update(r.Context(), existing); err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, http.StatusOK, existing)
}

// Delete  DELETE {{$m.RoutePath}}/{id}
func (h *{{$m.Name}}Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := urlID(r)
	if err != nil {
		jsonError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ── shared HTTP helpers (duplicated per package; extracted to a shared pkg in production) ──

func urlID(r *http.Request) (uint, error) {
	n, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	return uint(n), err
}

func parsePage(r *http.Request) (offset, limit int) {
	limit = 20
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}
	return
}

func jsonOK(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, status int, msg string) {
	jsonOK(w, status, map[string]string{"error": msg})
}
`

// ── router ───────────────────────────────────────────────────────────────────
const tmplRouter = `package router

import (
	"net/http"

	"{{.ModulePath}}/internal/handler"
	"{{.ModulePath}}/internal/repository"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gorm.io/gorm"
)

// New wires all repositories and handlers and returns the root http.Handler.
func New(db *gorm.DB) http.Handler {
	r := chi.NewRouter()

	// ── global middleware ────────────────────────────────────────────────
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// ── health check ─────────────────────────────────────────────────────
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// ── resource routes ──────────────────────────────────────────────────
{{range .Models}}
	{{unexported .Name}}Repo := repository.New{{.Name}}Repository(db)
	r.Route("{{.RoutePath}}", handler.New{{.Name}}Handler({{unexported .Name}}Repo).Routes())
{{end}}
	return r
}
`

// ── database ─────────────────────────────────────────────────────────────────
const tmplDatabase = `package database

import (
	"fmt"
	"log"
	"os"

	"{{.ModulePath}}/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect opens a GORM/Postgres connection using DATABASE_URL (or individual
// DB_* environment variables) and runs AutoMigrate for all registered models.
func Connect() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
			getenv("DB_HOST", "localhost"),
			getenv("DB_USER", "postgres"),
			getenv("DB_PASSWORD", "postgres"),
			getenv("DB_NAME", "app"),
			getenv("DB_PORT", "5432"),
		)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags),
			logger.Config{
				LogLevel:                  logger.Info,
				IgnoreRecordNotFoundError: true,
				Colorful:                  true,
			},
		),
	})
	if err != nil {
		return nil, fmt.Errorf("database.Connect: %w", err)
	}

	// AutoMigrate creates / updates tables to match the model structs.
	if err := db.AutoMigrate(
{{- range .Models}}
		&model.{{.Name}}{},
{{- end}}
	); err != nil {
		return nil, fmt.Errorf("database.AutoMigrate: %w", err)
	}
	return db, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
`

// ── main ─────────────────────────────────────────────────────────────────────
const tmplMain = `package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"{{.ModulePath}}/internal/database"
	"{{.ModulePath}}/internal/router"
)

func main() {
	// ── database ─────────────────────────────────────────────────────────
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	// ── HTTP server ───────────────────────────────────────────────────────
	addr := getenv("ADDR", ":8080")
	srv := &http.Server{
		Addr:         addr,
		Handler:      router.New(db),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// ── graceful shutdown ─────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	<-quit
	log.Println("shutting down…")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
`
