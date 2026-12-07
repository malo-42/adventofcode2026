package days

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

type Solver func(input string) (any, error)

type Day struct {
	Part1, Part2 Solver
}

func InputPath(n int) string {
	return fmt.Sprintf("inputs/%02d.txt", n)
}

func Run(n int) (any, any, error) {
	d, ok := registry[n]
	if !ok {
		return nil, nil, fmt.Errorf("jour %d non géré (lancer : make new %d)", n, n)
	}

	path := InputPath(n)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	input := string(data)
	if strings.TrimSpace(input) == "" {
		return nil, nil, errors.New(path + " est vide : colle ton input dedans")
	}

	star1, err := d.Part1(input)
	if err != nil {
		return nil, nil, fmt.Errorf("star1 : %w", err)
	}
	star2, err := d.Part2(input)
	if err != nil {
		return nil, nil, fmt.Errorf("star2 : %w", err)
	}
	return star1, star2, nil
}
