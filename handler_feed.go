package main

import (
	"fmt"
	"github.com/mjpick86/gator/internal/database"
	"github.com/google/uuid"
	"time"
	"context"
)

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.args) < 2 {
		return fmt.Errorf("expected feed name and url, but only received %d argument(s)", len(cmd.args))
	}

	current_user_name := s.config.CurrentUserName
	user, err := s.db.GetUser(context.Background(), current_user_name)
	if err != nil {
		return err
	}

	params := database.CreateFeedParams {
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: cmd.args[0],
		Url: cmd.args[1],
		UserID: user.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), params)
	if err != nil {
		return err
	}
	fmt.Printf("id: %v\n created_at: %v\n updated_at: %v\n name: %v\n url: %v\n user_id: %v\n",
				feed.ID, feed.CreatedAt, feed.UpdatedAt, feed.Name, feed.Url, feed.UserID)
	return nil
}