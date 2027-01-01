package main

import (
	"context"
	"fmt"
	"github.com/mjpick86/gator/internal/database"
	"strconv"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.args) >= 1 {
		if specifiedLimit, err := strconv.Atoi(cmd.args[0]); err == nil {
			limit = specifiedLimit
		} else {
			return fmt.Errorf("invalid limit: %v", err)
		}
	}

	params := database.GetPostsForUserParams{
		ID: user.ID,
		Limit: int32(limit),
	}

	posts, err := s.db.GetPostsForUser(context.Background(), params)
	if err != nil {
		return err
	}
	for _, post := range posts {
		fmt.Printf("Title: %v\n Description: %v\n", post.Title, post.Description.String)
	}
	return nil
}