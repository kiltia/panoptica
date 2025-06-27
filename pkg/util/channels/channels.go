package channels

import (
	"context"
	"sync"
)

func ConvertReadOnly[T any](ch []chan T) []<-chan T {
	out := make([]<-chan T, len(ch))
	for i, c := range ch {
		out[i] = c
	}
	return out
}

func FanIn[T any](
	ctx context.Context,
	chs ...<-chan T,
) <-chan T {
	out := make(chan T)
	wg := sync.WaitGroup{}
	wg.Add(len(chs))
	for _, ch := range chs {
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case v, ok := <-ch:
					if !ok {
						return
					}
					out <- v
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func Map[T any, U any](
	ctx context.Context,
	ch <-chan T,
	parallelism int,
	fn func(T) U,
) <-chan U {
	wg := sync.WaitGroup{}
	wg.Add(parallelism)
	out := make(chan U)
	for range parallelism {
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case v, ok := <-ch:
					if !ok {
						return
					}
					r := fn(v)
					out <- r
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func Filter[T any](
	ctx context.Context,
	ch <-chan T,
	parallelism int,
	fn func(T) bool,
) <-chan T {
	wg := sync.WaitGroup{}
	wg.Add(parallelism)
	out := make(chan T)
	for range parallelism {
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case v, ok := <-ch:
					if !ok {
						return
					}
					if fn(v) {
						out <- v
					}
				}
			}
		}()
	}
	go func() {
		defer close(out)
		wg.Wait()
	}()
	return out
}

func Stream[T any](
	ctx context.Context,
	data []T,
) <-chan T {
	ch := make(chan T)
	go func() {
		defer close(ch)
		for _, v := range data {
			ch <- v
		}
	}()

	return ch
}
