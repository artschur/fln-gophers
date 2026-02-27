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

func VeryImportantProcess[TipoEntrada, TipoSaida any](
	fetcher func() TipoEntrada,
	processor func(TipoEntrada) (TipoSaida, error),
) (TipoSaida, error) {
	slog.Info("started fetching")
	res := fetcher()
	slog.Info("finished fetching")

	slog.Info("started processing")
	processed, err := processor(res)
	if err != nil {
		return processed, err
	}
	slog.Info("finished processing")

	return processed, nil
}

type genericInterface[T, Out any] interface {
	Get() T
	Process(T) (Out, error)
}

func ImportantProcess[TipoEntrada any, TipoSaida any](
	fetcher func() []TipoEntrada,
	processor func([]TipoEntrada) (TipoSaida, error),
) (TipoSaida, error) {
	slog.Info("started to fetch")

	fetchStart := time.Now()
	fetchedData := fetcher()
	slog.Info("fetched items", "count", len(fetchedData), "duration", time.Since(fetchStart).Seconds())

	processStart := time.Now()
	output, err := processor(fetchedData)
	if err != nil {
		slog.Error("failed processing input", "err", err)
		return output, err
	}
	slog.Info("processed items", "count", len(fetchedData), "duration", time.Since(processStart).Seconds())

	return output, nil
}
