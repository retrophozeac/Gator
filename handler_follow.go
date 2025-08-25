package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/retrophozeac/gator/internal/database"
)

func handlerAddFollowFeed(s *state, cmd command, user database.User) error {
	url := cmd.Arguments[0]
	feed, err := s.db.GetFeed(context.Background(), url)
	if err != nil {
		return errors.New("feed not found")
	}
	createFeedFollowParams := database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	_, err1 := s.db.CreateFeedFollow(context.Background(), createFeedFollowParams)
	if err1 != nil {
		return errors.New("error creating feed follow")
	}
	fmt.Println(feed.Name)
	fmt.Println(user.Name)
	return nil
}

func handlerGetFollowFeedForUser(s *state, cmd command, user database.User) error {
	feed_follows, err1 := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err1 != nil {
		return errors.New("error Getting feed follows")
	}
	for _, feed_follow := range feed_follows {
		fmt.Println(feed_follow.Name)
		// fmt.Println(feed_follow.Name_2)
	}

	return nil
}
func handlerDeleteFollowFeed(s *state, cmd command, user database.User) error {
	url := cmd.Arguments[0]
	feed, err := s.db.GetFeed(context.Background(), url)
	if err != nil {
		return errors.New("feed not found")
	}
	createUnfollowFeedParams := database.UnfollowFeedParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	err1 := s.db.UnfollowFeed(context.Background(), createUnfollowFeedParams)
	if err1 != nil {
		return errors.New("error deleting feed follow")
	}
	return nil
}
