package main

import (
	"context"
	"errors"
	"fmt"
)

func handlerReset(s *state, cmd command) error {
	err := s.db.Reset(context.Background())
	if err != nil {
		return errors.New("reset unsuccessful")
	}
	fmt.Println("reset successful")
	return nil
}