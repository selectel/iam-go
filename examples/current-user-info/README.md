# Current User Info

This example program demonstrates how to get information about the current user (the owner of the token): the user itself, their groups and the projects with the user's roles.

## Running this example

Running this file will execute the following operations:

1. **Me.Get:** Get returns the current user: ID, auth type and roles.
2. **Me.ListGroups:** ListGroups returns the groups the current user belongs to.
3. **Projects.List:** List returns the projects of the account. With `IncludeRoles` every project contains the roles of the current user.

You should see an output like the following:

```
Step 1: Current user ID: a1b2c3... Auth type: local Roles: 1
Step 2: Group ID: a1b2c3... Name: my-group
Step 3: Project ID: a1b2c3... Name: my-project Roles: [member]
```
