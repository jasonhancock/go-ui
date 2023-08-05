package ui

import (
	"context"
	"embed"
	"html/template"
	"path"
	"strings"
)

type TemplateContext struct {
	Version         string
	Data            interface{}
	JavascriptFiles []string
	HBTemplates     []HBTemplate
	StaticData      map[string]any
	RequestData     map[string]any
}

type CtxConstructor struct {
	Version         string
	JavascriptFiles []string
	HBTemplates     []HBTemplate
	StaticData      map[string]any
	dataResolvers   map[string]DataResolver
}

func (c *CtxConstructor) NewContext(ctx context.Context, data interface{}) *TemplateContext {
	tc := TemplateContext{
		Version:         c.Version,
		JavascriptFiles: c.JavascriptFiles,
		Data:            data,
		HBTemplates:     c.HBTemplates,
		StaticData:      c.StaticData,
		RequestData:     make(map[string]any),
	}

	for name, fn := range c.dataResolvers {
		tc.RequestData[name] = fn(ctx)
	}

	return &tc
}

type managerOptions struct {
	dataResolvers map[string]DataResolver
}

type ManagerOption func(*managerOptions)

func WithDataResolver(name string, fn DataResolver) ManagerOption {
	return func(o *managerOptions) {
		o.dataResolvers[name] = fn
	}
}

type Manager struct {
	Version              string
	RegistrationDisabled bool
	assets               embed.FS
	templates            embed.FS
	StaticData           map[string]any
	dataResolvers        map[string]DataResolver
}

func NewManager(appVersion string, assets, templates embed.FS, staticData map[string]any, opts ...ManagerOption) *Manager {
	opt := managerOptions{
		dataResolvers: make(map[string]DataResolver),
	}
	for _, o := range opts {
		o(&opt)
	}

	return &Manager{
		assets:        assets,
		templates:     templates,
		Version:       appVersion,
		StaticData:    staticData,
		dataResolvers: opt.dataResolvers,
	}
}

// maybe it would be better to change additionalTemplates to functional options, so more JS, CSS files, etc. but this will work for now until a need arises
func (m *Manager) Template(name string, opts ...TemplateOption) (*template.Template, *CtxConstructor, error) {
	opts = append(opts, WithHandlebarsTemplate("site/breadcrumbs")) // TODO: perhaps we need to move this out
	var opt templateOptions
	for _, o := range opts {
		o(&opt)
	}

	jsFiles := []string{"js/site.js"}
	// Auto-detect if a JS file needs to be loaded
	_, err := m.assets.ReadFile(path.Join("js", name+".js"))
	if err == nil {
		jsFiles = append(jsFiles, path.Join("js", name+".js"))
	}

	// TODO: page specific css?

	var hbTemplates []HBTemplate
	for _, v := range opt.handlebarsTemplates {
		data, err := m.templates.ReadFile(path.Join("templates", "handlebars", v+".html"))
		if err != nil {
			return nil, nil, err
		}

		hbTemplates = append(hbTemplates, HBTemplate{
			Name: v,
			Data: template.HTML(data),
		})
	}

	files := []string{
		"templates/base.html",
		path.Join("templates", name+".html"),
	}

	for i := range opt.additionalTemplates {
		files = append(files, path.Join("templates", opt.additionalTemplates[i]+".html"))
	}

	ts, err := template.New("base").ParseFS(m.templates, files...)
	if err != nil {
		return nil, nil, err
	}

	ctxBuilder := CtxConstructor{
		Version:         m.Version,
		JavascriptFiles: jsFiles,
		HBTemplates:     hbTemplates,
		StaticData:      m.StaticData,
		dataResolvers:   m.dataResolvers,
	}

	return ts, &ctxBuilder, nil
}

type HBTemplate struct {
	Name string
	Data template.HTML
}

func (t HBTemplate) ID() string {
	return strings.ReplaceAll(t.Name, "/", "-")
}

type templateOptions struct {
	additionalTemplates []string
	handlebarsTemplates []string
}

type TemplateOption func(*templateOptions)

func WithAdditionalTemplates(templates ...string) TemplateOption {
	return func(o *templateOptions) {
		o.additionalTemplates = append(o.additionalTemplates, templates...)
	}
}

func WithHandlebarsTemplate(templates ...string) TemplateOption {
	return func(o *templateOptions) {
		o.handlebarsTemplates = append(o.handlebarsTemplates, templates...)
	}
}

// TODO: wonder if this should operate on the *http.Request instead of just a context
type DataResolver func(ctx context.Context) any
