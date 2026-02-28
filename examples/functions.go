package examples

import (
	"log/slog"
	"strings"
	"time"
)

type StrProcessor struct{}

func (s *StrProcessor) Get() []string {
	return []string{"olá", "floripa", "gophers!"}
}

func (s *StrProcessor) Processor(in []string) (string, error) {
	return strings.Join(in, ", "), nil
}

type IntProcessor struct{}

func (s *IntProcessor) Get() []int {
	// fetching something
	time.Sleep(1 * time.Second)
	return []int{300, 30, 3}
}

func (s *IntProcessor) Processor(in []int) (int, error) {
	sum := 0
	for _, val := range in {
		sum += val
	}
	return sum, nil
}

type genericProcessor[T, Out any] interface {
	Get() []T
	Process([]T) (Out, error)
}

func IWorkflow[TipoEntrada any, TipoSaida any](
	p genericProcessor[TipoEntrada, TipoSaida],
) (*TipoSaida, error) {
	start := time.Now()
	slog.Info("started to fetch")

	data := p.Get()
	slog.Info("fetched items", "count", len(data), "duration", time.Since(start).Seconds())

	processStart := time.Now()

	res, err := p.Process(data)
	if err != nil {
		slog.Error("failed processing batch", "err", err)
		return nil, err
	}

	slog.Info("processed items", "duration", time.Since(processStart).Seconds())
	return &res, nil
}

func Workflow[TipoEntrada any, TipoSaida any](
	fetcher func() []TipoEntrada,
	processor func([]TipoEntrada) (TipoSaida, error),
) (*TipoSaida, error) {
	start := time.Now()
	slog.Info("started to fetch")

	data := fetcher()
	slog.Info("fetched items", "count", len(data), "duration", time.Since(start).Seconds())

	processStart := time.Now()

	res, err := processor(data)
	if err != nil {
		slog.Error("failed processing batch", "err", err)
		return nil, err
	}

	slog.Info("processed items", "duration", time.Since(processStart).Seconds())
	return &res, nil
}
