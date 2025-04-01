package di

import (
	"context"
	"fmt"
	"github.com/adverax/library/access"
	"github.com/adverax/library/log"
	"github.com/adverax/library/types/json"
	"sync"
)

type Variables = access.ReaderWriter

type Daemon = constructor

type constructor func(ctx context.Context)

type components []*component

// Application - interface for application
type Application interface {
	Daemons(ctx context.Context) []Daemon
	Aspects(ctx context.Context) []Aspect

	Define(ctx context.Context) error
	Bootstrap(ctx context.Context, next Action) error
	Init(ctx context.Context)
	Done(ctx context.Context)
	Run(ctx context.Context) error
}

func newApp(options AppOptions) *App {
	return &App{
		dictionary: make(map[string]*component),
		variables:  make(json.Map),
		logger:     options.logger,
	}
}

// App - base implementation of Application
type App struct {
	mx         sync.Mutex
	components components
	dictionary map[string]*component
	variables  Variables
	logger     log.Logger
	aspects    *aspects
}

func (that *App) Aspects(ctx context.Context) []Aspect {
	return nil
}

func (that *App) Daemons(ctx context.Context) []Daemon {
	return nil
}

func (that *App) Variables() Variables {
	return that.variables
}

func (that *App) setAspects(list []Aspect) {
	var chain *aspects
	for i := len(list) - 1; i >= 0; i-- {
		chain = &aspects{
			aspect: list[i],
			next:   chain,
		}
	}
	that.aspects = chain
}

func (that *App) addComponent(component *component) {
	that.mx.Lock()
	defer that.mx.Unlock()

	that.components = append(that.components, component)
	that.dictionary[component.id] = component
}

func (that *App) Define(ctx context.Context) error {
	return that.aspects.define(ctx, that.logger)
}

func (that *App) Bootstrap(ctx context.Context, next Action) error {
	return that.aspects.bootstrap(ctx, that.logger, next)
}

func (that *App) Init(ctx context.Context) {
	for _, c := range that.components {
		if err := c.runInit(ctx, that); err != nil {
			panic(&componentError{c.name, fmt.Sprintf("init: %s", err.Error())})
		}
	}
}

func (that *App) Done(ctx context.Context) {
	ctx = context.WithValue(ctx, ApplicationContextKey, that)
	cs := that.components
	for i := len(cs) - 1; i >= 0; i-- {
		c := cs[i]
		c.runDone(ctx, that)
	}
}

func (that *App) Run(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func (that *App) get(ctx context.Context, name string, builder func(ctx context.Context, app *App) *component) *component {
	c := that.fetch(ctx, name)
	if c != nil {
		return c
	}

	c = builder(ctx, that)
	that.addComponent(c)

	return c
}

func (that *App) fetch(_ context.Context, name string) *component {
	that.mx.Lock()
	defer that.mx.Unlock()

	c, _ := that.dictionary[name]
	return c
}

type AppOptions struct {
	//constructors []constructor
	//aspects      []Aspect
	logger log.Logger
}

type AppOption func(opts *AppOptions)

func newConstructor[T any](constructor Constructor[T]) func(ctx context.Context) {
	return func(ctx context.Context) {
		_ = constructor(ctx)
	}
}

//
//// WithAppService - add service to application
//func WithAppService[T any](constructor ...Constructor[T]) AppOption {
//	return func(opts *AppOptions) {
//		for _, c := range constructor {
//			opts.constructors = append(opts.constructors, newConstructor(c))
//		}
//	}
//}
//
//// WithAppDaemons - add daemons to application
//func WithAppDaemons(daemons func() []Daemon) AppOption {
//	return func(opts *AppOptions) {
//		opts.constructors = append(opts.constructors, daemons()...)
//	}
//}
//
//// WithAppAspects - add aspects to application
//func WithAppAspects(aspects func() []Aspect) AppOption {
//	return func(opts *AppOptions) {
//		opts.aspects = append(opts.aspects, aspects()...)
//	}
//}

// WithAppLogger - set logger for application
func WithAppLogger(logger log.Logger) AppOption {
	return func(opts *AppOptions) {
		opts.logger = logger
	}
}

// Execute - primary entry point for build and run application
func Execute(
	ctx context.Context,
	constructor Constructor[Application],
	options ...AppOption,
) error {
	opts := buildAppOptions(options...)

	app, ctx := build(ctx, constructor, opts)
	err := app.Define(ctx)
	if err != nil {
		return err
	}

	return app.Bootstrap(ctx, func(ctx context.Context) error {
		app.Init(ctx)
		defer app.Done(ctx)

		return app.Run(ctx)
	})
}

// Build - build application
func Build(
	ctx context.Context,
	constructor Constructor[Application],
	options ...AppOption,
) (a Application, c context.Context) {
	opts := buildAppOptions(options...)
	return build(ctx, constructor, opts)
}

func build(
	ctx context.Context,
	constructor Constructor[Application],
	opts AppOptions,
) (a Application, c context.Context) {
	app := newApp(opts)
	ctx = context.WithValue(ctx, ApplicationContextKey, app)

	application := constructor(ctx)
	app.setAspects(application.Aspects(ctx))

	//for _, c := range opts.constructors {
	//	c(ctx)
	//}

	for _, c := range application.Daemons(ctx) {
		c(ctx)
	}

	return application, ctx
}

type ApplicationContextType int

var ApplicationContextKey ApplicationContextType = 0

// GetAppFromContext - get application from context
func GetAppFromContext(ctx context.Context) *App {
	app, _ := ctx.Value(ApplicationContextKey).(*App)
	if app == nil {
		panic(fmt.Errorf("application not found in context"))
	}
	return app
}

// SetAppToContext - set application to context
func SetAppToContext(ctx context.Context, app *App) context.Context {
	return context.WithValue(ctx, ApplicationContextKey, app)
}

// GetVariable - get variable from application context
func GetVariable[T any](ctx context.Context, key string) (val T, err error) {
	app := GetAppFromContext(ctx)
	vars := app.Variables()
	return access.GetValue[T](ctx, vars, key)
}

// SetVariable - set variable to application context
func SetVariable[T any](ctx context.Context, key string, val T) error {
	app := GetAppFromContext(ctx)
	vars := app.Variables()
	return vars.SetProperty(ctx, key, val)
}

func buildAppOptions(options ...AppOption) AppOptions {
	opts := AppOptions{
		logger: log.DefaultLogger,
	}
	for _, o := range options {
		o(&opts)
	}
	return opts
}
