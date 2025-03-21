package threads

import (
	"context"
	"errors"
	"github.com/adverax/library/policy"
	"sync"
	"time"

	"github.com/adverax/library/core"
)

/*
Менеджер процессов позволяет
* выстраивать процессы в деревья и цепочки.
* закрывать выборочно отдельные поддеревья
* соблюдать очередность завершения процессов (по классам)

Каждый класс завершает свою работу только после полного завершения предыдущего класса.
   Приоритеты классам назначаются автоматически в порядке создания первого экземпляра класса.
   Это гарантирует разрушение классов в обратном порядке от их создания.
*/

type Trigger interface {
	Channel() <-chan struct{}
}

type ErrorHandler interface {
	HandleError(ctx context.Context, err error)
}

// Identity contains info about thread identity.
type Identity struct {
	Class string
	Name  string
}

func (identity *Identity) String() string {
	return identity.Class + "::" + identity.Name
}

// Timer is abstract interface for variable timer
type Timer interface {
	Idle(ctx context.Context) (time.Duration, error)
}

// TimerFunc is implementation Timer interface
type TimerFunc func(ctx context.Context) (time.Duration, error)

func (fn TimerFunc) Idle(ctx context.Context) (time.Duration, error) {
	return fn(ctx)
}

// Action is action for need execute.
// Action can returns ErrAbort, ErrNoMatch for terminate iteration.
type Action = policy.Action

type ActionFunc = policy.ActionFunc

// Activator is entity, that runs the action
type Activator interface {
	// Start new thread
	Start(ctx context.Context, thread *Thread)
	// Find thread by name
	Find(name string) *Thread
}

// Manager is root entity for the three of threads
type Manager interface {
	Activator
	Close()
}

type Sniffer interface {
	Enter(ctx context.Context, thread *Thread)
	Leave(ctx context.Context, thread *Thread, err error)
}

type Thread struct {
	sync.Mutex
	counter    int            // priority counter
	priorities map[string]int // class -> priority
	classes    map[int]*class // Keep order: priority -> class
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	task       *task
	identity   Identity
	class      *class
	sniffer    Sniffer
}

func (that *Thread) Start(ctx context.Context, child *Thread) {
	if child == nil {
		return
	}

	that.Lock()
	defer that.Unlock()

	if child.sniffer == nil {
		child.sniffer = that.sniffer
	}

	priority, ok := that.priorities[child.identity.Class]
	if !ok {
		that.counter++
		priority = that.counter
	}

	cls, ok := that.classes[priority]
	if !ok {
		cls = &class{
			threads:  make([]*Thread, 0, 16),
			priority: priority,
			name:     child.identity.Class,
		}
		that.classes[priority] = cls
	}
	child.class = cls
	cls.add(child)

	child.wg.Add(1)
	go func() {
		child.Lock()
		ctx2, cancel := context.WithCancel(ctx)
		child.cancel = cancel
		child.Unlock()

		child.sniffer.Enter(ctx, child)
		defer child.wg.Done()

		err := child.task.Execute(ctx2)

		child.sniffer.Leave(ctx, child, err)
	}()
}

func (that *Thread) Context() context.Context {
	return that.ctx
}

func (that *Thread) Find(name string) *Thread {
	that.Lock()
	defer that.Unlock()

	for _, cls := range that.classes {
		res := cls.Find(name)
		if res != nil {
			return res
		}
	}

	return nil
}

func (that *Thread) Terminate() {
	for that.stopHotGroup() != nil {
	}

	that.cancel()
	that.wg.Wait()
}

func (that *Thread) stopHotGroup() *class {
	that.Lock()
	defer that.Unlock()

	g := that.getGroupWithMaxPriority()
	if g == nil {
		return nil
	}

	delete(that.classes, g.priority)
	g.close()

	return g
}

func (that *Thread) getGroupWithMaxPriority() *class {
	var bg *class
	for p, g := range that.classes {
		if bg == nil || p > bg.priority {
			bg = g
		}
	}

	return bg
}

func (that *Thread) remove(child *Thread) {
	that.Lock()
	defer that.Unlock()

	if cls, ok := that.classes[child.class.priority]; ok {
		cls.remove(child)
		if cls.isEmpty() {
			delete(that.classes, child.class.priority)
		}
	}
}

func newThread() *Thread {
	return &Thread{
		priorities: make(map[string]int, 16),
		classes:    make(map[int]*class, 16),
		task:       newTask(),
	}
}

type Engine struct {
	Thread
}

func (that *Engine) Close() {
	that.Thread.Terminate()
}

// New is constructor for building new manager instance
func New(
	ctx context.Context,
	sniffer Sniffer,
) *Engine {
	if sniffer == nil {
		sniffer = &dummySniffer{}
	}

	ctx, cancel := context.WithCancel(core.NewNonCancelableContext(ctx))
	return &Engine{
		Thread: Thread{
			priorities: make(map[string]int),
			classes:    make(map[int]*class, 16),
			ctx:        ctx,
			cancel:     cancel,
			sniffer:    sniffer,
			identity:   Identity{Name: "ROOT"},
		},
	}
}

type dummyErrorHandler struct{}

func (that *dummyErrorHandler) HandleError(ctx context.Context, err error) {
	// do nothing
}

var dummyErrorHandlerInstance = new(dummyErrorHandler)

var (
	ErrRequiredFieldName   = errors.New("Required field 'name'")
	ErrRequiredFieldAction = errors.New("Required field 'action'")
	ErrRequiredFieldAt     = errors.New("Required field 'at'")
	ErrRequiredFieldTimer  = errors.New("Required field 'timer'")
)
