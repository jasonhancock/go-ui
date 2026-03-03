package ui

import (
	"context"
	"html/template"
	"io"
	"io/fs"
	"path"
	"strings"

	"github.com/Masterminds/sprig"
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
	dataResolvers           map[string]DataResolver
	baseHandlebarsTemplates []string
	baseJavascriptFiles     []string
	baseTemplates           []string
}

type ManagerOption func(*managerOptions)

func WithDataResolver(name string, fn DataResolver) ManagerOption {
	return func(o *managerOptions) {
		o.dataResolvers[name] = fn
	}
}

func WithBaseHandlebarsTemplate(templates ...string) ManagerOption {
	return func(o *managerOptions) {
		o.baseHandlebarsTemplates = append(o.baseHandlebarsTemplates, templates...)
	}
}

func WithBaseJavascriptFiles(files ...string) ManagerOption {
	return func(o *managerOptions) {
		for i := range files {
			files[i] = path.Join("js", files[i])
		}
		o.baseJavascriptFiles = append(o.baseJavascriptFiles, files...)
	}
}

func WithBaseTemplates(templates ...string) ManagerOption {
	return func(o *managerOptions) {
		for i := range templates {
			templates[i] = path.Join("templates", templates[i])
		}
		o.baseTemplates = append(o.baseTemplates, templates...)
	}
}

type Manager struct {
	Version                 string
	RegistrationDisabled    bool
	assets                  fs.FS
	templates               fs.FS
	StaticData              map[string]any
	dataResolvers           map[string]DataResolver
	baseHandlebarsTemplates []string
	baseJavascriptFiles     []string
	baseTemplates           []string
}

func NewManager(appVersion string, assets, templates fs.FS, staticData map[string]any, opts ...ManagerOption) *Manager {
	opt := managerOptions{
		dataResolvers: make(map[string]DataResolver),
	}
	for _, o := range opts {
		o(&opt)
	}

	return &Manager{
		assets:                  assets,
		templates:               templates,
		Version:                 appVersion,
		StaticData:              staticData,
		dataResolvers:           opt.dataResolvers,
		baseHandlebarsTemplates: opt.baseHandlebarsTemplates,
		baseJavascriptFiles:     opt.baseJavascriptFiles,
		baseTemplates:           opt.baseTemplates,
	}
}

func exists(fs fs.FS, name string) bool {
	fh, err := fs.Open(name)
	if err == nil {
		fh.Close()
		return true
	}
	return false
}

// maybe it would be better to change additionalTemplates to functional options, so more JS, CSS files, etc. but this will work for now until a need arises
func (m *Manager) Template(name string, opts ...TemplateOption) (*template.Template, *CtxConstructor, error) {
	opts = append(opts, WithHandlebarsTemplate(m.baseHandlebarsTemplates...))
	var opt templateOptions
	for _, o := range opts {
		o(&opt)
	}

	var jsFiles []string
	jsFiles = append(jsFiles, m.baseJavascriptFiles...)
	for _, v := range opt.javascriptFiles {
		jsFiles = append(jsFiles, path.Join("js", v))
	}

	// Auto-detect if a JS file needs to be loaded
	if exists(m.assets, path.Join("js", name+".js")) {
		jsFiles = append(jsFiles, path.Join("js", name+".js"))
	}

	// Page specific css should likely be done inside the template itself in a
	// block/sub-template unless that proves to be too unwieldly.

	var hbTemplates []HBTemplate
	for _, v := range opt.handlebarsTemplates {
		fh, err := m.templates.Open(path.Join("handlebars", v+".html"))
		if err != nil {
			return nil, nil, err
		}
		data, _ := io.ReadAll(fh)
		fh.Close()

		hbTemplates = append(hbTemplates, HBTemplate{
			Name: v,
			Data: template.HTML(data),
		})
	}

	var files []string
	files = append(files, m.baseTemplates...)
	files = append(files, path.Join("templates", name+".html"))

	for i := range opt.additionalTemplates {
		files = append(files, path.Join("templates", opt.additionalTemplates[i]+".html"))
	}

	ts, err := template.New("base").Funcs(sprig.FuncMap()).ParseFS(m.templates, files...)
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
	javascriptFiles     []string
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

func WithJavascriptFiles(files ...string) TemplateOption {
	return func(o *templateOptions) {
		o.javascriptFiles = append(o.javascriptFiles, files...)
	}
}

// TODO: wonder if this should operate on the *http.Request instead of just a context
type DataResolver func(ctx context.Context) any
