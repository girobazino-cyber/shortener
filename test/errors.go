package main

import (
	"errors"
	"fmt"
)

var ErrEmpty = errors.New("пусто")

func a() error { return fmt.Errorf("шаг А: %w", ErrEmpty) }
func b() error { return fmt.Errorf("шаг Б: %v", ErrEmpty) }

func main() {
	fmt.Println(a())
	fmt.Println(b())
	fmt.Println(errors.Is(a(), ErrEmpty))
	fmt.Println(errors.Is(b(), ErrEmpty))
}
