package main

import (
	"context"
	"time"
	"fmt"
	"errors"
	"github.com/mjpick86/gator/internal/database"
	"github.com/google/uuid"
)

func handlerFollow(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return errors.New("url not provided")
	}

	current_user_name := s.config.CurrentUserName
	user, err := s.db.GetUser(context.Background(), current_user_name)
	if err != nil {
		return err
	}

	feed, err := s.db.GetFeed(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	params := database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID: user.ID,
		FeedID: feed.ID,
	}

	feed_follow, err := s.db.CreateFeedFollow(context.Background(), params)
	if err != nil {
		return err
	}

	fmt.Printf("%v was followed by %v\n", feed_follow.FeedName, feed_follow.UserName)
	return nil
}

func handlerFollowing(s *state, cmd command) error {
	current_user_name := s.config.CurrentUserName
	user, err := s.db.GetUser(context.Background(), current_user_name)
	if err != nil {
		return err
	}

	feed_follows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	fmt.Println("Following:")
	for _, feed_follow := range feed_follows {
		fmt.Println(feed_follow.FeedName)
	}

	return nil
}