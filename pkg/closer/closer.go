package closer

import (
	"LyceumGo/pkg/logger"
	"context"
	"fmt"
	"strings"
	"sync"
)

//import (
//	"context"
//	"log"
//	"sync"
//
//	"go.uber.org/multierr"
//)
//
//type closeFn func(ctx context.Context) error
//
//type item struct {
//	name string
//	fn   closeFn
//}
//
//type Closer struct {
//	log   *log.Logger
//	mu    sync.Mutex
//	items []item
//}
//
//func New(log *log.Logger) *Closer {
//	return &Closer{log: log}
//}
//func (c *Closer) Add(name string, fn func(ctx context.Context) error) {
//	if fn == nil {
//		return
//	}
//	c.mu.Lock()
//	defer c.mu.Unlock()
//	c.items = append(c.items, item{name, fn})
//}
//
//func (c *Closer) AddFunc(name string, fn func()) {
//	c.Add(name, func(ctx context.Context) error {
//		fn()
//
//		return nil
//	})
//}
//
//func (c *Closer) Close(ctx context.Context) error {
//	c.mu.Lock()
//	items := append([]item(nil), c.items...)
//	c.mu.Unlock()
//
//	var result error
//
//	for _, item := range items {
//		if err := item.fn(ctx); err != nil {
//			result = multierr.Append(result, err)
//			c.log.Error("shutdown failed", "name", item.name, "err", err)
//		}
//	}
//	c.log.Info("shutdown complete", "result", result)
//
//	return
//}

type Closer struct {
	mu    sync.Mutex
	funcs []items
	log   *logger.Logger
}

type items struct {
	name string
	fn   Func
}

type Func func(ctx context.Context) error

func NewCloser(log *logger.Logger) *Closer {
	return &Closer{
		log: log,
	}
}

func (c *Closer) Add(name string, f Func) {
	c.mu.Lock()
	defer c.mu.Unlock()
	fmt.Printf("Adding: %s\n", name)
	c.funcs = append(c.funcs, items{name, f})
}

func (c *Closer) Close(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var (
		messages = make([]string, 0, len(c.funcs))
		complete = make(chan struct{}, 1)
	)

	go func() {
		for _, f := range c.funcs {
			if err := f.fn(ctx); err != nil {
				messages = append(messages, fmt.Sprintf("closer: error closing func: %s. Error: %v", f.name, err))
			}
		}
		complete <- struct{}{}
	}()
	select {
	case <-complete:
		break
	case <-ctx.Done():
		return fmt.Errorf("shutdown was cancled by context: %w", ctx.Err())
	}

	if len(messages) > 0 {
		return fmt.Errorf(
			"shutdown finished with error(s): \n%s",
			strings.Join(messages, "\n"),
		)
	}
	return nil
}
