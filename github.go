package main

import (
	"context"

	"github.com/google/go-github/v94/github"
)

func getGitTags(owner, repo string, token string) ([]string, error) {
	client, err := github.NewClient(github.WithAuthToken(token))
	if err != nil {
		return []string{}, err
	}
	opt := &github.ListOptions{
		PerPage: 10,
	}
	var allTags []*github.RepositoryTag
	for {
		tags, resp, err := client.Repositories.ListTags(context.Background(), owner, repo, opt)
		if err != nil {
			return []string{}, err
		}
		allTags = append(allTags, tags...)
		if resp.NextPage == 0 {
			break
		}
		opt.Page = resp.NextPage
	}
	var allTagsString []string
	for index := range allTags {
		allTagsString = append(allTagsString, *allTags[index].Name)
	}
	return allTagsString, nil
}
