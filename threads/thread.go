package threads

import (
	"context"
	"errors"
	"github.com/adverax/library/policy"
	"sync"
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

// Action is action for need execute.
// Action can returns ErrAbort, ErrNoMatch for terminate iteration.
type Action = policy.Action

type ActionFunc = policy.ActionFunc

type Control interface {
	Enter()
	Leave()
}

type Thread struct {
	sync.Mutex
	parent     *Thread
	counter    int            // priority counter
	priorities map[string]int // class -> priority
	classes    map[int]*class // Keep order: priority -> class
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	task       *task
	identity   Identity
	class      *class
	errors     ErrorHandler
	policy     policy.Policy
	control    Control
}

func (that *Thread) Start(ctx context.Context, child *Thread) {
	if child == nil {
		return
	}

	that.Lock()
	defer that.Unlock()

	child.adopt(that)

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
	child.control.Enter()
	go func() {
		defer child.control.Leave()

		child.Lock()
		ctx2, cancel := context.WithCancel(ctx)
		child.cancel = cancel
		child.Unlock()

		defer child.wg.Done()

		err := child.task.Execute(ctx2)
		child.errors.HandleError(ctx2, err)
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

func (that *Thread) findErrors() ErrorHandler {
	t := that
	for t != nil {
		if t.errors != nil {
			return t.errors
		}
		t = t.parent
	}
	return nil
}

func (that *Thread) findPolicy() policy.Policy {
	t := that
	for t != nil {
		if t.policy != nil {
			return t.policy
		}
		t = t.parent
	}
	return nil
}

func (that *Thread) findControl() Control {
	t := that
	for t != nil {
		if t.control != nil {
			return t.control
		}
		t = t.parent
	}
	return nil
}

func (that *Thread) adopt(parent *Thread) {
	that.parent = parent
	that.errors = that.findErrors()
	that.policy = that.findPolicy()
	that.control = that.findControl()
	that.task.errors = that.errors
	that.task.policy = that.policy
	that.task.identity = that.identity.String()
}

func newThread() *Thread {
	return &Thread{
		priorities: make(map[string]int, 16),
		classes:    make(map[int]*class, 16),
		task:       newTask(),
		policy:     policy.DefaultPolicy,
		errors:     policy.DefaultErrorHandler,
		ctx:        context.Background(),
	}
}

var (
	ErrRequiredFieldName   = errors.New("Required field 'name'")
	ErrRequiredFieldAction = errors.New("Required field 'action'")
)
