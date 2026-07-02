package generator

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"shop/internal/app/domain"
	"time"
)

func (g *Generator) Start(ctx context.Context) error {
	ticker := time.NewTicker(g.config.GenerationSpeed)
	defer ticker.Stop()

	file, err := os.Open(g.config.DataSource)
	if err != nil {
		return err
	}
	defer file.Close()

	products, err := load(file)
	if err != nil {
		return err
	}
	if len(products) == 0 {
		return fmt.Errorf("products source %s is empty", g.config.DataSource)
	}

	go func() {
		for {
			select {
			case <-ticker.C:
				select {
				case g.out <- products[rand.N(len(products))]:
				case <-ctx.Done():
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	return nil
}

func (g *Generator) OpenFile() error {
	file, err := os.Open(g.config.DataSource)
	if err != nil {
		return err
	}
	g.file = file
	return nil
}

func load(r io.Reader) ([]domain.Product, error) {
	var (
		products []domain.Product
		decoder  = json.NewDecoder(r)
	)

	if err := decoder.Decode(&products); err != nil {
		return nil, fmt.Errorf("error parsing products: %w", err)
	}

	return products, nil
}
