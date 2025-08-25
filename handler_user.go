package main

import (
	"context"
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Arguments) != 1 {
		return fmt.Errorf("usage: %s <name>", cmd.Name)
	}
	user, err := s.db.GetUser(context.Background(), cmd.Arguments[0])
	if err != nil {
		return err
	}
	err1 := s.cfg.SetUser(user.Name)
	if err1 != nil {
		return err
	}
	fmt.Println("user has been set")
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Arguments) != 1 {
		return fmt.Errorf("usage: %v <name>", cmd.Name)
	}
	user, err := s.db.CreateUser(context.Background(), cmd.Arguments[0])
	if err != nil {
		return err
	}
	err1 := s.cfg.SetUser(user.Name)
	if err1 != nil {
		return err1
	}
	fmt.Println("user has been set")
	fmt.Println(user.CreatedAt)
	fmt.Println(user.ID)
	fmt.Println(user.Name)
	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return err
	}
	return nil
}
func handlerGetUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, user := range users {
		if user.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %v (current)\n", user.Name)
		} else {
			fmt.Printf("* %v\n", user.Name)
		}

	}
	return nil
}
