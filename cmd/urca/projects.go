package main

import (
	"errors"
	"fmt"

	"urca/internal/config"
)

func (a app) projects() *config.ProjectList { return config.NewProjectList(a.paths.Config, a.config) }

func (a app) add(args []string) error {
	folder, err := folderArgument(args)
	if err != nil {
		return err
	}
	added, err := a.projects().Add(folder)
	if err != nil {
		return err
	}
	if !added {
		fmt.Println("Already in the list.")
		return nil
	}
	fmt.Println("Added. It shows up in Urca within a few seconds.")
	return nil
}

func (a app) remove(args []string) error {
	folder, err := folderArgument(args)
	if err != nil {
		return err
	}
	if err := a.projects().Remove(folder); err != nil {
		return err
	}
	fmt.Println("Removed from the list. The folder itself was not changed.")
	return nil
}

func folderArgument(args []string) (string, error) {
	switch len(args) {
	case 0:
		return ".", nil
	case 1:
		return args[0], nil
	}
	return "", errors.New("name one folder; put quotes around a name with spaces")
}
