package main

import (
	"context"
	"fmt"

	iam "github.com/selectel/iam-go"
	"github.com/selectel/iam-go/service/projects"
)

var (
	// KeystoneToken
	token = "gAAAAA..."

	// Prefix to be added to User-Agent.
	prefix = "iam-go"
)

func main() {
	// Create a new IAM client.
	iamClient, err := iam.New(
		iam.WithAuthOpts(&iam.AuthOpts{KeystoneToken: token}),
		iam.WithUserAgentPrefix(prefix),
	)
	// Handle the error.
	if err != nil {
		fmt.Println(err)
		return
	}

	// Prepare an empty context.
	ctx := context.Background()

	// Get the current user (the owner of the token).
	me, err := iamClient.Me.Get(ctx)
	// Handle the error.
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("Step 1: Current user ID: %s Auth type: %s Roles: %d\n", me.ID, me.AuthType, len(me.Roles))

	// List the groups the current user belongs to.
	groups, err := iamClient.Me.ListGroups(ctx)
	// Handle the error.
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, group := range groups.Groups {
		fmt.Printf("Step 2: Group ID: %s Name: %s\n", group.ID, group.Name)
	}

	// List the projects with the roles of the current user.
	projectsList, err := iamClient.Projects.List(ctx, projects.ListRequest{IncludeRoles: true})
	// Handle the error.
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, project := range projectsList.Projects {
		fmt.Printf("Step 3: Project ID: %s Name: %s Roles: %v\n", project.ID, project.Name, project.Roles)
	}
}
