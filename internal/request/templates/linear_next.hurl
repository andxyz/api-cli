POST https://api.linear.app/graphql
Authorization: <% secret "linear/api-key" %>

```graphql
query NextIssues($project: String!) {
  issues(
    first: 50
    orderBy: updatedAt
    filter: {
      project: { name: { eq: $project } }
      state: { type: { eq: "unstarted" } }
    }
  ) {
    nodes {
      identifier
      title
      url
      branchName
      priority: priorityLabel
      rank: priority
      prioritySortOrder
      state { name }
    }
  }
}

variables {
  "project": "{{project}}"
}
```

HTTP *
[Asserts]
jsonpath "$.errors[0].message" not exists # on failure, hurl prints the message
status == 200
