// Package kit holds the plumbing shared by the offline piano studies: numeric
// helpers, recordings, tables, banks and calls to the study renderer.
//
// The studies are batch jobs that must stop at the first broken assumption.
// Check, Must and Assert therefore panic with a Failure, and Run turns it back
// into an error at the top of a command. Nothing else may import this package.
package kit

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// Failure is a violated expectation, raised by Check, Must and Assert.
type Failure struct{ Err error }

func (f Failure) Error() string { return f.Err.Error() }
func (f Failure) Unwrap() error { return f.Err }

// Check stops the study on an error.
func Check(err error) {
	if err != nil {
		panic(Failure{err})
	}
}

// Must returns v and stops the study on an error.
func Must[T any](v T, err error) T {
	Check(err)
	return v
}

// Assert stops the study unless ok holds.
func Assert(ok bool, format string, args ...any) {
	if !ok {
		_, file, line, _ := runtime.Caller(1)
		panic(Failure{fmt.Errorf("%s:%d: %s", filepath.Base(file), line, fmt.Sprintf(format, args...))})
	}
}

// Run calls f and returns its Failure, if any. Other panics pass through.
func Run(f func()) (err error) {
	defer func() {
		switch r := recover().(type) {
		case nil:
		case Failure:
			err = r
		default:
			panic(r)
		}
	}()
	f()
	return nil
}

// Parallel calls f for 0..n-1 on the given number of goroutines and raises the
// first Failure after all of them have stopped.
func Parallel(n, workers int, f func(i int)) {
	var wg sync.WaitGroup
	var once sync.Once
	var first error
	ch := make(chan int)
	stop := make(chan struct{})
	for range min(n, max(1, workers)) {
		wg.Go(func() {
			for i := range ch {
				if err := Run(func() { f(i) }); err != nil {
					once.Do(func() { first = err; close(stop) })
				}
			}
		})
	}
feed:
	for i := range n {
		select {
		case ch <- i:
		case <-stop:
			break feed
		}
	}
	close(ch)
	wg.Wait()
	Check(first)
}

// Replace substitutes old, which must occur exactly once in text.
func Replace(text, old, replacement string) string {
	n := strings.Count(text, old)
	if n != 1 {
		panic(Failure{fmt.Errorf("expected one occurrence, found %d: %.200s", n, old)})
	}
	return strings.Replace(text, old, replacement, 1)
}

// Args checks the argument count of a step against its usage line.
func Args(args []string, least, most int, usage string) {
	if len(args) < least || most >= 0 && len(args) > most {
		panic(Failure{fmt.Errorf("usage: studies %s", usage)})
	}
}
